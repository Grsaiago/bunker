package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/Grsaiago/bunker/cmd/api/docs"
	projectHttpAdapter "github.com/Grsaiago/bunker/internal/adapter/primary/http/project"
	userHttpAdapter "github.com/Grsaiago/bunker/internal/adapter/primary/http/user"
	noopPostgres "github.com/Grsaiago/bunker/internal/adapter/secondary/noop_postgres"
	"github.com/Grsaiago/bunker/internal/adapter/secondary/postgres"
	"github.com/Grsaiago/bunker/internal/application/telemetry"
	projectSecondaryPort "github.com/Grsaiago/bunker/internal/ports/secondary/project"
	userSecondaryPort "github.com/Grsaiago/bunker/internal/ports/secondary/user"
	projectUC "github.com/Grsaiago/bunker/internal/usecases/project"
	userUC "github.com/Grsaiago/bunker/internal/usecases/user"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// @title Swagger Example API
// @version 1.0
// @description This is a sample server Petstore server.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host petstore.swagger.io
// @BasePath /v2
func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	cleanup, err := telemetry.Init(ctx)
	if err != nil {
		log.Fatalf("telemetry init: %v", err)
	}
	defer cleanup()

	var userRepo userSecondaryPort.Repository
	var projectRepo projectSecondaryPort.Repository

	switch os.Getenv("STORAGE_BACKEND") {
	case "noop":
		log.Println("storage backend: noop")
		userRepo = noopPostgres.NewUserRepo()
		projectRepo = noopPostgres.NewProjectRepo()
	default:
		dsn := os.Getenv("DATABASE_URL")
		if dsn == "" {
			dsn = "host=localhost user=postgres password=postgres dbname=bunker port=5432 sslmode=disable"
		}

		db, err := postgres.New(dsn)
		if err != nil {
			log.Fatalf("database connection: %v", err)
		}

		userRepo = postgres.NewUserRepo(db)
		projectRepo = postgres.NewProjectRepo(db)
	}

	createUserUC := userUC.NewCreateUserUseCase(userRepo)
	getUserByIDUC := userUC.NewGetUserByIDUseCase(userRepo)
	createProjectUC := projectUC.NewCreateProjectUseCase(projectRepo)
	listProjectsUC := projectUC.NewListProjectsUseCase(projectRepo)

	createUserHandler := userHttpAdapter.NewCreateUserHandler(createUserUC)
	getUserByIDHandler := userHttpAdapter.NewGetUserByIDHandler(getUserByIDUC)
	createProjectHandler := projectHttpAdapter.NewCreateProjectHandler(createProjectUC)
	listProjectsHandler := projectHttpAdapter.NewListProjectsHandler(listProjectsUC)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		w.Write([]byte("route does not exist"))
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(405)
		w.Write([]byte("method is not valid"))
	})
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("http://localhost:8080/swagger/doc.json"),
	))

	apiRouter := chi.NewRouter()
	apiRouter.Mount("/users", userHttpAdapter.Mux(createUserHandler, getUserByIDHandler))
	apiRouter.Mount("/projects", projectHttpAdapter.Mux(createProjectHandler, listProjectsHandler))

	r.Mount("/api", apiRouter)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("server listening on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("shutdown error: %v", err)
	}
}

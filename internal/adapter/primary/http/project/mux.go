package project

import (
	"github.com/go-chi/chi/v5"
)

func Mux(createProject *CreateProjectHandler, listProjects *ListProjectsHandler) *chi.Mux {
	r := chi.NewRouter()
	r.Post("/", createProject.ServeHTTP)
	r.Get("/", listProjects.ServeHTTP)
	return r
}

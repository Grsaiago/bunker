package user

import (
	"github.com/go-chi/chi/v5"
)

func Mux(createUser *CreateUserHandler, getUserByID *GetUserByIDHandler) *chi.Mux {
	r := chi.NewRouter()
	r.Post("/", createUser.ServeHTTP)
	r.Get("/{id}", getUserByID.ServeHTTP)
	return r
}

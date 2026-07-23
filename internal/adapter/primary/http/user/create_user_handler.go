package user

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Grsaiago/bunker/internal/domain/entities"
	primary "github.com/Grsaiago/bunker/internal/ports/primary/user"
)

type CreateUserRequest struct {
	Name      string `json:"name"`
	Coalition string `json:"coalition"`
	Campus    string `json:"campus"`
}

func (r *CreateUserRequest) Validate() error {
	if r.Name == "" {
		return entities.ErrInvalidUserName
	}
	if r.Coalition == "" {
		return entities.ErrInvalidUserCoalition
	}
	if r.Campus == "" {
		return entities.ErrInvalidUserCampus
	}
	return nil
}

type CreateUserResponse struct {
	Id        string `json:"id"`
	Name      string `json:"name"`
	Coalition string `json:"coalition"`
	Campus    string `json:"campus"`
}

type CreateUserHandler struct {
	uc primary.CreateUserUseCase
}

func NewCreateUserHandler(uc primary.CreateUserUseCase) *CreateUserHandler {
	return &CreateUserHandler{uc: uc}
}

func (h *CreateUserHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := req.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	user := &entities.User{
		Name:      req.Name,
		Coalition: req.Coalition,
		Campus:    req.Campus,
	}

	if err := h.uc.Execute(r.Context(), user); err != nil {
		http.Error(w, "failed to create user", http.StatusInternalServerError)
		return
	}

	resp := CreateUserResponse{
		Id:        user.Id,
		Name:      user.Name,
		Coalition: user.Coalition,
		Campus:    user.Campus,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

type GetUserByIDResponse struct {
	Id        string `json:"id"`
	Name      string `json:"name"`
	Coalition string `json:"coalition"`
	Campus    string `json:"campus"`
}

type GetUserByIDHandler struct {
	uc primary.GetUserByIDUseCase
}

func NewGetUserByIDHandler(uc primary.GetUserByIDUseCase) *GetUserByIDHandler {
	return &GetUserByIDHandler{uc: uc}
}

func (h *GetUserByIDHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "user id is required", http.StatusBadRequest)
		return
	}

	user, err := h.uc.Execute(r.Context(), id)
	if err != nil {
		if errors.Is(err, entities.ErrNotFound) {
			http.Error(w, "user not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to get user", http.StatusInternalServerError)
		return
	}

	resp := GetUserByIDResponse{
		Id:        user.Id,
		Name:      user.Name,
		Coalition: user.Coalition,
		Campus:    user.Campus,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

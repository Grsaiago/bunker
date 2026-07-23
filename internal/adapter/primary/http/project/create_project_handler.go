package project

import (
	"encoding/json"
	"net/http"

	"github.com/Grsaiago/bunker/internal/domain/entities"
	primary "github.com/Grsaiago/bunker/internal/ports/primary/project"
)

type CreateProjectRequest struct {
	Name      string `json:"name"`
	BodyID    string `json:"body_id"`
	CreatedBy string `json:"created_by"`
}

func (r *CreateProjectRequest) Validate() error {
	if r.Name == "" {
		return entities.ErrInvalidProjectName
	}
	if r.BodyID == "" {
		return entities.ErrInvalidProjectBodyID
	}
	if r.CreatedBy == "" {
		return entities.ErrInvalidProjectCreator
	}
	return nil
}

type CreateProjectResponse struct {
	Id            string  `json:"id"`
	Name          string  `json:"name"`
	BodyID        string  `json:"body_id"`
	CreatedBy     string  `json:"created_by"`
	LastRevisedAt *string `json:"last_revised_at,omitempty"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}

type CreateProjectHandler struct {
	uc primary.CreateProjectUseCase
}

func NewCreateProjectHandler(uc primary.CreateProjectUseCase) *CreateProjectHandler {
	return &CreateProjectHandler{uc: uc}
}

func (h *CreateProjectHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req CreateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := req.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	proj := &entities.Project{
		Name:      req.Name,
		BodyID:    req.BodyID,
		CreatedBy: req.CreatedBy,
	}

	if err := h.uc.Execute(r.Context(), proj); err != nil {
		http.Error(w, "failed to create project", http.StatusInternalServerError)
		return
	}

	resp := CreateProjectResponse{
		Id:        proj.Id,
		Name:      proj.Name,
		BodyID:    proj.BodyID,
		CreatedBy: proj.CreatedBy,
		CreatedAt: proj.CreatedAt.Format(http.TimeFormat),
		UpdatedAt: proj.UpdatedAt.Format(http.TimeFormat),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

type ListProjectsResponse struct {
	Id        string `json:"id"`
	Name      string `json:"name"`
	BodyID    string `json:"body_id"`
	CreatedBy string `json:"created_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type ListProjectsHandler struct {
	uc primary.ListProjectsUseCase
}

func NewListProjectsHandler(uc primary.ListProjectsUseCase) *ListProjectsHandler {
	return &ListProjectsHandler{uc: uc}
}

func (h *ListProjectsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	projects, err := h.uc.Execute(r.Context())
	if err != nil {
		http.Error(w, "failed to list projects", http.StatusInternalServerError)
		return
	}

	resp := make([]ListProjectsResponse, len(projects))
	for i, p := range projects {
		resp[i] = ListProjectsResponse{
			Id:        p.Id,
			Name:      p.Name,
			BodyID:    p.BodyID,
			CreatedBy: p.CreatedBy,
			CreatedAt: p.CreatedAt.Format(http.TimeFormat),
			UpdatedAt: p.UpdatedAt.Format(http.TimeFormat),
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

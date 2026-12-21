package handler

import (
	"encoding/json"
	"net/http"

	"github.com/shravastee-thakur/hireTrail/backend/internal/model"
	"github.com/shravastee-thakur/hireTrail/backend/internal/repository"
)

type CompanyHandler struct {
	repo *repository.CompanyRepository
}

func NewCompanyHandler(repo *repository.CompanyRepository) *CompanyHandler {
	return &CompanyHandler{repo: repo}
}

// CreateCompanyRequest is the DTO for incoming requests
type CreateCompanyRequest struct {
	UserID     string `json:"user_id"`
	Name       string `json:"name"`
	CareersURL string `json:"careers_url"`
}

func (h *CompanyHandler) Create(w http.ResponseWriter, r *http.Request) {
	// 1. Parse the JSON body
	var req CreateCompanyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid JSON format"})
		return
	}

	// 2. Basic validation
	if req.Name == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "name is required"})
		return
	}

	// 3. Map DTO to internal model
	company := &model.Company{
		UserID:     req.UserID,
		Name:       req.Name,
		CareersURL: req.CareersURL,
	}

	// 4. Call repository
	if err := h.repo.Create(r.Context(), company); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to create company"})
		return
	}

	// 5. Return success
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(company)
}

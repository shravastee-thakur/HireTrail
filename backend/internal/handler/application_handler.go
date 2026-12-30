package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/shravastee-thakur/hireTrail/backend/internal/middleware"
	"github.com/shravastee-thakur/hireTrail/backend/internal/model"
	"github.com/shravastee-thakur/hireTrail/backend/internal/repository"
	"github.com/shravastee-thakur/hireTrail/backend/internal/service"
	appvalidator "github.com/shravastee-thakur/hireTrail/backend/internal/validator"
)

type ApplicationHandler struct {
	svc *service.ApplicationService
}

func NewApplicationHandler(svc *service.ApplicationService) *ApplicationHandler {
	return &ApplicationHandler{svc: svc}
}

type CreateApplicationRequest struct {
	CompanyID string `json:"company_id" validate:"required,uuid"`
	RoleTitle string `json:"role_title" validate:"required,min=2,max=255"`
	JobURL    string `json:"job_url" validate:"omitempty,url"`
	Location  string `json:"location" validate:"omitempty,max=100"`
	WorkMode  string `json:"work_mode" validate:"omitempty,oneof=REMOTE ONSITE HYBRID"`
	Source    string `json:"source" validate:"omitempty,max=100"`
}

type UpdateStatusRequest struct {
	Status string `json:"status" validate:"required"`
}
type AddNoteRequest struct {
	Note  string `json:"note" validate:"required,min=1"`
	Actor string `json:"actor" validate:"omitempty,oneof=USER COMPANY"`
}

type UpdateApplicationRequest struct {
	RoleTitle string `json:"role_title" validate:"required,min=2,max=255"`
	JobURL    string `json:"job_url" validate:"omitempty,url"`
	Location  string `json:"location" validate:"omitempty,max=100"`
	WorkMode  string `json:"work_mode" validate:"omitempty,oneof=REMOTE ONSITE HYBRID"`
	Source    string `json:"source" validate:"omitempty,max=100"`
}

func (h *ApplicationHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
		return
	}

	var req CreateApplicationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid JSON format"})
		return
	}

	if err := appvalidator.ValidateStruct(req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	app := &model.Application{
		UserID:    userID,
		CompanyID: req.CompanyID,
		RoleTitle: req.RoleTitle,
		JobURL:    req.JobURL,
		Location:  req.Location,
		WorkMode:  req.WorkMode,
		Source:    req.Source,
		Status:    string(model.StatusApplied),
	}

	if err := h.svc.Create(r.Context(), app); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(app)
}

func (h *ApplicationHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
		return
	}

	id := chi.URLParam(r, "id")

	app, err := h.svc.GetByIDAndUser(r.Context(), id, userID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to get application"})
		return
	}

	if app == nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "application not found"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(app)
}

func (h *ApplicationHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
		return
	}

	query := r.URL.Query()

	page, _ := strconv.Atoi(query.Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(query.Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 20
	}

	filter := repository.ListFilter{
		Status:    query.Get("status"),
		CompanyID: query.Get("company_id"),
		Page:      page,
		Limit:     limit,
		SortBy:    query.Get("sort_by"),
		Order:     query.Get("order"),
	}

	apps, total, err := h.svc.ListFiltered(r.Context(), userID, filter)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to list applications"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data":  apps,
		"page":  page,
		"limit": limit,
		"total": total,
	})
}

func (h *ApplicationHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
		return
	}

	id := chi.URLParam(r, "id")

	var req UpdateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid JSON format"})
		return
	}

	if err := appvalidator.ValidateStruct(req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	newStatus := model.ApplicationStatus(req.Status)
	if !model.IsValidStatus(newStatus) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid status"})
		return
	}

	if err := h.svc.UpdateStatus(r.Context(), id, userID, newStatus); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "status updated",
		"status":  req.Status,
	})
}

func (h *ApplicationHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
		return
	}

	id := chi.URLParam(r, "id")

	var req UpdateApplicationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid JSON format"})
		return
	}

	if err := appvalidator.ValidateStruct(req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	if err := h.svc.Update(r.Context(), id, userID, req.RoleTitle, req.JobURL, req.Location, req.WorkMode, req.Source); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "application updated"})
}

func (h *ApplicationHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID((r.Context()))
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
		return
	}

	id := chi.URLParam(r, "id")

	if err := h.svc.Delete(r.Context(), id, userID); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusNoContent)

}

func (h *ApplicationHandler) AddNote(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
		return
	}

	id := chi.URLParam(r, "id")

	var req AddNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid JSON format"})
		return
	}

	if err := appvalidator.ValidateStruct(req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	actor := model.ActorUser
	if req.Actor == "COMPANY" {
		actor = model.ActorCompany
	}

	if err := h.svc.AddNote(r.Context(), id, userID, req.Note, actor); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "note added"})
}

func (h *ApplicationHandler) GetTimeline(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
		return
	}

	id := chi.URLParam(r, "id")

	events, err := h.svc.GetTimeline(r.Context(), id, userID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data":  events,
		"count": len(events),
	})
}

package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"biocad/internal/repository"
)

// Handler HTTP API
type Handler struct {
	repo *repository.Repository
}

// NewHandler создаёт обработчик API
func NewHandler(repo *repository.Repository) *Handler {
	return &Handler{repo: repo}
}

// GetUnitGUIDs возвращает список уникальных unit_guid с пагинацией
func (h *Handler) GetUnitGUIDs(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	guids, total, err := h.repo.GetUnitGUIDsPaginated(r.Context(), page, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	totalPages := (total + limit - 1) / limit
	if totalPages < 1 {
		totalPages = 1
	}

	resp := map[string]interface{}{
		"data":        guids,
		"total":       total,
		"page":        page,
		"limit":       limit,
		"total_pages": totalPages,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// GetMessagesByUnitGUID возвращает сообщения по unit_guid с пагинацией
func (h *Handler) GetMessagesByUnitGUID(w http.ResponseWriter, r *http.Request) {
	unitGUID := r.PathValue("guid")
	if unitGUID == "" {
		http.Error(w, "unit_guid required", http.StatusBadRequest)
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	result, err := h.repo.GetMessagesByUnitGUIDPaginated(r.Context(), unitGUID, page, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := map[string]interface{}{
		"data":        result.Data,
		"total":       result.Total,
		"page":        result.Page,
		"limit":       result.Limit,
		"total_pages": result.TotalPages,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

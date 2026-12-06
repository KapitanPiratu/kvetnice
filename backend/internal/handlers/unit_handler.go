package handlers

import (
	"encoding/json"
	"kvetnice/backend/internal/repository"
	"log"
	"net/http"
)

type UnitHandler struct {
	repo *repository.UnitRepository
}

func NewUnitHandler(repo *repository.UnitRepository) *UnitHandler {
	return &UnitHandler{repo: repo}
}

func (h *UnitHandler) GetAllUnits(w http.ResponseWriter, r *http.Request) {
	units, err := h.repo.GetAll()
	if err != nil {
		log.Printf("Error when loading units: %v", err)
		http.Error(w, `{"error": "Internal Server Error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(units)
}

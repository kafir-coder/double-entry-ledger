package http

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kafir-coder/double-entry-ledger/internal/service"
)

// CurrencyHandler handles currency HTTP requests
type CurrencyHandler struct {
	service *service.CurrencyService
}

// NewCurrencyHandler creates a new currency handler
func NewCurrencyHandler(s *service.CurrencyService) *CurrencyHandler {
	return &CurrencyHandler{service: s}
}

// CreateCurrencyRequest represents a request to create a currency
type CreateCurrencyRequest struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	Precision int    `json:"precision"`
}

// CurrencyResponse represents a currency in API responses
type CurrencyResponse struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Precision int    `json:"precision"`
	IsActive  bool   `json:"is_active"`
}

// Create handles POST /api/v1/currencies
func (h *CurrencyHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateCurrencyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, err)
		return
	}

	currency, err := h.service.Create(r.Context(), service.CreateCurrencyInput{
		Code:      req.Code,
		Name:      req.Name,
		Precision: req.Precision,
	})
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusCreated, CurrencyResponse{
		ID:        currency.ID.String(),
		Code:      currency.Code,
		Name:      currency.Name,
		Precision: currency.Precision,
		IsActive:  currency.IsActive,
	})
}

// GetByID handles GET /api/v1/currencies/{id}
func (h *CurrencyHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid currency ID", http.StatusBadRequest)
		return
	}

	currency, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, CurrencyResponse{
		ID:        currency.ID.String(),
		Code:      currency.Code,
		Name:      currency.Name,
		Precision: currency.Precision,
		IsActive:  currency.IsActive,
	})
}

// List handles GET /api/v1/currencies
func (h *CurrencyHandler) List(w http.ResponseWriter, r *http.Request) {
	currencies, err := h.service.List(r.Context())
	if err != nil {
		respondError(w, err)
		return
	}

	response := make([]CurrencyResponse, len(currencies))
	for i, c := range currencies {
		response[i] = CurrencyResponse{
			ID:        c.ID.String(),
			Code:      c.Code,
			Name:      c.Name,
			Precision: c.Precision,
			IsActive:  c.IsActive,
		}
	}

	respondJSON(w, http.StatusOK, response)
}

// Deactivate handles PUT /api/v1/currencies/{id}/deactivate
func (h *CurrencyHandler) Deactivate(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid currency ID", http.StatusBadRequest)
		return
	}

	if err := h.service.Deactivate(r.Context(), id); err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "currency deactivated"})
}

// Activate handles PUT /api/v1/currencies/{id}/activate
func (h *CurrencyHandler) Activate(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid currency ID", http.StatusBadRequest)
		return
	}

	if err := h.service.Activate(r.Context(), id); err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "currency activated"})
}

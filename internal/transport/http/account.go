package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kafir-coder/double-entry-ledger/internal/domain"
	"github.com/kafir-coder/double-entry-ledger/internal/service"
)

// AccountHandler handles account HTTP requests
type AccountHandler struct {
	service *service.AccountService
}

// NewAccountHandler creates a new account handler
func NewAccountHandler(s *service.AccountService) *AccountHandler {
	return &AccountHandler{service: s}
}

// CreateAccountRequest represents a request to create an account
type CreateAccountRequest struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	CurrencyID string `json:"currency_id"`
}

// UpdateAccountRequest represents a request to update an account
type UpdateAccountRequest struct {
	Name string `json:"name"`
}

// AccountResponse represents an account in API responses
type AccountResponse struct {
	ID         string `json:"id"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	CurrencyID string `json:"currency_id"`
	Balance    string `json:"balance"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

// EntryResponse represents an entry in API responses
type EntryResponse struct {
	ID            string `json:"id"`
	TransactionID string `json:"transaction_id"`
	AccountID     string `json:"account_id"`
	Type          string `json:"type"`
	Amount        string `json:"amount"`
	CurrencyID    string `json:"currency_id"`
	CreatedAt     string `json:"created_at"`
}

// Create handles POST /api/v1/accounts
func (h *AccountHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, err)
		return
	}

	currencyID, err := uuid.Parse(req.CurrencyID)
	if err != nil {
		http.Error(w, "invalid currency ID", http.StatusBadRequest)
		return
	}

	account, err := h.service.Create(r.Context(), service.CreateAccountInput{
		Code:       req.Code,
		Name:       req.Name,
		Type:       domain.AccountType(req.Type),
		CurrencyID: currencyID,
	})
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusCreated, AccountResponse{
		ID:         account.ID.String(),
		Code:       account.Code,
		Name:       account.Name,
		Type:       string(account.Type),
		CurrencyID: account.CurrencyID.String(),
		Balance:    account.Balance.String(),
		CreatedAt:  account.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:  account.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

// GetByID handles GET /api/v1/accounts/{id}
func (h *AccountHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid account ID", http.StatusBadRequest)
		return
	}

	account, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, AccountResponse{
		ID:         account.ID.String(),
		Code:       account.Code,
		Name:       account.Name,
		Type:       string(account.Type),
		CurrencyID: account.CurrencyID.String(),
		Balance:    account.Balance.String(),
		CreatedAt:  account.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:  account.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

// List handles GET /api/v1/accounts
func (h *AccountHandler) List(w http.ResponseWriter, r *http.Request) {
	input := service.ListAccountsInput{
		Limit:  100, // default
		Offset: 0,
	}

	// Parse query parameters
	if typeStr := r.URL.Query().Get("type"); typeStr != "" {
		accountType := domain.AccountType(typeStr)
		input.Type = &accountType
	}

	if currencyIDStr := r.URL.Query().Get("currency_id"); currencyIDStr != "" {
		currencyID, err := uuid.Parse(currencyIDStr)
		if err == nil {
			input.CurrencyID = &currencyID
		}
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 {
			input.Limit = limit
		}
	}

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil && offset >= 0 {
			input.Offset = offset
		}
	}

	accounts, err := h.service.List(r.Context(), input)
	if err != nil {
		respondError(w, err)
		return
	}

	response := make([]AccountResponse, len(accounts))
	for i, a := range accounts {
		response[i] = AccountResponse{
			ID:         a.ID.String(),
			Code:       a.Code,
			Name:       a.Name,
			Type:       string(a.Type),
			CurrencyID: a.CurrencyID.String(),
			Balance:    a.Balance.String(),
			CreatedAt:  a.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt:  a.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
	}

	respondJSON(w, http.StatusOK, response)
}

// GetEntries handles GET /api/v1/accounts/{id}/entries
func (h *AccountHandler) GetEntries(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid account ID", http.StatusBadRequest)
		return
	}

	limit := 100
	offset := 0

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	entries, err := h.service.GetEntries(r.Context(), id, limit, offset)
	if err != nil {
		respondError(w, err)
		return
	}

	response := make([]EntryResponse, len(entries))
	for i, e := range entries {
		response[i] = EntryResponse{
			ID:            e.ID.String(),
			TransactionID: e.TransactionID.String(),
			AccountID:     e.AccountID.String(),
			Type:          string(e.Type),
			Amount:        e.Amount.String(),
			CurrencyID:    e.CurrencyID.String(),
			CreatedAt:     e.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
	}

	respondJSON(w, http.StatusOK, response)
}

// Update handles PUT /api/v1/accounts/{id}
func (h *AccountHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid account ID", http.StatusBadRequest)
		return
	}

	var req UpdateAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, err)
		return
	}

	account, err := h.service.Update(r.Context(), service.UpdateAccountInput{
		ID:   id,
		Name: req.Name,
	})
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, AccountResponse{
		ID:         account.ID.String(),
		Code:       account.Code,
		Name:       account.Name,
		Type:       string(account.Type),
		CurrencyID: account.CurrencyID.String(),
		Balance:    account.Balance.String(),
		CreatedAt:  account.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:  account.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

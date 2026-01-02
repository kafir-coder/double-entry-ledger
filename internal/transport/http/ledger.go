package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kafir-coder/double-entry-ledger/internal/domain"
	"github.com/kafir-coder/double-entry-ledger/internal/service"
	"github.com/shopspring/decimal"
)

// LedgerHandler handles ledger HTTP requests
type LedgerHandler struct {
	service *service.LedgerService
}

// NewLedgerHandler creates a new ledger handler
func NewLedgerHandler(s *service.LedgerService) *LedgerHandler {
	return &LedgerHandler{service: s}
}

// CreateTransactionRequest represents a request to create a transaction
type CreateTransactionRequest struct {
	Reference   string         `json:"reference"`
	Description string         `json:"description"`
	Entries     []EntryRequest `json:"entries"`
}

// EntryRequest represents an entry in a transaction request
type EntryRequest struct {
	AccountID string `json:"account_id"`
	Type      string `json:"type"`
	Amount    string `json:"amount"`
}

// TransferRequest represents a request to transfer between accounts
type TransferRequest struct {
	FromAccountID string `json:"from_account_id"`
	ToAccountID   string `json:"to_account_id"`
	Amount        string `json:"amount"`
	Reference     string `json:"reference"`
	Description   string `json:"description"`
}

// ReverseTransactionRequest represents a request to reverse a transaction
type ReverseTransactionRequest struct {
	Reference string `json:"reference"`
}

// TransactionResponse represents a transaction in API responses
type TransactionResponse struct {
	ID          string          `json:"id"`
	Reference   string          `json:"reference"`
	Description string          `json:"description"`
	Entries     []EntryResponse `json:"entries"`
	PostedAt    string          `json:"posted_at"`
	CreatedAt   string          `json:"created_at"`
}

func mapTransactionToResponse(txn *domain.Transaction) TransactionResponse {
	entries := make([]EntryResponse, len(txn.Entries))
	for i, e := range txn.Entries {
		entries[i] = EntryResponse{
			ID:            e.ID.String(),
			TransactionID: e.TransactionID.String(),
			AccountID:     e.AccountID.String(),
			Type:          string(e.Type),
			Amount:        e.Amount.String(),
			CurrencyID:    e.CurrencyID.String(),
			CreatedAt:     e.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
	}

	return TransactionResponse{
		ID:          txn.ID.String(),
		Reference:   txn.Reference,
		Description: txn.Description,
		Entries:     entries,
		PostedAt:    txn.PostedAt.Format("2006-01-02T15:04:05Z07:00"),
		CreatedAt:   txn.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// CreateTransaction handles POST /api/v1/transactions
func (h *LedgerHandler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var req CreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, err)
		return
	}

	entries := make([]service.EntryInput, len(req.Entries))
	for i, e := range req.Entries {
		accountID, err := uuid.Parse(e.AccountID)
		if err != nil {
			http.Error(w, "invalid account ID in entry", http.StatusBadRequest)
			return
		}

		amount, err := decimal.NewFromString(e.Amount)
		if err != nil {
			http.Error(w, "invalid amount in entry", http.StatusBadRequest)
			return
		}

		entries[i] = service.EntryInput{
			AccountID: accountID,
			Type:      domain.EntryType(e.Type),
			Amount:    amount,
		}
	}

	txn, err := h.service.CreateTransaction(r.Context(), service.CreateTransactionInput{
		Reference:   req.Reference,
		Description: req.Description,
		Entries:     entries,
	})
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusCreated, mapTransactionToResponse(txn))
}

// GetTransaction handles GET /api/v1/transactions/{id}
func (h *LedgerHandler) GetTransaction(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid transaction ID", http.StatusBadRequest)
		return
	}

	txn, err := h.service.GetTransaction(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, mapTransactionToResponse(txn))
}

// ListTransactions handles GET /api/v1/transactions
func (h *LedgerHandler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	input := service.ListTransactionsInput{
		Limit:  100,
		Offset: 0,
	}

	if accountIDStr := r.URL.Query().Get("account_id"); accountIDStr != "" {
		accountID, err := uuid.Parse(accountIDStr)
		if err == nil {
			input.AccountID = &accountID
		}
	}

	if fromDate := r.URL.Query().Get("from_date"); fromDate != "" {
		input.FromDate = &fromDate
	}

	if toDate := r.URL.Query().Get("to_date"); toDate != "" {
		input.ToDate = &toDate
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

	transactions, err := h.service.ListTransactions(r.Context(), input)
	if err != nil {
		respondError(w, err)
		return
	}

	response := make([]TransactionResponse, len(transactions))
	for i, t := range transactions {
		response[i] = mapTransactionToResponse(&t)
	}

	respondJSON(w, http.StatusOK, response)
}

// ReverseTransaction handles POST /api/v1/transactions/{id}/reverse
func (h *LedgerHandler) ReverseTransaction(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid transaction ID", http.StatusBadRequest)
		return
	}

	var req ReverseTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, err)
		return
	}

	txn, err := h.service.ReverseTransaction(r.Context(), id, req.Reference)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusCreated, mapTransactionToResponse(txn))
}

// Transfer handles POST /api/v1/transfer
func (h *LedgerHandler) Transfer(w http.ResponseWriter, r *http.Request) {
	var req TransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, err)
		return
	}

	fromAccountID, err := uuid.Parse(req.FromAccountID)
	if err != nil {
		http.Error(w, "invalid from_account_id", http.StatusBadRequest)
		return
	}

	toAccountID, err := uuid.Parse(req.ToAccountID)
	if err != nil {
		http.Error(w, "invalid to_account_id", http.StatusBadRequest)
		return
	}

	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		http.Error(w, "invalid amount", http.StatusBadRequest)
		return
	}

	txn, err := h.service.Transfer(r.Context(), service.TransferInput{
		FromAccountID: fromAccountID,
		ToAccountID:   toAccountID,
		Amount:        amount,
		Reference:     req.Reference,
		Description:   req.Description,
	})
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusCreated, mapTransactionToResponse(txn))
}

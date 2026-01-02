package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/kafir-coder/double-entry-ledger/internal/domain"
)

// Response represents a standard API response
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
}

// ErrorInfo represents error details
type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// respondJSON writes a JSON response
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	response := Response{
		Success: true,
		Data:    data,
	}

	w.WriteHeader(status)
	json.NewEncoder(w).Encode(response)
}

// respondError writes an error response
func respondError(w http.ResponseWriter, err error) {
	status, code := mapError(err)

	response := Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    code,
			Message: err.Error(),
		},
	}

	w.WriteHeader(status)
	json.NewEncoder(w).Encode(response)
}

// mapError maps domain errors to HTTP status codes
func mapError(err error) (int, string) {
	switch {
	// Not found errors
	case errors.Is(err, domain.ErrAccountNotFound):
		return http.StatusNotFound, "ACCOUNT_NOT_FOUND"
	case errors.Is(err, domain.ErrCurrencyNotFound):
		return http.StatusNotFound, "CURRENCY_NOT_FOUND"
	case errors.Is(err, domain.ErrTransactionNotFound):
		return http.StatusNotFound, "TRANSACTION_NOT_FOUND"

	// Conflict errors
	case errors.Is(err, domain.ErrAccountCodeExists):
		return http.StatusConflict, "ACCOUNT_CODE_EXISTS"
	case errors.Is(err, domain.ErrCurrencyCodeExists):
		return http.StatusConflict, "CURRENCY_CODE_EXISTS"

	// Validation errors
	case errors.Is(err, domain.ErrInvalidAccountCode):
		return http.StatusBadRequest, "INVALID_ACCOUNT_CODE"
	case errors.Is(err, domain.ErrInvalidAccountName):
		return http.StatusBadRequest, "INVALID_ACCOUNT_NAME"
	case errors.Is(err, domain.ErrInvalidAccountType):
		return http.StatusBadRequest, "INVALID_ACCOUNT_TYPE"
	case errors.Is(err, domain.ErrInvalidCurrencyCode):
		return http.StatusBadRequest, "INVALID_CURRENCY_CODE"
	case errors.Is(err, domain.ErrInvalidCurrencyName):
		return http.StatusBadRequest, "INVALID_CURRENCY_NAME"
	case errors.Is(err, domain.ErrInvalidCurrencyPrecision):
		return http.StatusBadRequest, "INVALID_CURRENCY_PRECISION"
	case errors.Is(err, domain.ErrInvalidEntryType):
		return http.StatusBadRequest, "INVALID_ENTRY_TYPE"
	case errors.Is(err, domain.ErrInvalidEntryAmount):
		return http.StatusBadRequest, "INVALID_ENTRY_AMOUNT"
	case errors.Is(err, domain.ErrInsufficientEntries):
		return http.StatusBadRequest, "INSUFFICIENT_ENTRIES"
	case errors.Is(err, domain.ErrUnbalancedTransaction):
		return http.StatusBadRequest, "UNBALANCED_TRANSACTION"
	case errors.Is(err, domain.ErrCurrencyMismatch):
		return http.StatusBadRequest, "CURRENCY_MISMATCH"

	default:
		return http.StatusInternalServerError, "INTERNAL_ERROR"
	}
}

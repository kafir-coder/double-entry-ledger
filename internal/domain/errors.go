package domain

import "errors"

// Account errors
var (
	ErrInvalidAccountCode   = errors.New("account code is required")
	ErrInvalidAccountName   = errors.New("account name is required")
	ErrInvalidAccountType   = errors.New("invalid account type")
	ErrInvalidAccountID     = errors.New("invalid account ID")
	ErrAccountNotFound      = errors.New("account not found")
	ErrAccountCodeExists    = errors.New("account code already exists")
	ErrEntryAccountMismatch = errors.New("entry account ID does not match")
)

// Currency errors
var (
	ErrInvalidCurrency          = errors.New("invalid currency")
	ErrInvalidCurrencyCode      = errors.New("currency code must be 3 characters (ISO 4217)")
	ErrInvalidCurrencyName      = errors.New("currency name is required")
	ErrInvalidCurrencyPrecision = errors.New("currency precision must be between 0 and 8")
	ErrCurrencyNotFound         = errors.New("currency not found")
	ErrCurrencyCodeExists       = errors.New("currency code already exists")
	ErrCurrencyMismatch         = errors.New("entry currency does not match account currency")
)

// Entry errors
var (
	ErrInvalidEntryType   = errors.New("invalid entry type")
	ErrInvalidEntryAmount = errors.New("entry amount must be positive")
)

// Transaction errors
var (
	ErrInsufficientEntries    = errors.New("transaction must have at least 2 entries")
	ErrUnbalancedTransaction  = errors.New("transaction is not balanced: debits must equal credits")
	ErrTransactionNotFound    = errors.New("transaction not found")
	ErrTransactionImmutable   = errors.New("posted transactions cannot be modified")
)

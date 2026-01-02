package domain

import (
	"github.com/google/uuid"
)

// Currency represents a currency in the ledger
type Currency struct {
	ID        uuid.UUID
	Code      string // ISO 4217 code (e.g., USD, EUR, BRL)
	Name      string
	Precision int  // Number of decimal places
	IsActive  bool
}

// NewCurrency creates a new currency with validation
func NewCurrency(code, name string, precision int) (*Currency, error) {
	if len(code) != 3 {
		return nil, ErrInvalidCurrencyCode
	}
	if name == "" {
		return nil, ErrInvalidCurrencyName
	}
	if precision < 0 || precision > 8 {
		return nil, ErrInvalidCurrencyPrecision
	}

	return &Currency{
		ID:        uuid.New(),
		Code:      code,
		Name:      name,
		Precision: precision,
		IsActive:  true,
	}, nil
}

// Deactivate deactivates the currency
func (c *Currency) Deactivate() {
	c.IsActive = false
}

// Activate activates the currency
func (c *Currency) Activate() {
	c.IsActive = true
}

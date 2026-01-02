package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// AccountType represents the type of account in the ledger
type AccountType string

const (
	AccountTypeAsset     AccountType = "ASSET"
	AccountTypeLiability AccountType = "LIABILITY"
	AccountTypeEquity    AccountType = "EQUITY"
	AccountTypeRevenue   AccountType = "REVENUE"
	AccountTypeExpense   AccountType = "EXPENSE"
)

// IsDebitNormal returns true if this account type normally increases with debits
func (at AccountType) IsDebitNormal() bool {
	return at == AccountTypeAsset || at == AccountTypeExpense
}

// IsValid checks if the account type is valid
func (at AccountType) IsValid() bool {
	switch at {
	case AccountTypeAsset, AccountTypeLiability, AccountTypeEquity, AccountTypeRevenue, AccountTypeExpense:
		return true
	}
	return false
}

// Account represents a ledger account
type Account struct {
	ID         uuid.UUID
	Code       string
	Name       string
	Type       AccountType
	CurrencyID uuid.UUID
	Balance    decimal.Decimal
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// NewAccount creates a new account with validation
func NewAccount(code, name string, accountType AccountType, currencyID uuid.UUID) (*Account, error) {
	if code == "" {
		return nil, ErrInvalidAccountCode
	}
	if name == "" {
		return nil, ErrInvalidAccountName
	}
	if !accountType.IsValid() {
		return nil, ErrInvalidAccountType
	}
	if currencyID == uuid.Nil {
		return nil, ErrInvalidCurrency
	}

	now := time.Now()
	return &Account{
		ID:         uuid.New(),
		Code:       code,
		Name:       name,
		Type:       accountType,
		CurrencyID: currencyID,
		Balance:    decimal.Zero,
		CreatedAt:  now,
		UpdatedAt:  now,
	}, nil
}

// ApplyEntry applies an entry to the account balance
func (a *Account) ApplyEntry(entry *Entry) error {
	if entry.AccountID != a.ID {
		return ErrEntryAccountMismatch
	}
	if entry.CurrencyID != a.CurrencyID {
		return ErrCurrencyMismatch
	}

	if a.Type.IsDebitNormal() {
		if entry.Type == EntryTypeDebit {
			a.Balance = a.Balance.Add(entry.Amount)
		} else {
			a.Balance = a.Balance.Sub(entry.Amount)
		}
	} else {
		if entry.Type == EntryTypeCredit {
			a.Balance = a.Balance.Add(entry.Amount)
		} else {
			a.Balance = a.Balance.Sub(entry.Amount)
		}
	}

	a.UpdatedAt = time.Now()
	return nil
}

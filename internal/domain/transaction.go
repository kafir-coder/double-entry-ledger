package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// EntryType represents whether an entry is a debit or credit
type EntryType string

const (
	EntryTypeDebit  EntryType = "DEBIT"
	EntryTypeCredit EntryType = "CREDIT"
)

// IsValid checks if the entry type is valid
func (et EntryType) IsValid() bool {
	return et == EntryTypeDebit || et == EntryTypeCredit
}

// Entry represents a single debit or credit entry in a transaction
type Entry struct {
	ID            uuid.UUID
	TransactionID uuid.UUID
	AccountID     uuid.UUID
	Type          EntryType
	Amount        decimal.Decimal
	CurrencyID    uuid.UUID
	CreatedAt     time.Time
}

// NewEntry creates a new entry with validation
func NewEntry(accountID uuid.UUID, entryType EntryType, amount decimal.Decimal, currencyID uuid.UUID) (*Entry, error) {
	if accountID == uuid.Nil {
		return nil, ErrInvalidAccountID
	}
	if !entryType.IsValid() {
		return nil, ErrInvalidEntryType
	}
	if amount.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidEntryAmount
	}
	if currencyID == uuid.Nil {
		return nil, ErrInvalidCurrency
	}

	return &Entry{
		ID:         uuid.New(),
		AccountID:  accountID,
		Type:       entryType,
		Amount:     amount,
		CurrencyID: currencyID,
		CreatedAt:  time.Now(),
	}, nil
}

// Transaction represents a group of balanced entries
type Transaction struct {
	ID          uuid.UUID
	Reference   string
	Description string
	Entries     []Entry
	PostedAt    time.Time
	CreatedAt   time.Time
}

// NewTransaction creates a new transaction with validation
func NewTransaction(reference, description string, entries []Entry) (*Transaction, error) {
	if len(entries) < 2 {
		return nil, ErrInsufficientEntries
	}

	txn := &Transaction{
		ID:          uuid.New(),
		Reference:   reference,
		Description: description,
		Entries:     entries,
		CreatedAt:   time.Now(),
		PostedAt:    time.Now(),
	}

	// Link entries to transaction
	for i := range txn.Entries {
		txn.Entries[i].TransactionID = txn.ID
	}

	// Validate that the transaction is balanced
	if err := txn.ValidateBalance(); err != nil {
		return nil, err
	}

	return txn, nil
}

// ValidateBalance ensures debits equal credits for each currency
func (t *Transaction) ValidateBalance() error {
	// Group by currency
	balances := make(map[uuid.UUID]struct {
		debits  decimal.Decimal
		credits decimal.Decimal
	})

	for _, entry := range t.Entries {
		bal := balances[entry.CurrencyID]
		if entry.Type == EntryTypeDebit {
			bal.debits = bal.debits.Add(entry.Amount)
		} else {
			bal.credits = bal.credits.Add(entry.Amount)
		}
		balances[entry.CurrencyID] = bal
	}

	// Verify each currency is balanced
	for _, bal := range balances {
		if !bal.debits.Equal(bal.credits) {
			return ErrUnbalancedTransaction
		}
	}

	return nil
}

// TotalDebits returns the total debit amount for a specific currency
func (t *Transaction) TotalDebits(currencyID uuid.UUID) decimal.Decimal {
	total := decimal.Zero
	for _, entry := range t.Entries {
		if entry.CurrencyID == currencyID && entry.Type == EntryTypeDebit {
			total = total.Add(entry.Amount)
		}
	}
	return total
}

// TotalCredits returns the total credit amount for a specific currency
func (t *Transaction) TotalCredits(currencyID uuid.UUID) decimal.Decimal {
	total := decimal.Zero
	for _, entry := range t.Entries {
		if entry.CurrencyID == currencyID && entry.Type == EntryTypeCredit {
			total = total.Add(entry.Amount)
		}
	}
	return total
}

// CreateReversalTransaction creates a reversal transaction for this transaction
func (t *Transaction) CreateReversalTransaction(reference string) (*Transaction, error) {
	reversedEntries := make([]Entry, len(t.Entries))

	for i, entry := range t.Entries {
		reversedType := EntryTypeCredit
		if entry.Type == EntryTypeCredit {
			reversedType = EntryTypeDebit
		}

		reversedEntry, err := NewEntry(entry.AccountID, reversedType, entry.Amount, entry.CurrencyID)
		if err != nil {
			return nil, err
		}
		reversedEntries[i] = *reversedEntry
	}

	return NewTransaction(reference, "Reversal of: "+t.Description, reversedEntries)
}

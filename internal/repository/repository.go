package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/kafir-coder/double-entry-ledger/internal/domain"
)

// CurrencyRepository defines operations for currency persistence
type CurrencyRepository interface {
	Create(ctx context.Context, currency *domain.Currency) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Currency, error)
	GetByCode(ctx context.Context, code string) (*domain.Currency, error)
	List(ctx context.Context) ([]domain.Currency, error)
	Update(ctx context.Context, currency *domain.Currency) error
}

// AccountRepository defines operations for account persistence
type AccountRepository interface {
	Create(ctx context.Context, account *domain.Account) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Account, error)
	GetByCode(ctx context.Context, code string) (*domain.Account, error)
	List(ctx context.Context, filter AccountFilter) ([]domain.Account, error)
	Update(ctx context.Context, account *domain.Account) error
}

// AccountFilter defines filtering options for listing accounts
type AccountFilter struct {
	Type       *domain.AccountType
	CurrencyID *uuid.UUID
	Limit      int
	Offset     int
}

// TransactionRepository defines operations for transaction persistence
type TransactionRepository interface {
	Create(ctx context.Context, transaction *domain.Transaction) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error)
	GetByReference(ctx context.Context, reference string) (*domain.Transaction, error)
	List(ctx context.Context, filter TransactionFilter) ([]domain.Transaction, error)
}

// TransactionFilter defines filtering options for listing transactions
type TransactionFilter struct {
	AccountID *uuid.UUID
	FromDate  *string
	ToDate    *string
	Limit     int
	Offset    int
}

// EntryRepository defines operations for entry persistence
type EntryRepository interface {
	ListByAccountID(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]domain.Entry, error)
	ListByTransactionID(ctx context.Context, transactionID uuid.UUID) ([]domain.Entry, error)
}

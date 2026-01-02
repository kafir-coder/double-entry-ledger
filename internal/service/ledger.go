package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/kafir-coder/double-entry-ledger/internal/domain"
	"github.com/kafir-coder/double-entry-ledger/internal/repository"
	"github.com/shopspring/decimal"
)

// LedgerService handles core ledger operations
type LedgerService struct {
	transactionRepo repository.TransactionRepository
	accountRepo     repository.AccountRepository
	currencyRepo    repository.CurrencyRepository
}

// NewLedgerService creates a new ledger service
func NewLedgerService(
	transactionRepo repository.TransactionRepository,
	accountRepo repository.AccountRepository,
	currencyRepo repository.CurrencyRepository,
) *LedgerService {
	return &LedgerService{
		transactionRepo: transactionRepo,
		accountRepo:     accountRepo,
		currencyRepo:    currencyRepo,
	}
}

// EntryInput represents input for a single entry
type EntryInput struct {
	AccountID uuid.UUID
	Type      domain.EntryType
	Amount    decimal.Decimal
}

// CreateTransactionInput represents input for creating a transaction
type CreateTransactionInput struct {
	Reference   string
	Description string
	Entries     []EntryInput
}

// CreateTransaction creates a new balanced transaction
func (s *LedgerService) CreateTransaction(ctx context.Context, input CreateTransactionInput) (*domain.Transaction, error) {
	if len(input.Entries) < 2 {
		return nil, domain.ErrInsufficientEntries
	}

	// Build entries with validation
	entries := make([]domain.Entry, 0, len(input.Entries))

	for _, e := range input.Entries {
		// Get account to determine currency
		account, err := s.accountRepo.GetByID(ctx, e.AccountID)
		if err != nil {
			return nil, fmt.Errorf("account %s: %w", e.AccountID, err)
		}

		entry, err := domain.NewEntry(e.AccountID, e.Type, e.Amount, account.CurrencyID)
		if err != nil {
			return nil, err
		}
		entries = append(entries, *entry)
	}

	// Create transaction (validates balance)
	txn, err := domain.NewTransaction(input.Reference, input.Description, entries)
	if err != nil {
		return nil, err
	}

	// Persist
	if err := s.transactionRepo.Create(ctx, txn); err != nil {
		return nil, err
	}

	return txn, nil
}

// GetTransaction retrieves a transaction by ID
func (s *LedgerService) GetTransaction(ctx context.Context, id uuid.UUID) (*domain.Transaction, error) {
	return s.transactionRepo.GetByID(ctx, id)
}

// GetTransactionByReference retrieves a transaction by reference
func (s *LedgerService) GetTransactionByReference(ctx context.Context, reference string) (*domain.Transaction, error) {
	return s.transactionRepo.GetByReference(ctx, reference)
}

// ListTransactionsInput represents input for listing transactions
type ListTransactionsInput struct {
	AccountID *uuid.UUID
	FromDate  *string
	ToDate    *string
	Limit     int
	Offset    int
}

// ListTransactions retrieves transactions with optional filtering
func (s *LedgerService) ListTransactions(ctx context.Context, input ListTransactionsInput) ([]domain.Transaction, error) {
	filter := repository.TransactionFilter{
		AccountID: input.AccountID,
		FromDate:  input.FromDate,
		ToDate:    input.ToDate,
		Limit:     input.Limit,
		Offset:    input.Offset,
	}
	return s.transactionRepo.List(ctx, filter)
}

// ReverseTransaction creates a reversal for an existing transaction
func (s *LedgerService) ReverseTransaction(ctx context.Context, id uuid.UUID, reference string) (*domain.Transaction, error) {
	// Get original transaction
	original, err := s.transactionRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Create reversal
	reversal, err := original.CreateReversalTransaction(reference)
	if err != nil {
		return nil, err
	}

	// Persist reversal
	if err := s.transactionRepo.Create(ctx, reversal); err != nil {
		return nil, err
	}

	return reversal, nil
}

// TransferInput represents input for a simple transfer between accounts
type TransferInput struct {
	FromAccountID uuid.UUID
	ToAccountID   uuid.UUID
	Amount        decimal.Decimal
	Reference     string
	Description   string
}

// Transfer performs a simple transfer between two accounts
func (s *LedgerService) Transfer(ctx context.Context, input TransferInput) (*domain.Transaction, error) {
	// Validate accounts and get their currencies
	fromAccount, err := s.accountRepo.GetByID(ctx, input.FromAccountID)
	if err != nil {
		return nil, fmt.Errorf("from account: %w", err)
	}

	toAccount, err := s.accountRepo.GetByID(ctx, input.ToAccountID)
	if err != nil {
		return nil, fmt.Errorf("to account: %w", err)
	}

	// Verify same currency for simple transfer
	if fromAccount.CurrencyID != toAccount.CurrencyID {
		return nil, domain.ErrCurrencyMismatch
	}

	// Create entries based on account types
	entries := []EntryInput{
		{
			AccountID: input.FromAccountID,
			Type:      getDebitType(fromAccount.Type, false), // Decrease from account
			Amount:    input.Amount,
		},
		{
			AccountID: input.ToAccountID,
			Type:      getDebitType(toAccount.Type, true), // Increase to account
			Amount:    input.Amount,
		},
	}

	return s.CreateTransaction(ctx, CreateTransactionInput{
		Reference:   input.Reference,
		Description: input.Description,
		Entries:     entries,
	})
}

// getDebitType returns the entry type needed to increase or decrease an account
func getDebitType(accountType domain.AccountType, increase bool) domain.EntryType {
	isDebitNormal := accountType.IsDebitNormal()

	if increase {
		if isDebitNormal {
			return domain.EntryTypeDebit
		}
		return domain.EntryTypeCredit
	}

	// decrease
	if isDebitNormal {
		return domain.EntryTypeCredit
	}
	return domain.EntryTypeDebit
}

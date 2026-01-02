package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/kafir-coder/double-entry-ledger/internal/domain"
	"github.com/kafir-coder/double-entry-ledger/internal/repository"
)

// AccountService handles account business logic
type AccountService struct {
	accountRepo  repository.AccountRepository
	currencyRepo repository.CurrencyRepository
	entryRepo    repository.EntryRepository
}

// NewAccountService creates a new account service
func NewAccountService(
	accountRepo repository.AccountRepository,
	currencyRepo repository.CurrencyRepository,
	entryRepo repository.EntryRepository,
) *AccountService {
	return &AccountService{
		accountRepo:  accountRepo,
		currencyRepo: currencyRepo,
		entryRepo:    entryRepo,
	}
}

// CreateAccountInput represents input for creating an account
type CreateAccountInput struct {
	Code       string
	Name       string
	Type       domain.AccountType
	CurrencyID uuid.UUID
}

// Create creates a new account
func (s *AccountService) Create(ctx context.Context, input CreateAccountInput) (*domain.Account, error) {
	// Verify currency exists
	_, err := s.currencyRepo.GetByID(ctx, input.CurrencyID)
	if err != nil {
		return nil, err
	}

	account, err := domain.NewAccount(input.Code, input.Name, input.Type, input.CurrencyID)
	if err != nil {
		return nil, err
	}

	if err := s.accountRepo.Create(ctx, account); err != nil {
		return nil, err
	}

	return account, nil
}

// GetByID retrieves an account by ID
func (s *AccountService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	return s.accountRepo.GetByID(ctx, id)
}

// GetByCode retrieves an account by code
func (s *AccountService) GetByCode(ctx context.Context, code string) (*domain.Account, error) {
	return s.accountRepo.GetByCode(ctx, code)
}

// ListAccountsInput represents input for listing accounts
type ListAccountsInput struct {
	Type       *domain.AccountType
	CurrencyID *uuid.UUID
	Limit      int
	Offset     int
}

// List retrieves accounts with optional filtering
func (s *AccountService) List(ctx context.Context, input ListAccountsInput) ([]domain.Account, error) {
	filter := repository.AccountFilter{
		Type:       input.Type,
		CurrencyID: input.CurrencyID,
		Limit:      input.Limit,
		Offset:     input.Offset,
	}
	return s.accountRepo.List(ctx, filter)
}

// GetEntries retrieves entries for an account
func (s *AccountService) GetEntries(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]domain.Entry, error) {
	// Verify account exists
	_, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}

	return s.entryRepo.ListByAccountID(ctx, accountID, limit, offset)
}

// UpdateAccountInput represents input for updating an account
type UpdateAccountInput struct {
	ID   uuid.UUID
	Name string
}

// Update updates an account name
func (s *AccountService) Update(ctx context.Context, input UpdateAccountInput) (*domain.Account, error) {
	account, err := s.accountRepo.GetByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	account.Name = input.Name
	if err := s.accountRepo.Update(ctx, account); err != nil {
		return nil, err
	}

	return account, nil
}

package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/kafir-coder/double-entry-ledger/internal/domain"
	"github.com/kafir-coder/double-entry-ledger/internal/repository"
)

// CurrencyService handles currency business logic
type CurrencyService struct {
	repo repository.CurrencyRepository
}

// NewCurrencyService creates a new currency service
func NewCurrencyService(repo repository.CurrencyRepository) *CurrencyService {
	return &CurrencyService{repo: repo}
}

// CreateCurrencyInput represents input for creating a currency
type CreateCurrencyInput struct {
	Code      string
	Name      string
	Precision int
}

// Create creates a new currency
func (s *CurrencyService) Create(ctx context.Context, input CreateCurrencyInput) (*domain.Currency, error) {
	currency, err := domain.NewCurrency(input.Code, input.Name, input.Precision)
	if err != nil {
		return nil, err
	}

	if err := s.repo.Create(ctx, currency); err != nil {
		return nil, err
	}

	return currency, nil
}

// GetByID retrieves a currency by ID
func (s *CurrencyService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Currency, error) {
	return s.repo.GetByID(ctx, id)
}

// GetByCode retrieves a currency by code
func (s *CurrencyService) GetByCode(ctx context.Context, code string) (*domain.Currency, error) {
	return s.repo.GetByCode(ctx, code)
}

// List retrieves all currencies
func (s *CurrencyService) List(ctx context.Context) ([]domain.Currency, error) {
	return s.repo.List(ctx)
}

// Deactivate deactivates a currency
func (s *CurrencyService) Deactivate(ctx context.Context, id uuid.UUID) error {
	currency, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	currency.Deactivate()
	return s.repo.Update(ctx, currency)
}

// Activate activates a currency
func (s *CurrencyService) Activate(ctx context.Context, id uuid.UUID) error {
	currency, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	currency.Activate()
	return s.repo.Update(ctx, currency)
}

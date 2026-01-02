package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kafir-coder/double-entry-ledger/internal/domain"
)

// CurrencyRepository implements repository.CurrencyRepository
type CurrencyRepository struct {
	pool *pgxpool.Pool
}

// NewCurrencyRepository creates a new currency repository
func NewCurrencyRepository(pool *pgxpool.Pool) *CurrencyRepository {
	return &CurrencyRepository{pool: pool}
}

// Create inserts a new currency
func (r *CurrencyRepository) Create(ctx context.Context, currency *domain.Currency) error {
	query := `
		INSERT INTO currencies (id, code, name, precision, is_active)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.pool.Exec(ctx, query,
		currency.ID,
		currency.Code,
		currency.Name,
		currency.Precision,
		currency.IsActive,
	)
	if err != nil {
		if isPgUniqueViolation(err) {
			return domain.ErrCurrencyCodeExists
		}
		return err
	}

	return nil
}

// GetByID retrieves a currency by ID
func (r *CurrencyRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Currency, error) {
	query := `
		SELECT id, code, name, precision, is_active
		FROM currencies
		WHERE id = $1
	`

	currency := &domain.Currency{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&currency.ID,
		&currency.Code,
		&currency.Name,
		&currency.Precision,
		&currency.IsActive,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrCurrencyNotFound
		}
		return nil, err
	}

	return currency, nil
}

// GetByCode retrieves a currency by code
func (r *CurrencyRepository) GetByCode(ctx context.Context, code string) (*domain.Currency, error) {
	query := `
		SELECT id, code, name, precision, is_active
		FROM currencies
		WHERE code = $1
	`

	currency := &domain.Currency{}
	err := r.pool.QueryRow(ctx, query, code).Scan(
		&currency.ID,
		&currency.Code,
		&currency.Name,
		&currency.Precision,
		&currency.IsActive,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrCurrencyNotFound
		}
		return nil, err
	}

	return currency, nil
}

// List retrieves all currencies
func (r *CurrencyRepository) List(ctx context.Context) ([]domain.Currency, error) {
	query := `
		SELECT id, code, name, precision, is_active
		FROM currencies
		ORDER BY code
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var currencies []domain.Currency
	for rows.Next() {
		var c domain.Currency
		if err := rows.Scan(&c.ID, &c.Code, &c.Name, &c.Precision, &c.IsActive); err != nil {
			return nil, err
		}
		currencies = append(currencies, c)
	}

	return currencies, rows.Err()
}

// Update updates a currency
func (r *CurrencyRepository) Update(ctx context.Context, currency *domain.Currency) error {
	query := `
		UPDATE currencies
		SET name = $2, precision = $3, is_active = $4, updated_at = NOW()
		WHERE id = $1
	`

	result, err := r.pool.Exec(ctx, query,
		currency.ID,
		currency.Name,
		currency.Precision,
		currency.IsActive,
	)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return domain.ErrCurrencyNotFound
	}

	return nil
}

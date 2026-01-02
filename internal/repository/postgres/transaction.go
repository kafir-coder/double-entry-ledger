package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kafir-coder/double-entry-ledger/internal/domain"
	"github.com/kafir-coder/double-entry-ledger/internal/repository"
)

// TransactionRepository implements repository.TransactionRepository
type TransactionRepository struct {
	pool *pgxpool.Pool
}

// NewTransactionRepository creates a new transaction repository
func NewTransactionRepository(pool *pgxpool.Pool) *TransactionRepository {
	return &TransactionRepository{pool: pool}
}

// Create inserts a new transaction with its entries
func (r *TransactionRepository) Create(ctx context.Context, txn *domain.Transaction) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Insert transaction
	txnQuery := `
		INSERT INTO transactions (id, reference, description, posted_at, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err = tx.Exec(ctx, txnQuery,
		txn.ID,
		txn.Reference,
		txn.Description,
		txn.PostedAt,
		txn.CreatedAt,
	)
	if err != nil {
		return err
	}

	// Insert entries
	entryQuery := `
		INSERT INTO entries (id, transaction_id, account_id, entry_type, amount, currency_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	for _, entry := range txn.Entries {
		_, err = tx.Exec(ctx, entryQuery,
			entry.ID,
			entry.TransactionID,
			entry.AccountID,
			entry.Type,
			entry.Amount,
			entry.CurrencyID,
			entry.CreatedAt,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

// GetByID retrieves a transaction by ID with its entries
func (r *TransactionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error) {
	txnQuery := `
		SELECT id, reference, description, posted_at, created_at
		FROM transactions
		WHERE id = $1
	`

	txn := &domain.Transaction{}
	err := r.pool.QueryRow(ctx, txnQuery, id).Scan(
		&txn.ID,
		&txn.Reference,
		&txn.Description,
		&txn.PostedAt,
		&txn.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrTransactionNotFound
		}
		return nil, err
	}

	// Get entries
	entries, err := r.getEntriesByTransactionID(ctx, id)
	if err != nil {
		return nil, err
	}
	txn.Entries = entries

	return txn, nil
}

// GetByReference retrieves a transaction by reference
func (r *TransactionRepository) GetByReference(ctx context.Context, reference string) (*domain.Transaction, error) {
	txnQuery := `
		SELECT id, reference, description, posted_at, created_at
		FROM transactions
		WHERE reference = $1
	`

	txn := &domain.Transaction{}
	err := r.pool.QueryRow(ctx, txnQuery, reference).Scan(
		&txn.ID,
		&txn.Reference,
		&txn.Description,
		&txn.PostedAt,
		&txn.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrTransactionNotFound
		}
		return nil, err
	}

	// Get entries
	entries, err := r.getEntriesByTransactionID(ctx, txn.ID)
	if err != nil {
		return nil, err
	}
	txn.Entries = entries

	return txn, nil
}

// List retrieves transactions with optional filtering
func (r *TransactionRepository) List(ctx context.Context, filter repository.TransactionFilter) ([]domain.Transaction, error) {
	var conditions []string
	var args []interface{}
	argNum := 1

	baseQuery := `
		SELECT DISTINCT t.id, t.reference, t.description, t.posted_at, t.created_at
		FROM transactions t
	`

	if filter.AccountID != nil {
		baseQuery += " JOIN entries e ON t.id = e.transaction_id"
		conditions = append(conditions, fmt.Sprintf("e.account_id = $%d", argNum))
		args = append(args, *filter.AccountID)
		argNum++
	}

	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("t.posted_at >= $%d", argNum))
		args = append(args, *filter.FromDate)
		argNum++
	}

	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("t.posted_at <= $%d", argNum))
		args = append(args, *filter.ToDate)
		argNum++
	}

	query := baseQuery
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += " ORDER BY t.posted_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", filter.Limit)
	}
	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET %d", filter.Offset)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []domain.Transaction
	for rows.Next() {
		var t domain.Transaction
		if err := rows.Scan(
			&t.ID, &t.Reference, &t.Description, &t.PostedAt, &t.CreatedAt,
		); err != nil {
			return nil, err
		}

		// Get entries for each transaction
		entries, err := r.getEntriesByTransactionID(ctx, t.ID)
		if err != nil {
			return nil, err
		}
		t.Entries = entries

		transactions = append(transactions, t)
	}

	return transactions, rows.Err()
}

func (r *TransactionRepository) getEntriesByTransactionID(ctx context.Context, transactionID uuid.UUID) ([]domain.Entry, error) {
	query := `
		SELECT id, transaction_id, account_id, entry_type, amount, currency_id, created_at
		FROM entries
		WHERE transaction_id = $1
		ORDER BY created_at
	`

	rows, err := r.pool.Query(ctx, query, transactionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []domain.Entry
	for rows.Next() {
		var e domain.Entry
		if err := rows.Scan(
			&e.ID, &e.TransactionID, &e.AccountID,
			&e.Type, &e.Amount, &e.CurrencyID, &e.CreatedAt,
		); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}

	return entries, rows.Err()
}

// EntryRepository implements repository.EntryRepository
type EntryRepository struct {
	pool *pgxpool.Pool
}

// NewEntryRepository creates a new entry repository
func NewEntryRepository(pool *pgxpool.Pool) *EntryRepository {
	return &EntryRepository{pool: pool}
}

// ListByAccountID retrieves entries for a specific account
func (r *EntryRepository) ListByAccountID(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]domain.Entry, error) {
	query := `
		SELECT id, transaction_id, account_id, entry_type, amount, currency_id, created_at
		FROM entries
		WHERE account_id = $1
		ORDER BY created_at DESC
	`

	if limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", limit)
	}
	if offset > 0 {
		query += fmt.Sprintf(" OFFSET %d", offset)
	}

	rows, err := r.pool.Query(ctx, query, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []domain.Entry
	for rows.Next() {
		var e domain.Entry
		if err := rows.Scan(
			&e.ID, &e.TransactionID, &e.AccountID,
			&e.Type, &e.Amount, &e.CurrencyID, &e.CreatedAt,
		); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}

	return entries, rows.Err()
}

// ListByTransactionID retrieves entries for a specific transaction
func (r *EntryRepository) ListByTransactionID(ctx context.Context, transactionID uuid.UUID) ([]domain.Entry, error) {
	query := `
		SELECT id, transaction_id, account_id, entry_type, amount, currency_id, created_at
		FROM entries
		WHERE transaction_id = $1
		ORDER BY created_at
	`

	rows, err := r.pool.Query(ctx, query, transactionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []domain.Entry
	for rows.Next() {
		var e domain.Entry
		if err := rows.Scan(
			&e.ID, &e.TransactionID, &e.AccountID,
			&e.Type, &e.Amount, &e.CurrencyID, &e.CreatedAt,
		); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}

	return entries, rows.Err()
}

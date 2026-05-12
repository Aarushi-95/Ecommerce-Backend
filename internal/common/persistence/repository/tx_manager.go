package repository

import (
	"context"

	"gorm.io/gorm"
)

// contextKey is an unexported type for context keys in this package,
// preventing collisions with keys from other packages.
type contextKey string

const txKey contextKey = "ecommerce_tx"

// TxManager wraps multiple repository operations in a single ACID transaction.
// The transaction is propagated through context so any Repository.getTx() call
// automatically joins the in-flight transaction.
type TxManager interface {
	WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

// WithTx injects an existing *gorm.DB transaction into a context.
func WithTx(ctx context.Context, tx *gorm.DB) context.Context {
	return context.WithValue(ctx, txKey, tx)
}

// txManager is the production implementation of TxManager.
type txManager struct {
	db *gorm.DB
}

// NewTxManager creates a TxManager backed by the given *gorm.DB.
func NewTxManager(db *gorm.DB) TxManager {
	return &txManager{db: db}
}

// WithTransaction starts (or reuses) a GORM transaction.
// If the context already carries a transaction, fn is called directly to
// allow nested transactional calls without creating a savepoint mess.
func (m *txManager) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	// Reuse existing transaction if present (nested call safety)
	if existing, ok := ctx.Value(txKey).(*gorm.DB); ok && existing != nil {
		return fn(ctx)
	}

	return m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txCtx := context.WithValue(ctx, txKey, tx)
		return fn(txCtx)
	})
}

package database

import (
	"context"

	"gorm.io/gorm"
)

// TransactionManager defines the interface for running database transactions
type TransactionManager interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

// GormTransactionManager implements TransactionManager for GORM
type GormTransactionManager struct {
	db *gorm.DB
}

// NewGormTransactionManager creates a new transaction manager
func NewGormTransactionManager(db *gorm.DB) *GormTransactionManager {
	return &GormTransactionManager{db: db}
}

type transactionKey struct{}

// Do executes a function within a database transaction
func (m *GormTransactionManager) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	return m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Inject transaction into context
		txCtx := context.WithValue(ctx, transactionKey{}, tx)
		return fn(txCtx)
	})
}

// GetTxFromContext retrieves the transaction from context if it exists
// Returns the transaction DB if found, otherwise returns false
func GetTxFromContext(ctx context.Context) (*gorm.DB, bool) {
	tx, ok := ctx.Value(transactionKey{}).(*gorm.DB)
	return tx, ok
}

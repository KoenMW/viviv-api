package mocks

import (
	"context"
	"database/sql"
	migration "go-api/src/adaptors/db/migrations"
	"testing"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	_ "modernc.org/sqlite"
)

type DBAdapterMock struct {
	db *bun.DB
}

func (t *DBAdapterMock) GetDB(ctx context.Context) (*bun.DB, error) {
	return t.db, nil
}

func (t *DBAdapterMock) NotifyFirstAvailable(f func(ctx context.Context) error) {}

func setupTestDB(t *testing.T) *bun.DB {
	t.Helper()

	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open sqlite db: %v", err)
	}

	db := bun.NewDB(sqlDB, sqlitedialect.New())

	return db
}

func NewDBAdapterMock(t *testing.T) *DBAdapterMock {
	t.Helper()

	adapter := &DBAdapterMock{
		db: setupTestDB(t),
	}

	migration.NewMigrations(adapter).Up(t.Context())

	return adapter
}

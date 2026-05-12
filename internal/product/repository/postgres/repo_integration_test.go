//go:build integration

package postgres_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/thekithz/golang-api-pre-test/internal/domain"
	"github.com/thekithz/golang-api-pre-test/internal/migrations"
	"github.com/thekithz/golang-api-pre-test/internal/product/repository/postgres"
	"github.com/thekithz/golang-api-pre-test/pkg/database"
)

func TestRepo_Create_And_Patch(t *testing.T) {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		t.Skip("DB_DSN is required for integration tests (run: docker compose up -d db; export DB_DSN=...)")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := database.NewPool(ctx, dsn)
	require.NoError(t, err)
	defer pool.Close()

	require.NoError(t, database.MigrateUp(ctx, pool, migrations.FS))

	repo := postgres.New(pool)

	p, err := repo.Create(ctx, domain.CreateProductInput{
		Name:  "n1",
		Price: 100,
	})
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, p.ID)

	list, err := repo.List(ctx, 10, 0)
	require.NoError(t, err)
	require.NotEmpty(t, list)

	err = repo.Patch(ctx, p.ID, domain.PatchProductInput{
		Description: domain.OptionalString{Set: true, Valid: true, Value: "desc"},
		SalePrice:   domain.OptionalFloat64{Set: true, Valid: false},
	})
	require.NoError(t, err)

	got, err := repo.GetByID(ctx, p.ID)
	require.NoError(t, err)
	require.NotNil(t, got.Description)
	require.Equal(t, "desc", *got.Description)
	require.Nil(t, got.SalePrice)
}


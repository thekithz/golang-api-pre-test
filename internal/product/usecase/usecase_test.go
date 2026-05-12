package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/thekithz/golang-api-pre-test/internal/domain"
	"github.com/thekithz/golang-api-pre-test/internal/product/usecase"
)

type fakeRepo struct {
	createFn func(ctx context.Context, in domain.CreateProductInput) (domain.Product, error)
	patchFn  func(ctx context.Context, id uuid.UUID, in domain.PatchProductInput) error
	listFn   func(ctx context.Context, limit, offset int) ([]domain.Product, error)
}

func (f *fakeRepo) Create(ctx context.Context, in domain.CreateProductInput) (domain.Product, error) {
	return f.createFn(ctx, in)
}
func (f *fakeRepo) Patch(ctx context.Context, id uuid.UUID, in domain.PatchProductInput) error {
	return f.patchFn(ctx, id, in)
}
func (f *fakeRepo) GetByID(ctx context.Context, id uuid.UUID) (domain.Product, error) {
	return domain.Product{}, errors.New("not used")
}
func (f *fakeRepo) List(ctx context.Context, limit, offset int) ([]domain.Product, error) {
	return f.listFn(ctx, limit, offset)
}

func TestCreate_Validation(t *testing.T) {
	uc := usecase.New(&fakeRepo{
		createFn: func(ctx context.Context, in domain.CreateProductInput) (domain.Product, error) {
			t.Fatal("repo should not be called")
			return domain.Product{}, nil
		},
		patchFn: func(ctx context.Context, id uuid.UUID, in domain.PatchProductInput) error {
			t.Fatal("repo should not be called")
			return nil
		},
		listFn: func(ctx context.Context, limit, offset int) ([]domain.Product, error) {
			t.Fatal("repo should not be called")
			return nil, nil
		},
	})

	_, err := uc.Create(context.Background(), domain.CreateProductInput{Name: "", Price: 10})
	require.Error(t, err)
	require.ErrorIs(t, err, domain.ErrValidation)
}

func TestPatch_Validation_NoFields(t *testing.T) {
	uc := usecase.New(&fakeRepo{
		createFn: func(ctx context.Context, in domain.CreateProductInput) (domain.Product, error) { return domain.Product{}, nil },
		patchFn:  func(ctx context.Context, id uuid.UUID, in domain.PatchProductInput) error { return nil },
		listFn:   func(ctx context.Context, limit, offset int) ([]domain.Product, error) { return nil, nil },
	})

	err := uc.Patch(context.Background(), uuid.New(), domain.PatchProductInput{})
	require.Error(t, err)
	require.ErrorIs(t, err, domain.ErrValidation)
}


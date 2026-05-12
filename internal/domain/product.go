package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrValidation = errors.New("validation_error")
	ErrNotFound   = errors.New("not_found")
	ErrConflict   = errors.New("conflict")
	ErrInternal   = errors.New("internal_error")
)

type Product struct {
	ID          uuid.UUID
	Name        string
	Description *string
	Price       float64
	SalePrice   *float64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type CreateProductInput struct {
	Name        string
	Description *string
	Price       float64
	SalePrice   *float64
}

type OptionalString struct {
	Set   bool
	Valid bool
	Value string
}

func (o *OptionalString) IsZero() bool { return !o.Set }

type OptionalFloat64 struct {
	Set   bool
	Valid bool
	Value float64
}

func (o *OptionalFloat64) IsZero() bool { return !o.Set }

type PatchProductInput struct {
	Name        OptionalString
	Description OptionalString
	Price       OptionalFloat64
	SalePrice   OptionalFloat64
}

type ProductRepository interface {
	Create(ctx context.Context, in CreateProductInput) (Product, error)
	Patch(ctx context.Context, id uuid.UUID, in PatchProductInput) error
	GetByID(ctx context.Context, id uuid.UUID) (Product, error)
	List(ctx context.Context, limit, offset int) ([]Product, error)
}

type ProductUseCase interface {
	Create(ctx context.Context, in CreateProductInput) (CreateProductResult, error)
	Patch(ctx context.Context, id uuid.UUID, in PatchProductInput) error
	List(ctx context.Context, limit, offset int) ([]Product, error)
}

type CreateProductResult struct {
	Data1 string `json:"data1"`
	Data2 string `json:"data2"`
}


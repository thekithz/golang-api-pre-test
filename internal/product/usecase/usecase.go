package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/thekithz/golang-api-pre-test/internal/domain"
)

type UseCase struct {
	repo domain.ProductRepository
}

func New(repo domain.ProductRepository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) Create(ctx context.Context, in domain.CreateProductInput) (domain.CreateProductResult, error) {
	if err := validateCreate(in); err != nil {
		return domain.CreateProductResult{}, err
	}
	p, err := u.repo.Create(ctx, in)
	if err != nil {
		return domain.CreateProductResult{}, err
	}
	return domain.CreateProductResult{
		Data1: p.ID.String(),
		Data2: p.Name,
	}, nil
}

func (u *UseCase) Patch(ctx context.Context, id uuid.UUID, in domain.PatchProductInput) error {
	if err := validatePatch(in); err != nil {
		return err
	}
	if err := u.repo.Patch(ctx, id, in); err != nil {
		return err
	}
	return nil
}

func (u *UseCase) List(ctx context.Context, limit, offset int) ([]domain.Product, error) {
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return u.repo.List(ctx, limit, offset)
}

func validateCreate(in domain.CreateProductInput) error {
	if in.Name == "" {
		return fmt.Errorf("%w: name_required", domain.ErrValidation)
	}
	if in.Price <= 0 {
		return fmt.Errorf("%w: price_must_be_positive", domain.ErrValidation)
	}
	if in.SalePrice != nil && *in.SalePrice < 0 {
		return fmt.Errorf("%w: sale_price_must_be_non_negative", domain.ErrValidation)
	}
	return nil
}

func validatePatch(in domain.PatchProductInput) error {
	if in.Name.Set {
		if !in.Name.Valid {
			return fmt.Errorf("%w: name_cannot_be_null", domain.ErrValidation)
		}
		if in.Name.Value == "" {
			return fmt.Errorf("%w: name_required", domain.ErrValidation)
		}
	}
	if in.Price.Set {
		if !in.Price.Valid {
			return fmt.Errorf("%w: price_cannot_be_null", domain.ErrValidation)
		}
		if in.Price.Value <= 0 {
			return fmt.Errorf("%w: price_must_be_positive", domain.ErrValidation)
		}
	}
	if in.SalePrice.Set && in.SalePrice.Valid && in.SalePrice.Value < 0 {
		return fmt.Errorf("%w: sale_price_must_be_non_negative", domain.ErrValidation)
	}
	if !in.Name.Set && !in.Description.Set && !in.Price.Set && !in.SalePrice.Set {
		return fmt.Errorf("%w: no_fields_to_patch", domain.ErrValidation)
	}
	return nil
}

func IsDomainError(err error, target error) bool {
	return errors.Is(err, target)
}


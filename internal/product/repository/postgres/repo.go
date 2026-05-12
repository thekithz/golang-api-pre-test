package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/thekithz/golang-api-pre-test/internal/domain"
)

type Repo struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) Create(ctx context.Context, in domain.CreateProductInput) (domain.Product, error) {
	var (
		id        uuid.UUID
		name      string
		desc      *string
		price     float64
		salePrice *float64
		createdAt time.Time
		updatedAt time.Time
	)

	err := r.pool.QueryRow(ctx, `
		INSERT INTO products (name, description, price, sale_price)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, description, price, sale_price, created_at, updated_at
	`, in.Name, in.Description, in.Price, in.SalePrice).Scan(
		&id, &name, &desc, &price, &salePrice, &createdAt, &updatedAt,
	)
	if err != nil {
		return domain.Product{}, fmt.Errorf("%w: %v", domain.ErrInternal, err)
	}

	return domain.Product{
		ID:          id,
		Name:        name,
		Description: desc,
		Price:       price,
		SalePrice:   salePrice,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}, nil
}

func (r *Repo) GetByID(ctx context.Context, id uuid.UUID) (domain.Product, error) {
	var (
		name      string
		desc      *string
		price     float64
		salePrice *float64
		createdAt time.Time
		updatedAt time.Time
	)

	err := r.pool.QueryRow(ctx, `
		SELECT name, description, price, sale_price, created_at, updated_at
		FROM products
		WHERE id = $1
	`, id).Scan(&name, &desc, &price, &salePrice, &createdAt, &updatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Product{}, domain.ErrNotFound
		}
		return domain.Product{}, fmt.Errorf("%w: %v", domain.ErrInternal, err)
	}

	return domain.Product{
		ID:          id,
		Name:        name,
		Description: desc,
		Price:       price,
		SalePrice:   salePrice,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}, nil
}

func (r *Repo) Patch(ctx context.Context, id uuid.UUID, in domain.PatchProductInput) error {
	sets := make([]string, 0, 4)
	args := make([]any, 0, 6)
	arg := 1

	if in.Name.Set {
		if !in.Name.Valid {
			return domain.ErrValidation
		}
		sets = append(sets, fmt.Sprintf("name = $%d", arg))
		args = append(args, in.Name.Value)
		arg++
	}

	if in.Description.Set {
		sets = append(sets, fmt.Sprintf("description = $%d", arg))
		if in.Description.Valid {
			args = append(args, in.Description.Value)
		} else {
			args = append(args, nil)
		}
		arg++
	}

	if in.Price.Set {
		if !in.Price.Valid {
			return domain.ErrValidation
		}
		sets = append(sets, fmt.Sprintf("price = $%d", arg))
		args = append(args, in.Price.Value)
		arg++
	}

	if in.SalePrice.Set {
		sets = append(sets, fmt.Sprintf("sale_price = $%d", arg))
		if in.SalePrice.Valid {
			args = append(args, in.SalePrice.Value)
		} else {
			args = append(args, nil)
		}
		arg++
	}

	if len(sets) == 0 {
		return domain.ErrValidation
	}

	args = append(args, id)
	res, err := r.pool.Exec(ctx, `
		UPDATE products
		SET `+strings.Join(sets, ", ")+`
		WHERE id = $`+fmt.Sprintf("%d", arg)+`
	`, args...)
	if err != nil {
		return fmt.Errorf("%w: %v", domain.ErrInternal, err)
	}
	if res.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *Repo) List(ctx context.Context, limit, offset int) ([]domain.Product, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, description, price, sale_price, created_at, updated_at
		FROM products
		ORDER BY created_at DESC, id DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrInternal, err)
	}
	defer rows.Close()

	out := make([]domain.Product, 0, limit)
	for rows.Next() {
		var (
			p         domain.Product
			desc      *string
			salePrice *float64
		)
		if err := rows.Scan(&p.ID, &p.Name, &desc, &p.Price, &salePrice, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("%w: %v", domain.ErrInternal, err)
		}
		p.Description = desc
		p.SalePrice = salePrice
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrInternal, err)
	}
	return out, nil
}


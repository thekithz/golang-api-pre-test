package database

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Migration struct {
	Version  string
	Name     string
	UpPath   string
	DownPath string
}

func MigrateUp(ctx context.Context, pool *pgxpool.Pool, migrationsFS fs.FS) error {
	migs, err := listMigrations(migrationsFS)
	if err != nil {
		return err
	}
	if err := ensureMigrationsTable(ctx, pool); err != nil {
		return err
	}
	for _, m := range migs {
		applied, err := isApplied(ctx, pool, m.Version)
		if err != nil {
			return err
		}
		if applied {
			continue
		}
		if err := applyOne(ctx, pool, migrationsFS, m.Version, m.UpPath, "up"); err != nil {
			return err
		}
	}
	return nil
}

func MigrateDown(ctx context.Context, pool *pgxpool.Pool, migrationsFS fs.FS) error {
	migs, err := listMigrations(migrationsFS)
	if err != nil {
		return err
	}
	if err := ensureMigrationsTable(ctx, pool); err != nil {
		return err
	}

	// down in reverse order, but only those applied
	for i := len(migs) - 1; i >= 0; i-- {
		m := migs[i]
		applied, err := isApplied(ctx, pool, m.Version)
		if err != nil {
			return err
		}
		if !applied {
			continue
		}
		if err := applyOne(ctx, pool, migrationsFS, m.Version, m.DownPath, "down"); err != nil {
			return err
		}
	}
	return nil
}

func ensureMigrationsTable(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			direction TEXT NOT NULL,
			checksum TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
	`)
	return err
}

func isApplied(ctx context.Context, pool *pgxpool.Pool, version string) (bool, error) {
	var v string
	err := pool.QueryRow(ctx, `SELECT version FROM schema_migrations WHERE version=$1`, version).Scan(&v)
	if err == nil {
		return true, nil
	}
	if err == pgx.ErrNoRows {
		return false, nil
	}
	return false, err
}

func applyOne(ctx context.Context, pool *pgxpool.Pool, migrationsFS fs.FS, version, path, direction string) error {
	b, err := fs.ReadFile(migrationsFS, path)
	if err != nil {
		return fmt.Errorf("read migration %s: %w", path, err)
	}
	sum := sha256.Sum256(b)
	checksum := hex.EncodeToString(sum[:])

	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, string(b)); err != nil {
		return fmt.Errorf("exec migration %s: %w", path, err)
	}

	if direction == "up" {
		if _, err := tx.Exec(ctx, `
			INSERT INTO schema_migrations(version, direction, checksum)
			VALUES ($1,$2,$3)
		`, version, direction, checksum); err != nil {
			return err
		}
	} else {
		if _, err := tx.Exec(ctx, `DELETE FROM schema_migrations WHERE version=$1`, version); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func listMigrations(migrationsFS fs.FS) ([]Migration, error) {
	entries, err := fs.Glob(migrationsFS, "*.sql")
	if err != nil {
		return nil, err
	}

	type partial struct {
		version string
		name    string
		up      string
		down    string
	}
	m := map[string]*partial{}

	for _, p := range entries {
		base := p
		parts := strings.Split(base, "_")
		if len(parts) < 2 {
			continue
		}
		version := parts[0]

		var dir string
		if strings.HasSuffix(base, ".up.sql") {
			dir = "up"
		} else if strings.HasSuffix(base, ".down.sql") {
			dir = "down"
		} else {
			continue
		}

	name := strings.TrimSuffix(strings.TrimPrefix(base, version+"_"), "."+dir+".sql")
	key := version + "_" + name

	if m[key] == nil {
		m[key] = &partial{version: version, name: name}
	}
	if dir == "up" {
		m[key].up = base
	} else {
		m[key].down = base
	}
}

	out := make([]Migration, 0, len(m))
	for _, v := range m {
		if v.up == "" || v.down == "" {
			return nil, fmt.Errorf("migration pair missing for version=%s name=%s", v.version, v.name)
		}
		out = append(out, Migration{
			Version:  v.version,
			Name:     v.name,
			UpPath:   v.up,
			DownPath: v.down,
		})
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Version == out[j].Version {
			return out[i].Name < out[j].Name
		}
		return out[i].Version < out[j].Version
	})
	return out, nil
}


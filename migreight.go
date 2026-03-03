package migreight

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/1stfloor/migreight/internal/meta"
	"github.com/1stfloor/migreight/registry"
)

// schema for the migrations table
const schema = `
	CREATE TABLE IF NOT EXISTS migreight (
		version int PRIMARY KEY,
		description TEXT
	)
`

type Migration = registry.Migration

type Client struct {
	pool    *pgxpool.Pool
	path    string
	version int
}

// New creates a migreight Client
func New(ctx context.Context, pool *pgxpool.Pool, path string) (*Client, error) {
	_, err := pool.Exec(ctx, schema)
	if err != nil {
		return nil, fmt.Errorf("unable to apply schema: %w", err)
	}

	if err = resolveSQLMigrations(path); err != nil {
		return nil, fmt.Errorf("unable to resolve migrations: %w", err)
	}

	return &Client{pool: pool, path: path}, nil
}

type Result struct {
	Summary string
	Version int
}

// Apply all the migrations. It will collect all migrations (sql and go) sort them and apply each.
func (c *Client) Apply(ctx context.Context) (*Result, error) {
	tx, err := c.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("unable to start transaction: %w", err)
	}

	migrations := registry.All()
	slices.SortFunc(migrations, func(a, b *Migration) int {
		return a.Version - b.Version
	})

	summary := `Migration Summary:
==================
	`
	for _, m := range migrations {
		var s string
		s, err = c.apply(ctx, m)
		if err != nil {
			return nil, err
		}
		summary += "\n"
		summary += s
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("unable to commit transaction: %w", err)
	}

	return &Result{Summary: summary, Version: c.version}, nil
}

// apply applies a Migration
func (c *Client) apply(ctx context.Context, migration *Migration) (string, error) {
	row := c.pool.QueryRow(ctx, `
		SELECT EXISTS (
		    SELECT 1
		    FROM
				migreight
		    WHERE
		        version = $1
		)`,
		migration.Version)
	var exists bool
	if err := row.Scan(&exists); err != nil {
		return "", fmt.Errorf("unable to check if migration exists: %w", err)
	}
	if exists {
		return fmt.Sprintf("Skipped migration %d. Already applied", migration.Version), nil
	}
	if err := migration.MigrateFn(ctx, c.pool); err != nil {
		return "", fmt.Errorf("unable to apply migration: %w", err)
	}

	_, err := c.pool.Exec(ctx, `
		INSERT INTO migreight
			(version, description)
		VALUES ($1, $2)`,
		migration.Version, migration.Description)
	if err != nil {
		return "", fmt.Errorf("unable to apply migration: %w", err)
	}

	c.version = migration.Version

	return fmt.Sprintf("Migration %d applied", migration.Version), nil
}

// resolveSQLMigrations collects all the `sql` migrations from path and registers them
func resolveSQLMigrations(path string) error {
	walkFn := func(path string, d fs.DirEntry, err error) error {
		if d.IsDir() {
			return nil
		}
		if filepath.Ext(d.Name()) != ".sql" {
			return nil
		}

		migration, err := newSQLMigration(path)
		if err != nil {
			return err
		}

		registry.Add(migration)

		return nil
	}

	return filepath.WalkDir(path, walkFn)
}

// newSQLMigration creates an instance of Migration from a sql file
func newSQLMigration(filePath string) (*Migration, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("unable to open file %s: %w", filePath, err)
	}
	defer file.Close()

	buf := new(bytes.Buffer)
	_, err = buf.ReadFrom(file)
	if err != nil {
		return nil, fmt.Errorf("unable to read file %s: %w", filePath, err)
	}

	version, description, err := meta.FromFile(filePath, "sql")
	if err != nil {
		return nil, err
	}

	return &Migration{
		Version:     version,
		Description: description,
		MigrateFn: func(ctx context.Context, pool *pgxpool.Pool) error {
			_, err = pool.Exec(ctx, buf.String())
			return err
		},
	}, nil
}

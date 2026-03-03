package testdata

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/1stfloor/migreight/registry"
)

func init() {
	registry.Register(MigrateData)
}

func MigrateData(ctx context.Context, pool *pgxpool.Pool) error {
	for i := range 20 {
		_, err := pool.Exec(ctx, `
			INSERT INTO test
			    (name, age)
			VALUES ($1, $2)
		`, fmt.Sprintf("migreight_test_%d", i), i)
		if err != nil {
			return err
		}
	}
	return nil
}

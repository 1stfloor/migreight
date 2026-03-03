package registry

import (
	"context"
	"log"
	"reflect"
	"runtime"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/1stfloor/migreight/internal/meta"
)

type Migration struct {
	Version     int
	Description string
	MigrateFn   func(ctx context.Context, pool *pgxpool.Pool) error
}

var migrations []*Migration

func Register(fn func(ctx context.Context, pool *pgxpool.Pool) error) {
	pc := reflect.ValueOf(fn).Pointer()

	fnInfo := runtime.FuncForPC(pc)
	if fnInfo == nil {
		log.Fatal("could not determine function")
	}

	filePath, _ := fnInfo.FileLine(pc)
	version, description, err := meta.FromFile(filePath, "go")
	if err != nil {
		log.Fatalf("could not determine migration version: %v", err)
	}

	migrations = append(migrations, &Migration{
		Version:     version,
		Description: description,
		MigrateFn:   fn,
	})
}

// Add registers a Migration directly (used for SQL migrations).
func Add(m *Migration) {
	migrations = append(migrations, m)
}

func All() []*Migration {
	return migrations
}

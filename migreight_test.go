package migreight

import (
	"context"
	"log"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	_ "github.com/1stfloor/migreight/testdata"
)

var pool *pgxpool.Pool

func init() {
	var err error
	setupCtx := context.Background()

	postgresContainer, err := postgres.Run(setupCtx, "postgres:18-alpine", postgres.BasicWaitStrategies())
	if err != nil {
		log.Fatalf("Unable to start test container: %s", err)
	}

	connectionString, err := postgresContainer.ConnectionString(setupCtx, "sslmode=disable")
	if err != nil {
		log.Fatalf("unable to get connection string: %s", err)
	}

	pool, err = pgxpool.New(setupCtx, connectionString)
	if err != nil {
		log.Fatalf("unable to instantiate pool: %s", err)
	}
}

func Test_Apply(t *testing.T) {
	ctx := context.Background()
	c, err := New(ctx, pool, "testdata")
	assert.NoError(t, err)

	r, err := c.Apply(ctx)
	assert.NoError(t, err)
	assert.NotNil(t, r)
}

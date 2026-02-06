package research

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
)

func CreateMocker(t *testing.T) (context.Context, *pgxpool.Pool, func()) {
	t.Helper()

	db_url := "postgres://postgres:postgres@localhost:5432/meapi_test?sslmode=disable"
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, db_url)
	if err != nil {
		t.Fatal(err)
	}

	cleanup := func() {
		pool.Exec(ctx, "TRUNCATE TABLE research")
		pool.Close()
	}

	return ctx, pool, cleanup
}

func TestRepository(t *testing.T) {
	ctx, pool, cleanup := CreateMocker(t)
	defer cleanup()

	repo := newRepository(pool)
	t.Run("Successfully inserted research", func(t *testing.T) {
		research := Research{
			Name:        "Test Research",
			Publication: "Test Publication",
			Abstract:    "Test Abstract",
			Short:       "Test Short",
			URL:         "Test URL",
			DOI:         "Test DOI",
			Keywords:    []string{"keyword1", "keyword2"},
			Authors:     []string{"author1", "author2"},
		}

		err := repo.insert(ctx, research)
		assert.NoError(t, err)
	})

	t.Run("Successfully retrieved research", func(t *testing.T) {
		research, err := repo.retrive(ctx)
		assert.NoError(t, err)
		assert.Equal(t, 1, len(research))
		assert.Equal(t, "Test Research", research[0].Name)
	})
}

func TestService(t *testing.T) {}

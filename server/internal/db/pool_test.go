package db_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"preflight-check/server/internal/db"
)

func TestNewPoolRejectsInvalidURL(t *testing.T) {
	t.Parallel()

	pool, err := db.NewPool(t.Context(), "postgres://[bad")

	require.ErrorContains(t, err, "parse database pool configuration", "reject an invalid database URL at startup")
	require.Nil(t, pool, "do not return a pool for an invalid database URL")
}

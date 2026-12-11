package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadConfigRequiresAPIToken(t *testing.T) {
	t.Setenv("PORT", "3997")
	t.Setenv("PREFLIGHT_API_TOKEN", "")
	require.NoError(t, os.Unsetenv("PREFLIGHT_API_TOKEN"), "unset the token for this test")

	_, err := loadConfig()

	require.ErrorContains(t, err, "PREFLIGHT_API_TOKEN", "reject startup without a token")
}

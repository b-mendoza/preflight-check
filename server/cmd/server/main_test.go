package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadConfigWithoutAPIToken(t *testing.T) {
	t.Setenv("PORT", "3997")
	t.Setenv("PREFLIGHT_API_TOKEN", "")
	require.NoError(t, os.Unsetenv("PREFLIGHT_API_TOKEN"), "unset the token for this test")

	cfg, err := loadConfig()

	require.NoError(t, err, "allow startup without a token")
	require.Empty(t, cfg.apiToken, "leave the token empty")
}

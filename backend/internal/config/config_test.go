package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestLoadWithDefaults tests loading configuration with default values
func TestLoadWithDefaults(t *testing.T) {
	// Clear any existing environment variables
	os.Unsetenv("SERVER_PORT")
	os.Unsetenv("DATABASE_URL")
	os.Unsetenv("ENVIRONMENT")
	
	cfg, err := Load()
	require.NoError(t, err)
	require.NotNil(t, cfg)
	
	// Check default values
	assert.Equal(t, "8080", cfg.ServerPort)
	assert.Equal(t, "postgres://postgres:postgres@localhost:5432/sicbo?sslmode=disable", cfg.DatabaseURL)
	assert.Equal(t, "development", cfg.Environment)
}

// TestLoadWithEnvironmentVariables tests loading configuration from env vars
func TestLoadWithEnvironmentVariables(t *testing.T) {
	// Set test environment variables
	os.Setenv("SERVER_PORT", "3000")
	os.Setenv("DATABASE_URL", "postgres://test:test@testhost:5432/testdb")
	os.Setenv("ENVIRONMENT", "production")
	
	defer func() {
		// Clean up
		os.Unsetenv("SERVER_PORT")
		os.Unsetenv("DATABASE_URL")
		os.Unsetenv("ENVIRONMENT")
	}()
	
	cfg, err := Load()
	require.NoError(t, err)
	require.NotNil(t, cfg)
	
	// Check that environment variables override defaults
	assert.Equal(t, "3000", cfg.ServerPort)
	assert.Equal(t, "postgres://test:test@testhost:5432/testdb", cfg.DatabaseURL)
	assert.Equal(t, "production", cfg.Environment)
}

// TestGetEnv tests the getEnv helper function
func TestGetEnv(t *testing.T) {
	testCases := []struct {
		name         string
		envKey       string
		envValue     string
		defaultValue string
		expected     string
	}{
		{
			name:         "Returns environment variable when set",
			envKey:       "TEST_ENV_VAR",
			envValue:     "test_value",
			defaultValue: "default",
			expected:     "test_value",
		},
		{
			name:         "Returns default when environment variable not set",
			envKey:       "UNSET_ENV_VAR",
			envValue:     "",
			defaultValue: "default_value",
			expected:     "default_value",
		},
		{
			name:         "Returns empty string when env var is empty and default is empty",
			envKey:       "EMPTY_ENV_VAR",
			envValue:     "",
			defaultValue: "",
			expected:     "",
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.envValue != "" {
				os.Setenv(tc.envKey, tc.envValue)
				defer os.Unsetenv(tc.envKey)
			}
			
			result := getEnv(tc.envKey, tc.defaultValue)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestLoadWithPartialEnvironmentVariables tests loading with some env vars set
func TestLoadWithPartialEnvironmentVariables(t *testing.T) {
	// Set only some environment variables
	os.Setenv("SERVER_PORT", "9090")
	// DATABASE_URL and ENVIRONMENT not set, should use defaults
	
	defer os.Unsetenv("SERVER_PORT")
	
	cfg, err := Load()
	require.NoError(t, err)
	require.NotNil(t, cfg)
	
	// Check mixed configuration
	assert.Equal(t, "9090", cfg.ServerPort) // From env var
	assert.Equal(t, "postgres://postgres:postgres@localhost:5432/sicbo?sslmode=disable", cfg.DatabaseURL) // Default
	assert.Equal(t, "development", cfg.Environment) // Default
}
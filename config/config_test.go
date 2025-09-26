package config

import (
	"os"
	"testing"
)

func TestGetEnvOrFail_Success(t *testing.T) {
	key := "TEST_ENV_VAR"
	expectedValue := "test_value"

	// Set up test environment
	os.Setenv(key, expectedValue)
	defer os.Unsetenv(key)

	result := GetEnvOrFail(key)

	if result != expectedValue {
		t.Errorf("GetEnvOrFail(%s) = %s; want %s", key, result, expectedValue)
	}
}

func TestConfig_Structure(t *testing.T) {
	// Set up test environment to prevent init() from failing
	os.Setenv("NOTION_INTEGRATION_KEY", "test_key_for_testing")
	defer os.Unsetenv("NOTION_INTEGRATION_KEY")

	config := &Config{
		NotionAPIKey: "test_key",
	}

	if config.NotionAPIKey != "test_key" {
		t.Errorf("Config.NotionAPIKey = %s; want test_key", config.NotionAPIKey)
	}
}
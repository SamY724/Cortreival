package notionv1

import (
	"os"
	"testing"
)

func TestGetNotionClient_Singleton(t *testing.T) {
	// Set up test environment
	os.Setenv("NOTION_INTEGRATION_KEY", "test_key")
	defer os.Unsetenv("NOTION_INTEGRATION_KEY")

	// Reset singleton for test
	lock.Lock()
	notionSingleton = nil
	lock.Unlock()

	// Test that we get the same instance
	client1 := GetNotionClient()
	client2 := GetNotionClient()

	if client1 != client2 {
		t.Error("GetNotionClient() should return the same instance (singleton pattern)")
	}

	if client1 == nil {
		t.Error("GetNotionClient() should not return nil")
	}
}
package mail

import (
	"os"
	"testing"

	"github.com/SamY724/Cortreival/pkg/hn"
)

func TestMConfig_Structure(t *testing.T) {
	config := MConfig{
		Recipients: []string{"test@example.com"},
		Sender:     "sender@example.com",
	}

	if len(config.Recipients) != 1 {
		t.Errorf("MConfig.Recipients length = %d; want 1", len(config.Recipients))
	}

	if config.Recipients[0] != "test@example.com" {
		t.Errorf("MConfig.Recipients[0] = %s; want test@example.com", config.Recipients[0])
	}

	if config.Sender != "sender@example.com" {
		t.Errorf("MConfig.Sender = %s; want sender@example.com", config.Sender)
	}
}

func TestFormatArticlesCompact_EmptySlice(t *testing.T) {
	articles := []hn.Article{}
	result := FormatArticlesCompact(articles)

	expected := "No articles available."
	if result != expected {
		t.Errorf("FormatArticlesCompact([]) = %s; want %s", result, expected)
	}
}

func TestFormatArticlesCompact_SingleArticle(t *testing.T) {
	articles := []hn.Article{
		{
			Title: "Test Article",
			URL:   "https://example.com",
			Score: 100,
		},
	}
	result := FormatArticlesCompact(articles)

	expected := "1. [100] Test Article - https://example.com"
	if result != expected {
		t.Errorf("FormatArticlesCompact(single article) = %s; want %s", result, expected)
	}
}

func TestFormatArticlesCompact_MultipleArticles(t *testing.T) {
	articles := []hn.Article{
		{Title: "Article 1", URL: "https://example1.com", Score: 100},
		{Title: "Article 2", URL: "https://example2.com", Score: 200},
	}
	result := FormatArticlesCompact(articles)

	expected := "1. [100] Article 1 - https://example1.com\n2. [200] Article 2 - https://example2.com"
	if result != expected {
		t.Errorf("FormatArticlesCompact(multiple articles) = %s; want %s", result, expected)
	}
}

func TestFormatArticlesJSON_EmptySlice(t *testing.T) {
	articles := []hn.Article{}
	result := FormatArticlesJSON(articles)

	expected := "[]"
	if result != expected {
		t.Errorf("FormatArticlesJSON([]) = %s; want %s", result, expected)
	}
}

func TestFormatArticlesJSON_SingleArticle(t *testing.T) {
	articles := []hn.Article{
		{
			Title: "Test Article",
			URL:   "https://example.com",
			Score: 100,
		},
	}
	result := FormatArticlesJSON(articles)

	if !contains(result, "\"title\": \"Test Article\"") {
		t.Error("FormatArticlesJSON should contain formatted title")
	}
	if !contains(result, "\"url\": \"https://example.com\"") {
		t.Error("FormatArticlesJSON should contain formatted URL")
	}
	if !contains(result, "\"score\": 100") {
		t.Error("FormatArticlesJSON should contain formatted score")
	}
}

func TestGetResendClient_WithAPIKey(t *testing.T) {
	// Set up test environment
	os.Setenv("RESEND_API_KEY", "test_resend_key")
	defer os.Unsetenv("RESEND_API_KEY")

	client := GetResendClient()
	if client == nil {
		t.Error("GetResendClient() should return non-nil client when API key is set")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && s[len(s)-len(substr):] == substr ||
		   len(s) > len(substr) && s[:len(substr)] == substr ||
		   findSubstring(s, substr)
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
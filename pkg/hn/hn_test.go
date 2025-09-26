package hn

import (
	"testing"
)

func TestCriteria_Structure(t *testing.T) {
	criteria := Criteria{
		Keyword: "golang",
	}

	if criteria.Keyword != "golang" {
		t.Errorf("Criteria.Keyword = %s; want golang", criteria.Keyword)
	}
}

func TestArticle_Structure(t *testing.T) {
	article := Article{
		Title: "Test Article",
		URL:   "https://example.com",
		Score: 100,
	}

	if article.Title != "Test Article" {
		t.Errorf("Article.Title = %s; want Test Article", article.Title)
	}
	if article.URL != "https://example.com" {
		t.Errorf("Article.URL = %s; want https://example.com", article.URL)
	}
	if article.Score != 100 {
		t.Errorf("Article.Score = %d; want 100", article.Score)
	}
}

func TestScrapeHN_EmptyKeyword(t *testing.T) {
	criteria := Criteria{Keyword: ""}
	articles, err := ScrapeHN(criteria)

	if err != nil {
		t.Errorf("ScrapeHN() with empty keyword should not error, got: %v", err)
	}

	// Empty keyword should match nothing or everything depending on implementation
	// Since the current implementation checks strings.Contains with empty string,
	// it would match everything. This is a structural test.
	if articles == nil {
		t.Error("ScrapeHN() should return non-nil slice even with empty keyword")
	}
}
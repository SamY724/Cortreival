/*
	Module containing adaptable scraper logic for
	hackernews articles.
*/

package hn

import (
	"fmt"
	"github.com/SamY724/Cortreival/internal/logging"
	"github.com/gocolly/colly"
	"strconv"
	"strings"
)

type Criteria struct {
	Keyword string
}

type Article struct {
	Title string
	URL   string
	Score int
}

func ScrapeHN(criteria Criteria) ([]Article, error) {
	var articleCollector = colly.NewCollector(
		colly.AllowedDomains("news.ycombinator.com"),
	)

	var logger = logging.GetLogger()
	var matchedArticles []Article

	articleCollector.OnRequest(func(r *colly.Request) {
		logger.Info("Visiting URL", "URL", r.URL.String())
	})

	// Scrape article rows
	articleCollector.OnHTML("tr.athing", func(e *colly.HTMLElement) {
		titleElement := e.DOM.Find(".titleline > a").First()
		title := titleElement.Text()
		url := titleElement.AttrOr("href", "")

		// Make relative URLs absolute
		if strings.HasPrefix(url, "item?id=") {
			url = "https://news.ycombinator.com/" + url
		}

		// Check if title contains the keyword (case-insensitive)
		if strings.Contains(strings.ToLower(title), strings.ToLower(criteria.Keyword)) {
			// Get score from the next sibling row
			scoreText := ""
			nextRow := e.DOM.Next()
			if nextRow.Length() > 0 {
				scoreElement := nextRow.Find(".score")
				if scoreElement.Length() > 0 {
					scoreText = scoreElement.Text()
				}
			}

			score := 0
			if scoreText != "" {
				// Parse score (format is usually "123 points")
				parts := strings.Fields(scoreText)
				if len(parts) > 0 {
					if s, err := strconv.Atoi(parts[0]); err == nil {
						score = s
					}
				}
			}

			logger.Info("Matched article", "title", title, "keyword", criteria.Keyword)
			matchedArticle := Article{
				Title: title,
				URL:   url,
				Score: score,
			}
			matchedArticles = append(matchedArticles, matchedArticle)
		}
	})

	articleCollector.OnScraped(func(r *colly.Response) {
		logger.Info("Scraping complete", "keyword", criteria.Keyword, "matches", len(matchedArticles))
	})

	// Visit the newest page
	err := articleCollector.Visit("https://news.ycombinator.com/newest")
	if err != nil {
		return nil, fmt.Errorf("failed to scrape HackerNews: %v", err)
	}

	return matchedArticles, nil
}

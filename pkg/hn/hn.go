/*
	Module containing adaptable scraper logic for
	hackernews articles.
*/

package hn

import (
	"fmt"
	"github.com/SamY724/Cortreival/internal/logging"
	"github.com/gocolly/colly"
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
		colly.AllowedDomains("https://news.ycombinator.com/newest"),
	)

	var logger = logging.GetLogger()

	var matchedArticles []Article

	articleCollector.OnRequest(func(r *colly.Request) {
		logger.Info("Visiting URL", "URL", r.URL.String())
	})

	// Criteria keyword matching
	articleCollector.OnHTML(criteria.Keyword, func(e *colly.HTMLElement) {
		logger.Info("Matched %s for keyword {}", e.Text, criteria.Keyword)
		matchedArticle := Article{
			Title: e.Attr("href"),
			URL:   e.ChildAttr("a", "href"),
			Score: 0,
		}

		// add matched article to list
		matchedArticles = append(matchedArticles, matchedArticle)
	})

	articleCollector.OnScraped(func(r *colly.Response) {
		logger.Info("Scraping complete", "keyword", criteria.Keyword)
		logger.Info("Sending formatted results")
	})

	return matchedArticles, fmt.Errorf("not implemented yet - your turn to implement this")
}

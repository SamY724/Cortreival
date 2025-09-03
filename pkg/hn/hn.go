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

	var article_collector = colly.NewCollector(
		colly.AllowedDomains("https://news.ycombinator.com/newest"),
	)

	var logger = logging.GetLogger()

	article_collector.OnRequest(func(r *colly.Request) {
		logger.info("Visiting %s", r.URL.String())
	})

	return nil, fmt.Errorf("not implemented yet - your turn to implement this!")
}

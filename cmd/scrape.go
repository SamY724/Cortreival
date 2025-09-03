package cmd

import (
	"fmt"

	"github.com/SamY724/Cortreival/pkg/hn"
	"github.com/spf13/cobra"
)

var scrapeCmd = &cobra.Command{
	Use:   "scrape [keyword]",
	Short: "Scrape HackerNews for articles matching a keyword",
	Long:  "Scrape HackerNews for articles matching a specific keyword or phrase",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		keyword := args[0]
		fmt.Printf("Scraping HackerNews for articles matching: %s\n", keyword)
		
		// TODO: This is where you'll implement the scraping logic!
		// Great practice for:
		// - Working with the hn package you'll implement
		// - Error handling in Go
		// - Working with slices and structs
		
		criteria := hn.Criteria{Keyword: keyword}
		articles, err := hn.ScrapeHN(criteria)
		if err != nil {
			fmt.Printf("Error scraping HN: %v\n", err)
			return
		}
		
		fmt.Printf("Found %d articles:\n", len(articles))
		for _, article := range articles {
			fmt.Printf("- %s (Score: %d)\n  %s\n", article.Title, article.Score, article.URL)
		}
	},
}

func init() {
	rootCmd.AddCommand(scrapeCmd)
}
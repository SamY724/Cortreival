package cmd

import (
	"fmt"
	"strings"

	"github.com/SamY724/Cortreival/pkg/hn"
	"github.com/SamY724/Cortreival/pkg/mail"
	"github.com/spf13/cobra"
)

var mailCmd = &cobra.Command{
	Use:   "mail [sender] [recipients] [keyword]",
	Short: "Mail Cortrieval findings to recipients",
	Long:  "Mail Cortrieval findings to recipients, further support coming soon",
	Args:  cobra.ExactArgs(3),
	Run: func(cmd *cobra.Command, args []string) {
		keyword := args[2]
		fmt.Printf("Scraping HackerNews for articles matching: %s\n", keyword)

		criteria := hn.Criteria{Keyword: keyword}
		articles, err := hn.ScrapeHN(criteria)
		if err != nil {
			fmt.Printf("Error scraping HN: %v\n", err)
			return
		}

		fmt.Printf("Found %d articles:\n", len(articles))

		sender := args[0]
		recipients := strings.Split(args[1], ",")

		// Trim whitespace from each recipient
		for i, recipient := range recipients {
			recipients[i] = strings.TrimSpace(recipient)
		}

		// craft mail config
		mailConfig := mail.MConfig{
			Sender:     sender,
			Recipients: recipients,
		}

		// send the findings to the recipients
		mail.SendFindings(mailConfig, articles)

	},
}

func init() {
	rootCmd.AddCommand(mailCmd)
}

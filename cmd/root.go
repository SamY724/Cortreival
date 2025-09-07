package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "cortreival",
	Short: "Fast utility for syncing HackerNews articles to Notion",
	Long: `Cortreival is a CLI tool that helps you keep track of interesting 
HackerNews articles by automatically syncing them to your Notion workspace.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Welcome to Cortreival! Use --help to see available commands.")
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		_, err := fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		if err != nil {
			return
		}
	}
}

func init() {
	// Global flags can be added here
}

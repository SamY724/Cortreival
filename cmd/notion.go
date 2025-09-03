package cmd

import (
	"fmt"

	"github.com/SamY724/Cortreival/internal/apis/notionv1"
	"github.com/spf13/cobra"
)

var notionCmd = &cobra.Command{
	Use:   "notion",
	Short: "Manage Notion dropzones",
	Long:  "Commands for managing your Notion dropzones and syncing articles",
}

var listDropzonesCmd = &cobra.Command{
	Use:   "list",
	Short: "List all active dropzones",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Fetching active dropzones from Notion...")
		
		// TODO: Great practice opportunity for you!
		// Implement the dropzone listing logic:
		// - Call notionv1.GetActiveDropzones()
		// - Handle errors properly
		// - Format and display the results
		
		dropzones, err := notionv1.GetActiveDropzones()
		if err != nil {
			fmt.Printf("Error fetching dropzones: %v\n", err)
			return
		}
		
		if len(dropzones) == 0 {
			fmt.Println("No active dropzones found")
			return
		}
		
		fmt.Printf("Found %d active dropzones:\n", len(dropzones))
		for _, dz := range dropzones {
			fmt.Printf("- %s (%s) - %d active projects\n", 
				dz.Name, dz.Area, dz.ActiveProjects)
		}
	},
}

var createDropzoneCmd = &cobra.Command{
	Use:   "create [name] [area]",
	Short: "Create a new dropzone",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		name, area := args[0], args[1]
		fmt.Printf("Creating dropzone '%s' in area '%s'...\n", name, area)
		
		// TODO: Another great Go practice opportunity!
		// - Call notionv1.CreateDropzone()
		// - Handle the result and errors
		// - Provide user feedback
		
		dropzone, err := notionv1.CreateDropzone(name, area)
		if err != nil {
			fmt.Printf("Error creating dropzone: %v\n", err)
			return
		}
		
		fmt.Printf("Successfully created dropzone: %s\n", dropzone.Name)
	},
}

func init() {
	rootCmd.AddCommand(notionCmd)
	notionCmd.AddCommand(listDropzonesCmd)
	notionCmd.AddCommand(createDropzoneCmd)
}
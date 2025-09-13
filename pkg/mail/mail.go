/*
	Module containing the package implementation for sending matched findings
	to the given emails set in the .env file.
*/

package mail

import (
	"fmt"
	"log"
	"os"
	"reflect"
	"strings"

	"github.com/joho/godotenv"
	"github.com/resend/resend-go/v2"

	"github.com/SamY724/Cortreival/internal/logging"
	"github.com/SamY724/Cortreival/pkg/hn"
)

type MConfig struct {
	Recipients []string
	Sender     string
}

func SendFindings(mconfig MConfig, articles []hn.Article) {
	logger := logging.GetLogger()
	logger.Info("Starting SendFindings", "articleCount", len(articles))

	// Check if articles slice has any nil elements
	for i, article := range articles {
		if reflect.ValueOf(article).IsZero() {
			logger.Error("Found zero/nil article at index", "index", i)
		}
	}

	resendClient := GetResendClient()
	if resendClient == nil {
		logger.Error("Resend client is nil!")
		return
	}
	logger.Info("Resend client obtained successfully")

	compressedArticles := FormatArticlesCompact(articles)
	if compressedArticles == "" {
		logger.Error("FormatArticlesCompact returned empty string")
		return
	}

	mailParams := &resend.SendEmailRequest{
		From:    "onboarding@resend.dev",
		To:      mconfig.Recipients,
		Html:    compressedArticles,
		Subject: "Cortrieval Findings",
	}

	sent, err := resendClient.Emails.Send(mailParams)

	if err != nil {
		// Try to get more error details
		logger.Error("Send failed",
			"error", err,
			"errorString", err.Error(),
			"errorType", fmt.Sprintf("%T", err))

		return
	}

	logger.Info("Email sent successfully", "id", sent.Id)
}

// GetResendClient construct a Resend client for mailing
func GetResendClient() *resend.Client {
	if err := godotenv.Load(".env"); err != nil {
		// Log the error but don't return nil - try to get env var anyway
		log.Printf("Warning: Could not load .env file: %v", err)
	}

	resendKey := os.Getenv("RESEND_API_KEY")
	if resendKey == "" {
		log.Fatal("RESEND_API_KEY environment variable is not set")
	}

	resendClient := resend.NewClient(resendKey)
	return resendClient
}

// FormatArticlesCompact provides a more compact single-line per article format
func FormatArticlesCompact(articles []hn.Article) string {
	if len(articles) == 0 {
		return "No articles available."
	}

	var builder strings.Builder
	for i, article := range articles {
		builder.WriteString(fmt.Sprintf("%d. [%d] %s - %s\n",
			i+1, article.Score, article.Title, article.URL))
	}

	return strings.TrimRight(builder.String(), "\n")
}

// FormatArticlesJSON formats articles as a JSON-like string (without actual JSON marshaling)
func FormatArticlesJSON(articles []hn.Article) string {
	if len(articles) == 0 {
		return "[]"
	}

	var builder strings.Builder
	builder.WriteString("[\n")

	for i, article := range articles {
		builder.WriteString(fmt.Sprintf("  {\n"))
		builder.WriteString(fmt.Sprintf("    \"title\": \"%s\",\n", article.Title))
		builder.WriteString(fmt.Sprintf("    \"url\": \"%s\",\n", article.URL))
		builder.WriteString(fmt.Sprintf("    \"score\": %d\n", article.Score))
		builder.WriteString("  }")

		if i < len(articles)-1 {
			builder.WriteString(",")
		}
		builder.WriteString("\n")
	}

	builder.WriteString("]")
	return builder.String()
}

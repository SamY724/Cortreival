/*
	Module containing the package implementation for sending matched findings
	to the given emails set in the .env file.
*/

package mail

import (
	"os"

	"github.com/joho/godotenv"
	"github.com/resend/resend-go/v2"

	"github.com/SamY724/Cortreival/internal/logging"
)

var articles []struct {
	Title string
	URL   string
}

type MailConfig struct {
	Recipients []string
}

func MailFindings() error {

	var logger = logging.GetLogger()

	var mcfg MailConfig

	if err := godotenv.Load(".env"); err != nil {
		mcfg.Recipients = []string{
			os.Getenv("RECIPIENT_MAIL"),
		}
		logger.Info("Sending findings to recipients.", "Recipients", mcfg.Recipients)
	}

	return nil
}

func GetResendClient() *resend.Client {
	if err := godotenv.Load(".env"); err != nil {
		resendKey := os.Getenv("RESEND_API_KEY")
		resendClient := resend.NewClient(resendKey)
		return resendClient
	}

	return nil
}

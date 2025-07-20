package notionv1

import "github.com/SamY724/Cortreival/config"
import "github.com/jomei/notionapi"
import "sync"
import "log"

var lock = &sync.Mutex{}
var notionSingleton *notionapi.Client

func Getnotionclientsingleton() *notionapi.Client {

	if notionSingleton == nil {
		lock.Lock()
		defer lock.Unlock()
		if notionSingleton == nil {
			notionSecret := config.GetEnvOrFail("NOTION_INTEGRATION_SECRET")
			notionSingleton = notionapi.NewClient(notionapi.Token(notionSecret))

		} else {
			log.Print("Notion client already initialized.")
		}

	}

	return notionSingleton
}

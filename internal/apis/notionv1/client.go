package notionv1

import (
	"github.com/SamY724/Cortreival/config"
	"github.com/jomei/notionapi"
	"log"
	"sync"
)

var (
	lock            = &sync.Mutex{}
	notionSingleton *notionapi.Client
)

// GetNotionClient returns a singleton Notion API client
func GetNotionClient() *notionapi.Client {
	if notionSingleton == nil {
		lock.Lock()
		defer lock.Unlock()
		if notionSingleton == nil {
			notionSecret := config.GetEnvOrFail("NOTION_INTEGRATION_KEY")
			notionSingleton = notionapi.NewClient(notionapi.Token(notionSecret))
			log.Print("Notion client initialized successfully")
		}
	}
	return notionSingleton
}

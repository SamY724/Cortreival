package notionv1

import (
	"container/list"
	"fmt"
)

type Dropzone struct {
	Area           string
	Name           string
	Components     *list.List
	ActiveProjects int8
	Deprecated     bool
}

// TODO: Implement dropzone management logic
// Great Go practice opportunities here:
// 1. Query your Notion database for active dropzones
// 2. Parse the results into Dropzone structs
// 3. Implement filtering logic for active vs deprecated
// 4. Use proper Go error handling
func GetActiveDropzones() ([]Dropzone, error) {
	// Remove unused import once implemented:
	_ = list.New
	
	return nil, fmt.Errorf("not implemented yet - your turn to implement this!")
}

// TODO: Implement dropzone creation
// Practice working with Notion API and Go structs
func CreateDropzone(name, area string) (*Dropzone, error) {
	return nil, fmt.Errorf("not implemented yet - your turn to implement this!")
}

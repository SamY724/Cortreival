package notionv1

import "container/list"

type Dropzone struct {
	area           string
	name           string
	components     list.List
	activeProjects int8
	deprecated     bool
}

func Getactivedropzones() Dropzone {
	activeDropzones := list.New()

}

/*
	Module containing utilities for storing
	logging data
*/

package storage

import (
	"os"
	"time"
)

type LoggingData struct {
	EndTime time.Time
	Message string
	Origin  string
}

func (ld *LoggingData) StoreData() {
	
}

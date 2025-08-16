package server

import (
	"os"
)

var isDebug bool

// Main is the program entry point.
func Main() {
	// Load environment variables
	if os.Getenv("DEBUG") != "" {
		isDebug = true
	}
	serve()
}

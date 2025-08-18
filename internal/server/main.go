package server

import (
	"log"
	"os"
	"strconv"
)

// If true, the server is running in debug mode.
var isDebug bool

// envString is a convenience function over os.Getenv().
func envString(key, def string) string {
	ret := os.Getenv(key)
	if ret == "" {
		ret = def
	}
	return ret
}

// envBool is a convenience function over os.Getenv().
func envBool(key string, def bool) bool {
	s := envString(key, "")
	if s == "" {
		return def
	}
	ret, err := strconv.ParseBool(s)
	if err != nil {
		log.Fatal(err)
	}
	return ret
}

// Main is the program entry point.
func Main() {
	// Load environment variables
	isDebug = envBool("DEBUG", false)
	// Systems init
	if err := storageInit(); err != nil {
		panic(err)
	}
	defer storageKill()
	// Server process
	serve()
}

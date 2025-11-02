package config

import (
	"log"

	"github.com/joho/godotenv"
)

func init() {
	// Load .env from multiple possible locations
	envFiles := []string{
		".env",
		"../.env",
		"../../.env",
		"../../../.env",
	}

	loaded := false
	for _, file := range envFiles {
		if err := godotenv.Load(file); err == nil {
			loaded = true
			break
		}
	}

	if !loaded {
		log.Printf("Warning: .env file not found in any of the search paths")
	}
}

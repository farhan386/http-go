package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

// SiteConfig now defines the port and directory for each individual server
type SiteConfig struct {
	Port      string `json:"port"`
	Directory string `json:"directory"`
}

func main() {
	// 1. Read the configuration file
	configFile, err := os.ReadFile("config.json")
	if err != nil {
		log.Fatalf("Failed to read config file: %v", err)
	}

	var sites []SiteConfig
	err = json.Unmarshal(configFile, &sites)
	if err != nil {
		log.Fatalf("Failed to parse config file: %v", err)
	}

	// 2. Loop through each site config and start a server for it
	fmt.Println("🚀 Starting servers...")
	for _, site := range sites {
		// Use a goroutine to start each server concurrently
		// We pass 'site' as an argument to avoid a common loop variable closure issue
		go func(currentSite SiteConfig) {
			addr := ":" + currentSite.Port
			fileServer := http.FileServer(http.Dir(currentSite.Directory))

			fmt.Printf("✓ Serving http://localhost:%s from directory '%s'\n", currentSite.Port, currentSite.Directory)

			// ListenAndServe blocks, so it runs inside its own goroutine
			if err := http.ListenAndServe(addr, fileServer); err != nil {
				log.Printf("Error starting server on port %s: %v", currentSite.Port, err)
			}
		}(site)
	}

	// 3. Block the main function forever to keep the servers running
	// An empty select statement is a clean way to wait indefinitely.
	select {}
}

package main

import (
	"log"

	"goTemplate/internal/config"
	"goTemplate/router"
)

func main() {
	// Load configuration
	configInfo, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Setup router
	r := router.Setup(configInfo)

	// Start server
	log.Printf("Starting server on port %s (env: %s)", configInfo.Port, configInfo.Env)
	if err := r.Run(":" + configInfo.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

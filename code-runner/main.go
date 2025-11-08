package main

import (
	"code-runner-server/router"
	"code-runner-server/runner"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: No .env file found. Using system environment variables.")
	}

	// Get configuration from environment
	maxWorkers := getEnvAsInt("MAX_WORKERS", 3)
	queueSize := getEnvAsInt("QUEUE_SIZE", 100)

	log.Printf("Starting Code Runner Microservice...")
	log.Printf("Configuration: MAX_WORKERS=%d, QUEUE_SIZE=%d\n", maxWorkers, queueSize)

	// Initialize runner with worker pool
	err = runner.Initialize(maxWorkers, queueSize)
	if err != nil {
		log.Fatalf("Failed to initialize runner: %v", err)
	}

	// Setup graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan

		fmt.Println("\nShutting down gracefully...")
		runner.Shutdown()
		os.Exit(0)
	}()

	// Start HTTP server (this blocks)
	router.Init()
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		log.Printf("Warning: Invalid value for %s, using default %d\n", key, defaultValue)
		return defaultValue
	}

	return value
}

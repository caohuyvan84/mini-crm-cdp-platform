package main

import (
	"log"

	"object-management-service/internal/app"
)

func main() {
	// Create application
	application, err := app.New()
	if err != nil {
		log.Fatalf("Failed to create application: %v", err)
	}
	defer application.Close()

	// Run application
	if err := application.Run(); err != nil {
		log.Fatalf("Failed to run application: %v", err)
	}
}

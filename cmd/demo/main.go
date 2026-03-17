package main

import (
	"fmt"
	"time"

	zapAdapter "github.com/woozh02/log-lib/logger/zap"
)

func main() {
	fmt.Println("=== Running Zap Logger Demo ===\n")

	// Demo 1: Production Logger
	fmt.Println("--- Production Logger Demo ---")
	demoProductionLogger()

	fmt.Println("\n--- Development Logger Demo ---")
	demoDevelopmentLogger()

	fmt.Println("\n--- Logging with Tags Demo ---")
	demoLoggingWithTags()

	fmt.Println("\n--- Error Handling Demo ---")
	demoErrorHandling()

	fmt.Println("\n=== Demo Complete ===")
}

// demoProductionLogger shows basic usage of the production logger
func demoProductionLogger() {
	logger := zapAdapter.GetLogger()

	logger.Debug("Debug message from production logger")
	logger.Info("Application started successfully")
	logger.Warn("Warning: Configuration might need review")
	logger.Error("An error occurred in production logger")
}

// demoDevelopmentLogger shows the development logger with more verbose output
func demoDevelopmentLogger() {
	logger := zapAdapter.GetDevLogger()

	logger.Debug("Debug message from dev logger - more verbose output")
	logger.Info("Development environment detected")
	logger.Warn("Warning: Using development configuration")
	logger.Error("Error caught in development mode")
}

// demoLoggingWithTags shows how to add structured data (tags) to logs
func demoLoggingWithTags() {
	logger := zapAdapter.GetLogger()

	// Simple tags
	logger.DebugWithTags(
		"User login attempt",
		map[string]string{
			"username": "alice",
			"ip":       "192.168.1.100",
		},
	)

	// API request tags
	logger.InfoWithTags(
		"API request processed",
		map[string]string{
			"endpoint":   "/api/users",
			"method":     "GET",
			"status":     "200",
			"duration":   "45ms",
		},
	)

	// Warning with context tags
	logger.WarnWithTags(
		"High memory usage detected",
		map[string]string{
			"process":      "cache_worker",
			"memory_used":  "2.5GB",
			"threshold":    "2.0GB",
			"timestamp":    time.Now().Format(time.RFC3339),
		},
	)

	// Error with diagnostic tags
	logger.ErrorWithTags(
		"Database connection failed",
		map[string]string{
			"database": "postgres",
			"host":     "db.example.com",
			"port":     "5432",
			"error":    "connection timeout",
			"retry":    "3",
		},
	)
}

// demoErrorHandling shows practical error logging scenarios
func demoErrorHandling() {
	logger := zapAdapter.GetDevLogger()

	// File processing error
	logger.ErrorWithTags(
		"Failed to process uploaded file",
		map[string]string{
			"filename": "document.pdf",
			"size":     "5MB",
			"error":    "invalid PDF signature",
			"user_id":  "user_456",
		},
	)

	// Service unavailable
	logger.WarnWithTags(
		"Third-party service unavailable",
		map[string]string{
			"service":    "payment_gateway",
			"endpoint":   "https://api.payment.example.com",
			"status":     "503",
			"retries":    "2",
		},
	)

	// Recovery message
	logger.InfoWithTags(
		"Service recovered from failure",
		map[string]string{
			"service":       "email_sender",
			"downtime":      "2m15s",
			"messages_lost": "0",
			"status":        "online",
		},
	)
}

package main

import (
	"os"

	"book-apps/infrastructure/database"
	"book-apps/internal/app"
	"book-apps/internal/config"

	"github.com/sirupsen/logrus"
)

func main() {
	// Setup logger
	logrus.SetReportCaller(true)
	logrus.SetOutput(os.Stdout)
	logrus.SetFormatter(&logrus.JSONFormatter{})

	// Load configuration
	cfg := config.LoadConfig()

	// Set log level
	if cfg.LogLevel == "debug" {
		logrus.SetLevel(logrus.DebugLevel)
	} else {
		logrus.SetLevel(logrus.InfoLevel)
	}

	logrus.Info("Starting Book Apps Service...")

	// Initialize database connection
	db, err := database.NewConnection(cfg)
	if err != nil {
		logrus.Fatalf("Failed to initialize database: %v", err)
	}
	logrus.Info("Database connection established")

	// Initialize Redis connection
	// redis, err := cache.NewRedisConnection(cfg)
	// if err != nil {
	// 	logrus.Warnf("Failed to initialize Redis: %v. Continuing without cache...", err)
	// 	redis = nil
	// } else {
	// 	logrus.Info("Redis connection established")
	// }

	// Create and run application
	application := app.NewApplication(cfg, db, nil)
	application.Run()
}

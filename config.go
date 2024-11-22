package main

import (
    "os"
    "github.com/joho/godotenv"
)

// Config holds application configuration
type Config struct {
    APIKey string
}

var appConfig Config

// loadConfig loads configuration from environment variables
func loadConfig() error {
    // Try to load from .env file
    _ = godotenv.Load()

    appConfig.APIKey = os.Getenv("EXCHANGE_RATE_API_KEY")
    
    if appConfig.APIKey == "" {
        // You can set a demo key or leave empty for free tier (limited requests)
        appConfig.APIKey = "demo-key" // Replace with your actual API key
    }
    
    return nil
}

// GetConfig returns the application configuration
func GetConfig() Config {
    return appConfig
}
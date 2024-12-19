package main

// Config holds application configuration
type Config struct {
    APIBaseURL string
    CacheTTL   int // in minutes
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
    return &Config{
        APIBaseURL: "https://api.exchangerate.host/latest",
        CacheTTL:   30,
    }
}
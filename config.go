package main

type Config struct {
	APIKey     string `json:"api_key"`
	BaseURL    string `json:"base_url"`
	CacheTTL   int    `json:"cache_ttl"` // in minutes
	HTTPTimeout int    `json:"http_timeout"` // in seconds
}

func DefaultConfig() *Config {
	return &Config{
		APIKey:     "",
		BaseURL:    "https://api.exchangerate-api.com/v4/latest/",
		CacheTTL:   10, // 10 minutes
		HTTPTimeout: 30, // 30 seconds
	}
}
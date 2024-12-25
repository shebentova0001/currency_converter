package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// ExchangeRateResponse represents the API response structure
type ExchangeRateResponse struct {
	Base  string             `json:"base"`
	Rates map[string]float64 `json:"rates"`
	Date  string             `json:"date"`
}

// Config holds application configuration
type Config struct {
	APIKey     string `json:"api_key"`
	BaseURL    string `json:"base_url"`
	CacheTTL   int    `json:"cache_ttl_minutes"`
}

var (
	config     Config
	cache      map[string]ExchangeRateResponse
	cacheTime  map[string]time.Time
	supportedCurrencies = []string{"USD", "EUR", "GBP", "JPY", "CAD", "AUD", "CHF", "CNY", "INR", "BRL"}
)

func main() {
	// Load configuration
	if err := loadConfig(); err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		return
	}

	// Initialize cache
	cache = make(map[string]ExchangeRateResponse)
	cacheTime = make(map[string]time.Time)

	fmt.Println("💰 Currency Converter")
	fmt.Println("====================")
	fmt.Printf("Supported currencies: %s\n", strings.Join(supportedCurrencies, ", "))
	fmt.Println()

	for {
		displayMenu()
		handleUserInput()
	}
}

func loadConfig() error {
	// Try to load from config file first
	if file, err := os.Open("config.json"); err == nil {
		defer file.Close()
		decoder := json.NewDecoder(file)
		return decoder.Decode(&config)
	}

	// Fallback to default configuration
	config = Config{
		APIKey:   "", // You can add your API key here or in config.json
		BaseURL:  "https://api.exchangerate.host/latest",
		CacheTTL: 30,
	}
	return nil
}

func displayMenu() {
	fmt.Println("1. Convert currency")
	fmt.Println("2. Show exchange rates")
	fmt.Println("3. List supported currencies")
	fmt.Println("4. Exit")
	fmt.Print("Choose an option: ")
}

func handleUserInput() {
	var choice string
	fmt.Scanln(&choice)

	switch choice {
	case "1":
		convertCurrency()
	case "2":
		showExchangeRates()
	case "3":
		listCurrencies()
	case "4":
		fmt.Println("Goodbye!")
		os.Exit(0)
	default:
		fmt.Println("Invalid option. Please try again.")
	}
	fmt.Println()
}

func convertCurrency() {
	var amount float64
	var fromCurrency, toCurrency string

	fmt.Print("Enter amount to convert: ")
	fmt.Scanln(&amount)

	fmt.Print("Enter source currency (e.g., USD): ")
	fmt.Scanln(&fromCurrency)
	fromCurrency = strings.ToUpper(fromCurrency)

	fmt.Print("Enter target currency (e.g., EUR): ")
	fmt.Scanln(&toCurrency)
	toCurrency = strings.ToUpper(toCurrency)

	// Validate currencies
	if !isValidCurrency(fromCurrency) || !isValidCurrency(toCurrency) {
		fmt.Println("Error: One or more currencies are not supported.")
		return
	}

	result, err := convert(amount, fromCurrency, toCurrency)
	if err != nil {
		fmt.Printf("Error converting currency: %v\n", err)
		return
	}

	fmt.Printf("\n💱 Conversion Result:\n")
	fmt.Printf("%.2f %s = %.2f %s\n", amount, fromCurrency, result, toCurrency)
}

func showExchangeRates() {
	var baseCurrency string
	fmt.Print("Enter base currency (e.g., USD): ")
	fmt.Scanln(&baseCurrency)
	baseCurrency = strings.ToUpper(baseCurrency)

	if !isValidCurrency(baseCurrency) {
		fmt.Println("Error: Currency not supported.")
		return
	}

	rates, err := getExchangeRates(baseCurrency)
	if err != nil {
		fmt.Printf("Error fetching exchange rates: %v\n", err)
		return
	}

	fmt.Printf("\n📊 Exchange Rates for %s:\n", baseCurrency)
	fmt.Println("Date:", rates.Date)
	for currency, rate := range rates.Rates {
		if isValidCurrency(currency) {
			fmt.Printf("  %s: %.4f\n", currency, rate)
		}
	}
}

func listCurrencies() {
	fmt.Println("\n📋 Supported Currencies:")
	for i, currency := range supportedCurrencies {
		fmt.Printf("  %d. %s\n", i+1, currency)
	}
}

func convert(amount float64, from, to string) (float64, error) {
	if from == to {
		return amount, nil
	}

	rates, err := getExchangeRates(from)
	if err != nil {
		return 0, err
	}

	rate, exists := rates.Rates[to]
	if !exists {
		return 0, fmt.Errorf("exchange rate for %s not found", to)
	}

	return amount * rate, nil
}

func getExchangeRates(base string) (*ExchangeRateResponse, error) {
	// Check cache first
	if cached, exists := cache[base]; exists {
		if time.Since(cacheTime[base]) < time.Duration(config.CacheTTL)*time.Minute {
			return &cached, nil
		}
	}

	// Build API URL
	url := fmt.Sprintf("%s?base=%s", config.BaseURL, base)
	if config.APIKey != "" {
		url += "&access_key=" + config.APIKey
	}

	// Make API request
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch exchange rates: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	var rates ExchangeRateResponse
	if err := json.Unmarshal(body, &rates); err != nil {
		return nil, fmt.Errorf("failed to parse response: %v", err)
	}

	// Cache the response
	cache[base] = rates
	cacheTime[base] = time.Now()

	return &rates, nil
}

func isValidCurrency(currency string) bool {
	for _, supported := range supportedCurrencies {
		if supported == currency {
			return true
		}
	}
	return false
}
package main

import (
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "time"
)

// ExchangeRateAPIResponse represents the response from the exchange rate API
type ExchangeRateAPIResponse struct {
    Base  string             `json:"base"`
    Date  string             `json:"date"`
    Rates map[string]float64 `json:"rates"`
}

// CurrencyConverter handles currency conversion operations
type CurrencyConverter struct {
    baseURL    string
    apiKey     string
    cache      map[string]float64
    lastUpdate time.Time
    cacheTTL   time.Duration
}

// NewCurrencyConverter creates a new currency converter instance
func NewCurrencyConverter() *CurrencyConverter {
    return &CurrencyConverter{
        baseURL:  "https://api.exchangerate.host/latest",
        cache:    make(map[string]float64),
        cacheTTL: 30 * time.Minute, // Cache exchange rates for 30 minutes
    }
}

// Convert converts an amount from one currency to another
func (c *CurrencyConverter) Convert(from, to string, amount float64) (float64, error) {
    if from == to {
        return amount, nil
    }
    
    // Update rates if cache is expired
    if time.Since(c.lastUpdate) > c.cacheTTL {
        if err := c.updateRates(); err != nil {
            return 0, fmt.Errorf("failed to update exchange rates: %v", err)
        }
    }
    
    // Get conversion rate
    rate, err := c.getConversionRate(from, to)
    if err != nil {
        return 0, err
    }
    
    return amount * rate, nil
}

// getConversionRate gets the conversion rate between two currencies
func (c *CurrencyConverter) getConversionRate(from, to string) (float64, error) {
    // If we have direct rate in cache, use it
    cacheKey := from + "_" + to
    if rate, exists := c.cache[cacheKey]; exists {
        return rate, nil
    }
    
    // Convert via base currency (EUR)
    fromRate, fromExists := c.cache["EUR_"+from]
    toRate, toExists := c.cache["EUR_"+to]
    
    if !fromExists || !toExists {
        return 0, fmt.Errorf("unsupported currency pair: %s to %s", from, to)
    }
    
    // Calculate cross rate: (1 EUR / fromRate) * toRate
    rate := (1.0 / fromRate) * toRate
    c.cache[cacheKey] = rate // Cache the calculated rate
    
    return rate, nil
}

// updateRates fetches the latest exchange rates from the API
func (c *CurrencyConverter) updateRates() error {
    url := fmt.Sprintf("%s?base=EUR", c.baseURL)
    
    resp, err := http.Get(url)
    if err != nil {
        return fmt.Errorf("failed to fetch exchange rates: %v", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return fmt.Errorf("API returned status: %s", resp.Status)
    }
    
    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return fmt.Errorf("failed to read response: %v", err)
    }
    
    var apiResponse ExchangeRateAPIResponse
    if err := json.Unmarshal(body, &apiResponse); err != nil {
        return fmt.Errorf("failed to parse response: %v", err)
    }
    
    // Update cache with EUR base rates
    for currency, rate := range apiResponse.Rates {
        c.cache["EUR_"+currency] = rate
    }
    c.cache["EUR_EUR"] = 1.0 // Add EUR to EUR rate
    
    c.lastUpdate = time.Now()
    fmt.Println("✅ Exchange rates updated successfully")
    
    return nil
}

// PrintSupportedCurrencies displays commonly supported currencies
func (c *CurrencyConverter) PrintSupportedCurrencies() {
    commonCurrencies := []string{
        "USD", "EUR", "GBP", "JPY", "CAD", "AUD", "CHF", "CNY", "HKD",
        "SGD", "SEK", "NOK", "DKK", "NZD", "MXN", "INR", "BRL", "RUB",
        "ZAR", "KRW", "TRY", "PLN", "THB", "IDR", "HUF", "CZK", "ILS",
        "CLP", "PHP", "AED", "COP", "SAR", "MYR", "RON", "BGN",
    }
    
    fmt.Println("\n💱 Supported Currencies:")
    fmt.Println("========================")
    for i, currency := range commonCurrencies {
        fmt.Printf("%-6s", currency)
        if (i+1)%8 == 0 {
            fmt.Println()
        }
    }
    fmt.Println()
}
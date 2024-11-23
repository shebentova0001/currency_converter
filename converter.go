package main

import (
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "time"
)

// ExchangeRateResponse represents the API response structure
type ExchangeRateResponse struct {
    Result             string             `json:"result"`
    Documentation      string             `json:"documentation"`
    TermsOfUse         string             `json:"terms_of_use"`
    TimeLastUpdateUnix int64              `json:"time_last_update_unix"`
    TimeNextUpdateUnix int64              `json:"time_next_update_unix"`
    BaseCode           string             `json:"base_code"`
    ConversionRates    map[string]float64 `json:"conversion_rates"`
}

// ConvertCurrency converts an amount from one currency to another
func ConvertCurrency(amount float64, fromCurrency string, toCurrency string) (float64, error) {
    // Validate input currencies
    if !isValidCurrency(fromCurrency) || !isValidCurrency(toCurrency) {
        return 0, fmt.Errorf("invalid currency code. Supported: USD, EUR, GBP, JPY, CAD, AUD, CHF, CNY")
    }

    // Get exchange rates
    rates, err := getExchangeRates(fromCurrency)
    if err != nil {
        return 0, fmt.Errorf("failed to get exchange rates: %v", err)
    }

    // Find the conversion rate
    rate, exists := rates[toCurrency]
    if !exists {
        return 0, fmt.Errorf("conversion rate for %s not found", toCurrency)
    }

    // Calculate converted amount
    convertedAmount := amount * rate
    return convertedAmount, nil
}

// getExchangeRates fetches current exchange rates from the API
func getExchangeRates(baseCurrency string) (map[string]float64, error) {
    config := GetConfig()
    
    // Using exchangerate-api.com (free tier available)
    // You can replace this with any other exchange rate API
    url := fmt.Sprintf("https://v6.exchangerate-api.com/v6/%s/latest/%s", config.APIKey, baseCurrency)
    
    client := &http.Client{Timeout: 10 * time.Second}
    
    resp, err := client.Get(url)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("API request failed with status: %s", resp.Status)
    }

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, err
    }

    var apiResponse ExchangeRateResponse
    err = json.Unmarshal(body, &apiResponse)
    if err != nil {
        return nil, err
    }

    if apiResponse.Result != "success" {
        return nil, fmt.Errorf("API returned error result")
    }

    return apiResponse.ConversionRates, nil
}

// isValidCurrency checks if the currency code is supported
func isValidCurrency(currency string) bool {
    supportedCurrencies := map[string]bool{
        "USD": true, "EUR": true, "GBP": true, "JPY": true,
        "CAD": true, "AUD": true, "CHF": true, "CNY": true,
    }
    return supportedCurrencies[currency]
}
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
)

type ExchangeRates struct {
	Rates map[string]float64 `json:"rates"`
	Base  string             `json:"base"`
	Date  string             `json:"date"`
}

type CurrencyConverter struct {
	apiKey     string
	baseURL    string
	ratesCache map[string]float64
}

func NewCurrencyConverter(apiKey string) *CurrencyConverter {
	return &CurrencyConverter{
		apiKey:     apiKey,
		baseURL:    "https://api.exchangerate-api.com/v4/latest/",
		ratesCache: make(map[string]float64),
	}
}

func (c *CurrencyConverter) GetExchangeRates(baseCurrency string) (*ExchangeRates, error) {
	// Try cache first
	if rate, exists := c.ratesCache[baseCurrency]; exists {
		return &ExchangeRates{
			Rates: map[string]float64{"USD": rate}, // Simplified cache
			Base:  baseCurrency,
		}, nil
	}

	url := c.baseURL + baseCurrency
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch exchange rates: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	var rates ExchangeRates
	err = json.Unmarshal(body, &rates)
	if err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %v", err)
	}

	// Cache the rates
	for currency, rate := range rates.Rates {
		c.ratesCache[currency] = rate
	}

	return &rates, nil
}

func (c *CurrencyConverter) Convert(amount float64, fromCurrency, toCurrency string) (float64, error) {
	if fromCurrency == toCurrency {
		return amount, nil
	}

	rates, err := c.GetExchangeRates(fromCurrency)
	if err != nil {
		return 0, err
	}

	rate, exists := rates.Rates[toCurrency]
	if !exists {
		return 0, fmt.Errorf("exchange rate for %s not found", toCurrency)
	}

	return amount * rate, nil
}

func main() {
	// For demo purposes, we'll use a free API that doesn't require key
	converter := NewCurrencyConverter("")

	fmt.Println("=== Currency Converter ===")
	fmt.Println("Supported currencies: USD, EUR, GBP, JPY, CAD, AUD, CHF, CNY")
	fmt.Println("Enter 'quit' to exit")

	for {
		fmt.Print("\nEnter amount: ")
		var amountInput string
		fmt.Scanln(&amountInput)

		if strings.ToLower(amountInput) == "quit" {
			break
		}

		amount, err := strconv.ParseFloat(amountInput, 64)
		if err != nil {
			fmt.Println("Invalid amount. Please enter a valid number.")
			continue
		}

		fmt.Print("From currency (e.g., USD): ")
		var fromCurrency string
		fmt.Scanln(&fromCurrency)
		fromCurrency = strings.ToUpper(fromCurrency)

		fmt.Print("To currency (e.g., EUR): ")
		var toCurrency string
		fmt.Scanln(&toCurrency)
		toCurrency = strings.ToUpper(toCurrency)

		result, err := converter.Convert(amount, fromCurrency, toCurrency)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}

		fmt.Printf("💱 %.2f %s = %.2f %s\n", amount, fromCurrency, result, toCurrency)
	}
}
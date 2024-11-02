package main

import (
	"fmt"
	"strings"
)

func ValidateCurrency(currency string) bool {
	// List of common currency codes
	supportedCurrencies := map[string]bool{
		"USD": true, "EUR": true, "GBP": true, "JPY": true,
		"CAD": true, "AUD": true, "CHF": true, "CNY": true,
		"INR": true, "BRL": true, "RUB": true, "KRW": true,
		"MXN": true, "SGD": true, "HKD": true, "NZD": true,
	}

	return supportedCurrencies[strings.ToUpper(currency)]
}

func PrintSupportedCurrencies() {
	fmt.Println("🪙 Supported Currencies:")
	currencies := []string{
		"USD - US Dollar", "EUR - Euro", "GBP - British Pound",
		"JPY - Japanese Yen", "CAD - Canadian Dollar", "AUD - Australian Dollar",
		"CHF - Swiss Franc", "CNY - Chinese Yuan", "INR - Indian Rupee",
		"BRL - Brazilian Real", "RUB - Russian Ruble", "KRW - South Korean Won",
		"MXN - Mexican Peso", "SGD - Singapore Dollar", "HKD - Hong Kong Dollar",
		"NZD - New Zealand Dollar",
	}

	for _, currency := range currencies {
		fmt.Println("  •", currency)
	}
}
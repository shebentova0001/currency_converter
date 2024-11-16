package main

import (
    "fmt"
    "log"
    "os"
    "strconv"
)

func main() {
    // Load environment variables
    err := loadConfig()
    if err != nil {
        log.Printf("Warning: Could not load .env file: %v", err)
    }

    // Check command line arguments
    if len(os.Args) < 4 {
        printUsage()
        return
    }

    amount, err := strconv.ParseFloat(os.Args[1], 64)
    if err != nil {
        fmt.Printf("Error: Invalid amount '%s'. Please provide a valid number.\n", os.Args[1])
        return
    }

    fromCurrency := os.Args[2]
    toCurrency := os.Args[3]

    // Perform currency conversion
    result, err := ConvertCurrency(amount, fromCurrency, toCurrency)
    if err != nil {
        fmt.Printf("Error: %v\n", err)
        return
    }

    fmt.Printf("%.2f %s = %.2f %s\n", amount, fromCurrency, result, toCurrency)
}

func printUsage() {
    fmt.Println("Currency Converter")
    fmt.Println("Usage: go run main.go <amount> <from_currency> <to_currency>")
    fmt.Println("Example: go run main.go 100 USD EUR")
    fmt.Println("Supported currencies: USD, EUR, GBP, JPY, CAD, AUD, CHF, CNY")
    fmt.Println("\nNote: You can get a free API key from exchangerate-api.com")
    fmt.Println("Set EXCHANGE_RATE_API_KEY environment variable or create a .env file")
}
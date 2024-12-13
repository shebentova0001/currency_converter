package main

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
    "strings"
)

func main() {
    fmt.Println("💰 Currency Converter")
    fmt.Println("====================")
    
    converter := NewCurrencyConverter()
    
    for {
        printMenu()
        
        reader := bufio.NewReader(os.Stdin)
        input, _ := reader.ReadString('\n')
        input = strings.TrimSpace(input)
        
        switch input {
        case "1":
            convertCurrency(converter, reader)
        case "2":
            converter.PrintSupportedCurrencies()
        case "3":
            fmt.Println("Thank you for using Currency Converter!")
            return
        default:
            fmt.Println("Invalid option. Please try again.")
        }
    }
}

func printMenu() {
    fmt.Println("\nOptions:")
    fmt.Println("1. Convert currency")
    fmt.Println("2. Show supported currencies")
    fmt.Println("3. Exit")
    fmt.Print("Choose an option (1-3): ")
}

func convertCurrency(converter *CurrencyConverter, reader *bufio.Reader) {
    fmt.Print("Enter source currency (e.g., USD): ")
    from, _ := reader.ReadString('\n')
    from = strings.TrimSpace(strings.ToUpper(from))
    
    fmt.Print("Enter target currency (e.g., EUR): ")
    to, _ := reader.ReadString('\n')
    to = strings.TrimSpace(strings.ToUpper(to))
    
    fmt.Print("Enter amount: ")
    amountStr, _ := reader.ReadString('\n')
    amountStr = strings.TrimSpace(amountStr)
    
    amount, err := strconv.ParseFloat(amountStr, 64)
    if err != nil {
        fmt.Println("Invalid amount. Please enter a valid number.")
        return
    }
    
    result, err := converter.Convert(from, to, amount)
    if err != nil {
        fmt.Printf("Error: %v\n", err)
        return
    }
    
    fmt.Printf("\n💱 Conversion Result:\n")
    fmt.Printf("%.2f %s = %.2f %s\n", amount, from, result, to)
}
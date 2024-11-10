## Currency Converter - Go Application

A simple command-line currency converter that uses real-time exchange rates from a free API.

### Features

- ✅ Real-time exchange rates
- ✅ Support for 16+ major currencies
- ✅ Simple command-line interface
- ✅ Batch conversion capability
- ✅ Basic caching mechanism
- ✅ Error handling

### Prerequisites

- Go 1.21 or later
- Internet connection (for API calls)

### Installation

1. **Clone or create the project:**
```bash
mkdir currency-converter
cd currency-converter
```

2. **Create the files** with the provided code above.

3. **Initialize Go module:**
```bash
go mod init currency-converter
```

4. **Run the application:**
```bash
go run main.go config.go utils.go batch_convert.go
```

### Usage

#### Interactive Mode
Run the application and follow the prompts:
```bash
go run .
```

Example session:
```
=== Currency Converter ===
Supported currencies: USD, EUR, GBP, JPY, CAD, AUD, CHF, CNY
Enter 'quit' to exit

Enter amount: 100
From currency (e.g., USD): USD
To currency (e.g., EUR): EUR
💱 100.00 USD = 92.50 EUR
```

#### Supported Currencies
- USD (US Dollar)
- EUR (Euro)
- GBP (British Pound)
- JPY (Japanese Yen)
- CAD (Canadian Dollar)
- AUD (Australian Dollar)
- CHF (Swiss Franc)
- CNY (Chinese Yuan)
- And more...

### API Information

This application uses the free [ExchangeRate-API](https://www.exchangerate-api.com) which:
- Doesn't require an API key for basic usage
- Provides real-time exchange rates
- Has reasonable rate limits for personal use

### Building for Distribution

To create a standalone executable:
```bash
go build -o currency-converter
```

Then run:
```bash
./currency-converter
```

### Error Handling

The application handles common errors:
- Invalid currency codes
- Network connectivity issues
- Invalid numeric input
- API rate limits

### Limitations

- Free API has rate limits
- Exchange rates may have slight delays
- Requires internet connection

### Extending

You can easily extend this application by:
1. Adding more currency codes in `utils.go`
2. Implementing a different API provider
3. Adding historical rate tracking
4. Creating a web interface

### License

This is a demo application for educational purposes.
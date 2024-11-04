package main

import (
	"fmt"
)

type ConversionRequest struct {
	Amount       float64
	FromCurrency string
	ToCurrency   string
}

type ConversionResult struct {
	ConversionRequest
	Result float64
	Error  error
}

func (c *CurrencyConverter) BatchConvert(requests []ConversionRequest) []ConversionResult {
	results := make([]ConversionResult, len(requests))

	for i, req := range requests {
		result, err := c.Convert(req.Amount, req.FromCurrency, req.ToCurrency)
		results[i] = ConversionResult{
			ConversionRequest: req,
			Result:            result,
			Error:             err,
		}
	}

	return results
}

func ExampleBatchUsage() {
	converter := NewCurrencyConverter("")
	
	requests := []ConversionRequest{
		{Amount: 100, FromCurrency: "USD", ToCurrency: "EUR"},
		{Amount: 50, FromCurrency: "EUR", ToCurrency: "GBP"},
		{Amount: 1000, FromCurrency: "JPY", ToCurrency: "USD"},
	}

	results := converter.BatchConvert(requests)

	fmt.Println("Batch Conversion Results:")
	for _, result := range results {
		if result.Error != nil {
			fmt.Printf("❌ Error converting %.2f %s to %s: %v\n", 
				result.Amount, result.FromCurrency, result.ToCurrency, result.Error)
		} else {
			fmt.Printf("✅ %.2f %s = %.2f %s\n", 
				result.Amount, result.FromCurrency, result.Result, result.ToCurrency)
		}
	}
}
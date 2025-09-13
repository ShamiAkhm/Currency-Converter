package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func main() {
	var fromCurrency string
	fmt.Println("What currency is the conversion made from?")
	fmt.Scan(&fromCurrency)
	var amount float64
	fmt.Println("Currency Amount")
	fmt.Scan(&amount)
	var toCurrency string
	fmt.Println("What currency is converted to?")
	fmt.Scan(&toCurrency)
	uppercaseFromCurrency := strings.ToUpper(fromCurrency)
	uppercaseToCurrency := strings.ToUpper(toCurrency)

	result, err := currencyConvert(uppercaseFromCurrency, uppercaseToCurrency, amount)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%.2f %s = %.2f %s", amount, uppercaseFromCurrency, result, uppercaseToCurrency)

}

type ExchangeRates struct {
	Base  string             `json:"base_code"`
	Rates map[string]float64 `json:"conversion_rates"`
}

func currencyConvert(from string, to string, amount float64) (float64, error) {
	fromRate, err := currencyConnection(from)
	if err != nil {
		return 0, err
	}
	toRate, err := currencyConnection(to)
	if err != nil {
		return 0, err
	}

	result := amount * (toRate / fromRate)
	return result, nil
}

func currencyConnection(target string) (float64, error) {
	apiKey := "932c1880fd91bf044783435e"
	url := fmt.Sprintf("https://v6.exchangerate-api.com/v6/%s/latest/USD", apiKey)
	response, err := http.Get(url)
	if err != nil {
		fmt.Println(err)
		return 0, err
	}
	body, _ := io.ReadAll(response.Body)
	defer response.Body.Close()

	var rates ExchangeRates
	err = json.Unmarshal(body, &rates)
	if err != nil {
		return 0, err
	}
	currencyRate, exist := rates.Rates[target]
	if !exist {
		return 0, fmt.Errorf("%s currency not found", target)
	}

	return currencyRate, nil
}

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"github.com/charmbracelet/huh"
)
type ApiResponse struct {
    Data map[string]Currency `json:"data"`
}

type Currency struct {
    Code  string  `json:"code"`
    Value float64 `json:"value"`
}

type FormData struct {
	Base         string
	Result       string
	BaseValueStr string
	BaseValue    float64
}

func main() {
	data, err := runForm()
	if err != nil {
		log.Fatal(err)
	}
	body, err := fetchRate(data.Base, data.Result)
	if err != nil {
		log.Fatal(err)
	}
	var resp ApiResponse
	if err := json.Unmarshal(body, &resp); err != nil {
	    log.Fatal(err)
	}
	rate := resp.Data[data.Result].Value
	converted := data.BaseValue * rate

	fmt.Printf("Base Value: %.2f %s\n", data.BaseValue, data.Base)
	fmt.Printf("Rate (%s → %s): %.6f\n", data.Base, data.Result, rate)
	fmt.Printf("Converted Value: %.2f %s\n", converted, data.Result)

}

func runForm() (*FormData, error) {
	var d FormData

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Choose the base currency").
				Options(
					huh.NewOption("$ Dollar (USA)", "USD"),
					huh.NewOption("¥ Yen (Japan)", "JPY"),
					huh.NewOption("₽ Ruble (Russia)", "RUB"),
					huh.NewOption("₹ Rupee (India)", "INR"),
				).
				Value(&d.Base),

			huh.NewSelect[string]().
				Title("Choose the result currency").
				Options(
					huh.NewOption("$ Dollar (USA)", "USD"),
					huh.NewOption("¥ Yen (Japan)", "JPY"),
					huh.NewOption("₽ Ruble (Russia)", "RUB"),
					huh.NewOption("₹ Rupee (India)", "INR"),
				).
				Value(&d.Result),

			huh.NewInput().
				Title("Enter base value").
				Value(&d.BaseValueStr).
				Validate(func(s string) error {
					if _, err := strconv.ParseFloat(s, 64); err != nil {
						return fmt.Errorf("must be a number")
					}
					return nil
				}),
		),
	)

	if err := form.Run(); err != nil {
		return nil, err
	}

	val, err := strconv.ParseFloat(d.BaseValueStr, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid float value")
	}
	d.BaseValue = val

	return &d, nil
}

func fetchRate(base, result string) ([]byte, error) {
	apiKey := os.Getenv("API_KEY_CURRENCY")
	if apiKey == "" {
		return nil, fmt.Errorf("API_KEY_CURRENCY not set")
	}

	url := fmt.Sprintf(
		"https://api.currencyapi.com/v3/latest?base_currency=%s&currencies=%s",
		base, result,
	)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("apikey", apiKey)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	return io.ReadAll(res.Body)
}


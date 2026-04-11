package fetcher

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const currencyBaseURL = "http://129.241.150.113:9090/currency"

// Antar et standard responsformat fra slike API-er, typisk {"rates": {"EUR": 0.9, ...}}
// (Avhengig av nøyaktig struktur på APIet kan det hende dere må justere denne structen litt)
type CurrencyResponse struct {
	Rates map[string]float64 `json:"rates"`
}

func FetchCurrencies(baseCurrency string, targets []string) (map[string]float64, error) {
	url := fmt.Sprintf("%s/%s", currencyBaseURL, baseCurrency)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("currency API status %d", resp.StatusCode)
	}

	var data map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	// Ekstraherer de kursene vi faktisk bryr oss om
	result := make(map[string]float64)

	// Dette er et trygt fallback i tilfelle APIet returnerer flat map eller et "rates" felt
	var ratesMap map[string]interface{}
	if rates, ok := data["rates"].(map[string]interface{}); ok {
		ratesMap = rates
	} else {
		ratesMap = data
	}

	for _, target := range targets {
		if val, exists := ratesMap[target]; exists {
			if floatVal, ok := val.(float64); ok {
				result[target] = floatVal
			}
		}
	}

	return result, nil
}

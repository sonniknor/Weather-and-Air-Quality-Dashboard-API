package fetcher

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

const restCountriesBaseURL = "http://129.241.150.113:8080/v3.1"

type RestCountryResponse struct {
	Name struct {
		Common string `json:"common"`
	} `json:"name"`
	Capital    []string               `json:"capital"`
	Latlng     []float64              `json:"latlng"`
	Population int                    `json:"population"`
	Area       float64                `json:"area"`
	Currencies map[string]interface{} `json:"currencies"` // Brukes for å finne basisvaluta
}

func FetchCountryData(countryCode string) (*RestCountryResponse, error) {
	// Henter kun de feltene vi trenger for å være effektive
	apiURL := fmt.Sprintf("%s/alpha/%s?fields=name,capital,latlng,population,area,currencies", restCountriesBaseURL, url.PathEscape(countryCode))

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("nettverksfeil mot REST Countries: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("REST Countries returnerte status %d", resp.StatusCode)
	}

	var countryData RestCountryResponse
	if err := json.NewDecoder(resp.Body).Decode(&countryData); err != nil {
		return nil, fmt.Errorf("klarte ikke parse JSON fra REST Countries: %w", err)
	}

	return &countryData, nil
}

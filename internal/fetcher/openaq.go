package fetcher

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type OpenAQResponse struct {
	Results []struct {
		Parameters []struct {
			Parameter string  `json:"parameter"`
			Value     float64 `json:"lastValue"` // Forenklet for OpenAQ v3
		} `json:"parameters"`
	} `json:"results"`
}

func FetchAirQuality(lat, lon float64) (pm25 float64, pm10 float64, level string, err error) {
	apiKey := os.Getenv("cec7b73b8cb78927bb1ed752eaaf2d099ee0c2d0638796e0a7f50c6f6b84c65a")

	// Søk innenfor 50 km (radius=50000 meter)
	url := fmt.Sprintf("https://api.openaq.org/v3/locations?coordinates=%f,%f&radius=50000", lat, lon)

	req, _ := http.NewRequest("GET", url, nil)
	if apiKey != "" {
		req.Header.Set("X-API-Key", apiKey)
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return -1, -1, "unknown", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return -1, -1, "unknown", fmt.Errorf("openaq status %d", resp.StatusCode)
	}

	var data OpenAQResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return -1, -1, "unknown", err
	}

	// Sjekker om det finnes stasjoner i det hele tatt
	if len(data.Results) == 0 {
		return -1, -1, "unknown", nil
	}

	// Forenklet aggregering (tar første stasjonens verdier for demonstrasjon)
	// I en fullverdig løsning bør dere loope gjennom alle stasjoner og finne snittet
	pm25, pm10 = -1, -1
	for _, param := range data.Results[0].Parameters {
		if param.Parameter == "pm25" {
			pm25 = param.Value
		}
		if param.Parameter == "pm10" {
			pm10 = param.Value
		}
	}

	level = calculateEPAQuality(pm25) // Implementert hjelpefunksjon under

	return pm25, pm10, level, nil
}

// Basert på EPA AQI Breakpoints for PM2.5
func calculateEPAQuality(pm25 float64) string {
	if pm25 < 0 {
		return "unknown"
	}
	if pm25 <= 12.0 {
		return "Good"
	}
	if pm25 <= 35.4 {
		return "Moderate"
	}
	if pm25 <= 55.4 {
		return "Unhealthy for Sensitive Groups"
	}
	if pm25 <= 150.4 {
		return "Unhealthy"
	}
	if pm25 <= 250.4 {
		return "Very Unhealthy"
	}
	return "Hazardous"
}

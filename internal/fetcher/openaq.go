package fetcher

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

// OpenAQ v2 JSON-formatet (Mye enklere og støtter 50km radius)
type OpenAQResponse struct {
	Results []struct {
		Measurements []struct {
			Parameter string  `json:"parameter"`
			Value     float64 `json:"value"`
		} `json:"measurements"`
	} `json:"results"`
}

func FetchAirQuality(lat, lon float64) (pm25 float64, pm10 float64, level string, err error) {
	apiKey := os.Getenv("OPENAQ_API_KEY")

	// Bruker v2/latest som faktisk støtter 50000 meter radius og returnerer verdiene direkte
	url := fmt.Sprintf("https://api.openaq.org/v2/latest?coordinates=%f,%f&radius=50000", lat, lon)

	req, _ := http.NewRequest("GET", url, nil)

	if apiKey != "" {
		req.Header.Set("X-API-Key", apiKey)
	} else {
		log.Println("ADVARSEL: OPENAQ_API_KEY er ikke satt! Dette kan gi rate-limits.")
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

	// Sjekker om det finnes målestasjoner
	if len(data.Results) == 0 {
		return -1, -1, "unknown", nil
	}

	pm25, pm10 = -1, -1

	// Looper gjennom Measurements på den første stasjonen
	for _, measurement := range data.Results[0].Measurements {
		if measurement.Parameter == "pm25" || measurement.Parameter == "pm2.5" {
			pm25 = measurement.Value
		}
		if measurement.Parameter == "pm10" {
			pm10 = measurement.Value
		}
	}

	level = calculateEPAQuality(pm25)

	return pm25, pm10, level, nil
}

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

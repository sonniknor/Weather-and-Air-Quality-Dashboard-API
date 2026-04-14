package fetcher

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

// LocationResponse brukes for det første kallet for å finne stasjonens ID
type LocationResponse struct {
	Results []struct {
		ID int `json:"id"`
	} `json:"results"`
}

// SensorsResponse brukes for det andre kallet for å hente selve målingene
type SensorsResponse struct {
	Results []struct {
		Parameter struct {
			Name string `json:"name"`
		} `json:"parameter"`
		Latest struct {
			Value float64 `json:"value"`
		} `json:"latest"`
	} `json:"results"`
}

func FetchAirQuality(lat, lon float64) (pm25 float64, pm10 float64, level string, err error) {
	apiKey := os.Getenv("OPENAQ_API_KEY")
	client := &http.Client{Timeout: 5 * time.Second}

	// --- STEG 1: Finn nærmeste målestasjon (Maks radius 25000 i v3) ---
	locUrl := fmt.Sprintf("https://api.openaq.org/v3/locations?coordinates=%f,%f&radius=25000", lat, lon)

	req1, _ := http.NewRequest("GET", locUrl, nil)
	if apiKey != "" {
		req1.Header.Set("X-API-Key", apiKey)
	} else {
		log.Println("ADVARSEL: OPENAQ_API_KEY er ikke satt!")
	}

	resp1, err := client.Do(req1)
	if err != nil {
		return -1, -1, "unknown", err
	}
	defer resp1.Body.Close()

	if resp1.StatusCode != http.StatusOK {
		return -1, -1, "unknown", fmt.Errorf("openaq locations status %d", resp1.StatusCode)
	}

	var locData LocationResponse
	if err := json.NewDecoder(resp1.Body).Decode(&locData); err != nil {
		return -1, -1, "unknown", err
	}

	// Sjekk om vi faktisk fant en stasjon innenfor 25 km
	if len(locData.Results) == 0 {
		return -1, -1, "unknown", nil
	}

	// Vi henter ID-en til den første (og dermed nærmeste) stasjonen
	locationID := locData.Results[0].ID

	// --- STEG 2: Hent sensor-data for denne spesifikke stasjonen ---
	sensUrl := fmt.Sprintf("https://api.openaq.org/v3/locations/%d/sensors", locationID)

	req2, _ := http.NewRequest("GET", sensUrl, nil)
	if apiKey != "" {
		req2.Header.Set("X-API-Key", apiKey)
	}

	resp2, err := client.Do(req2)
	if err != nil {
		return -1, -1, "unknown", err
	}
	defer resp2.Body.Close()

	if resp2.StatusCode != http.StatusOK {
		return -1, -1, "unknown", fmt.Errorf("openaq sensors status %d", resp2.StatusCode)
	}

	var sensData SensorsResponse
	if err := json.NewDecoder(resp2.Body).Decode(&sensData); err != nil {
		return -1, -1, "unknown", err
	}

	pm25, pm10 = -1, -1

	// Loop gjennom sensorene på stasjonen for å finne PM2.5 og PM10
	for _, sensor := range sensData.Results {
		if sensor.Parameter.Name == "pm25" || sensor.Parameter.Name == "pm2.5" {
			pm25 = sensor.Latest.Value
		}
		if sensor.Parameter.Name == "pm10" {
			pm10 = sensor.Latest.Value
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

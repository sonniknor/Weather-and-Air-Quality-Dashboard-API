package fetcher

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// LocationResponse oppdatert for å inkludere sensor-metadata slik at vi
// kan sjekke hva stasjonen faktisk måler før vi velger den.
type LocationResponse struct {
	Results []struct {
		ID      int `json:"id"`
		Sensors []struct {
			Parameter struct {
				Name string `json:"name"`
			} `json:"parameter"`
		} `json:"sensors"`
	} `json:"results"`
}

// SensorsResponse oppdatert med POINTER (*) på Latest
type SensorsResponse struct {
	Results []struct {
		Parameter struct {
			Name string `json:"name"`
		} `json:"parameter"`
		Latest *struct { // Stjernen her er magien som håndterer 'null' i JSON
			Value float64 `json:"value"`
		} `json:"latest"`
	} `json:"results"`
}

func FetchAirQuality(lat, lon float64) (pm25 float64, pm10 float64, level string, err error) {
	apiKey := os.Getenv("OPENAQ_API_KEY")
	client := &http.Client{Timeout: 5 * time.Second}

	// --- STEG 1: Finn målestasjoner innenfor 25km ---
	locUrl := fmt.Sprintf("https://api.openaq.org/v3/locations?coordinates=%f,%f&radius=25000", lat, lon)

	req1, _ := http.NewRequest("GET", locUrl, nil)
	if apiKey != "" {
		req1.Header.Set("X-API-Key", apiKey)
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

	var locationID int = -1

	// FEILRETTING 1: Vi ser gjennom stasjonene for å finne den første
	// som faktisk har en PM2.5 eller PM10 sensor.
	for _, loc := range locData.Results {
		for _, sensor := range loc.Sensors {
			if sensor.Parameter.Name == "pm25" || sensor.Parameter.Name == "pm2.5" || sensor.Parameter.Name == "pm10" {
				locationID = loc.ID
				break // Fant en gyldig sensor!
			}
		}
		if locationID != -1 {
			break // Avbryt ytre løkke også
		}
	}

	// Fant ingen stasjoner med PM2.5/PM10 innenfor 25km
	if locationID == -1 {
		return -1, -1, "unknown", nil
	}

	// --- STEG 2: Hent sensor-data for den riktige stasjonen ---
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

	// FEILRETTING 2: Sjekk at 'Latest' faktisk er der (!= nil) før vi henter verdi
	for _, sensor := range sensData.Results {
		if sensor.Latest != nil { // Unngår falske 0.0 verdier
			if sensor.Parameter.Name == "pm25" || sensor.Parameter.Name == "pm2.5" {
				pm25 = sensor.Latest.Value
			}
			if sensor.Parameter.Name == "pm10" {
				pm10 = sensor.Latest.Value
			}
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

package fetcher

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

// OpenAQ v3 JSON-formatet
type OpenAQResponse struct {
	Results []struct {
		Sensors []struct {
			Parameter struct {
				Name string `json:"name"`
			} `json:"parameter"`
			Latest struct {
				Value float64 `json:"value"`
			} `json:"latest"`
		} `json:"sensors"`
	} `json:"results"`
}

func FetchAirQuality(lat, lon float64) (pm25 float64, pm10 float64, level string, err error) {
	apiKey := os.Getenv("OPENAQ_API_KEY")

	// Søk innenfor 50 km (radius=50000 meter)
	url := fmt.Sprintf("https://api.openaq.org/v3/locations?coordinates=%f,%f&radius=50000", lat, lon)

	req, _ := http.NewRequest("GET", url, nil)

	// Sjekk om API-nøkkel finnes, gi en advarsel hvis ikke.
	if apiKey != "" {
		req.Header.Set("X-API-Key", apiKey)
	} else {
		log.Println("ADVARSEL: OPENAQ_API_KEY er ikke satt! Dette API-et krever ofte en nøkkel.")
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

	// Sjekker om det finnes målestasjoner i dette området i det hele tatt
	if len(data.Results) == 0 {
		return -1, -1, "unknown", nil
	}

	pm25, pm10 = -1, -1

	// OPPDATERT: Looper gjennom "Sensors" i stedet for "Parameters"
	for _, sensor := range data.Results[0].Sensors {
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

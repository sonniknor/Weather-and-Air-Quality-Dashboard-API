package fetcher

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type MeteoResponse struct {
	Hourly struct {
		Temperature2m []float64 `json:"temperature_2m"`
		Precipitation []float64 `json:"precipitation"`
	} `json:"hourly"`
}

func FetchMeteoData(lat, lon float64) (meanTemp float64, meanPrecip float64, err error) {
	// Open-Meteo krever ingen nøkkel, men vi må bruke den ansvarlig
	url := fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%f&longitude=%f&hourly=temperature_2m,precipitation", lat, lon)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return 0, 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, 0, fmt.Errorf("open-meteo status %d", resp.StatusCode)
	}

	var data MeteoResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return 0, 0, err
	}

	// Regn ut gjennomsnitt
	var sumTemp, sumPrecip float64
	countTemp := len(data.Hourly.Temperature2m)
	countPrecip := len(data.Hourly.Precipitation)

	for _, t := range data.Hourly.Temperature2m {
		sumTemp += t
	}
	for _, p := range data.Hourly.Precipitation {
		sumPrecip += p
	}

	if countTemp > 0 {
		meanTemp = sumTemp / float64(countTemp)
	}
	if countPrecip > 0 {
		meanPrecip = sumPrecip / float64(countPrecip)
	}

	return meanTemp, meanPrecip, nil
}

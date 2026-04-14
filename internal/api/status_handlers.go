package api

import (
	"encoding/json"
	"net/http"
	"time"
)

// StatusResponse definerer hva /status/ skal returnere
type StatusResponse struct {
	RestCountriesAPI int    `json:"restcountriesapi"`
	MeteoAPI         int    `json:"meteoapi"`
	CurrencyAPI      int    `json:"currencyapi"`
	Version          string `json:"version"`
	Uptime           int64  `json:"uptime"`
}

var startTime = time.Now()

// HandleGetStatus returnerer statuskoden til alle oppstrøms-APIene
func (h *Handler) HandleGetStatus(w http.ResponseWriter, r *http.Request) {
	client := &http.Client{Timeout: 3 * time.Second}

	// Sjekk RestCountries (lokalt hostet)
	rcStatus := http.StatusInternalServerError
	if resp, err := client.Get("http://129.241.150.113:8080/v3.1/all?fields=name"); err == nil {
		rcStatus = resp.StatusCode
		resp.Body.Close()
	}

	// Sjekk Open-Meteo
	meteoStatus := http.StatusInternalServerError
	if resp, err := client.Get("https://api.open-meteo.com/v1/forecast?latitude=52.52&longitude=13.41&current_weather=true"); err == nil {
		meteoStatus = resp.StatusCode
		resp.Body.Close()
	}

	// Sjekk Currency (lokalt hostet)
	currStatus := http.StatusInternalServerError
	if resp, err := client.Get("http://129.241.150.113:9090/currency/EUR"); err == nil {
		currStatus = resp.StatusCode
		resp.Body.Close()
	}

	// TODO: sjekk status for openaq
	status := StatusResponse{
		RestCountriesAPI: rcStatus,
		MeteoAPI:         meteoStatus,
		CurrencyAPI:      currStatus,
		Version:          "v1",
		Uptime:           int64(time.Since(startTime).Seconds()),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

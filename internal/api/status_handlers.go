package api

import (
	"encoding/json"
	"net/http"
	"os"
	"time"
)

var (
	RestCountriesStatusURL = "http://129.241.150.113:8080/v3.1/all?fields=name"
	MeteoStatusURL         = "https://api.open-meteo.com/v1/forecast?latitude=52.52&longitude=13.41&current_weather=true"
	CurrencyStatusURL      = "http://129.241.150.113:9090/currency/EUR"
	OpenAQStatusURL        = "https://api.openaq.org/v3/locations?limit=1"
)

// StatusResponse definerer hva /status/ skal returnere
type StatusResponse struct {
	RestCountriesAPI int    `json:"restcountriesapi"`
	MeteoAPI         int    `json:"meteoapi"`
	CurrencyAPI      int    `json:"currencyapi"`
	OpenAQAPI        int    `json:"openaq_api"`
	Version          string `json:"version"`
	Uptime           int64  `json:"uptime"`
}

var startTime = time.Now()

// HandleGetStatus returnerer statuskoden til alle oppstrøms-APIene
func (h *Handler) HandleGetStatus(w http.ResponseWriter, r *http.Request) {
	client := &http.Client{Timeout: 3 * time.Second}

	// Sjekk RestCountries (lokalt hostet)
	rcStatus := http.StatusInternalServerError
	if resp, err := client.Get(RestCountriesStatusURL); err == nil {
		rcStatus = resp.StatusCode
		resp.Body.Close()
	}

	// Sjekk Open-Meteo
	meteoStatus := http.StatusInternalServerError
	if resp, err := client.Get(MeteoStatusURL); err == nil {
		meteoStatus = resp.StatusCode
		resp.Body.Close()
	}

	// Sjekk Currency (lokalt hostet)
	currStatus := http.StatusInternalServerError
	if resp, err := client.Get(CurrencyStatusURL); err == nil {
		currStatus = resp.StatusCode
		resp.Body.Close()
	}

	// Sjekk OpenAQ
	openaqStatus := http.StatusInternalServerError
	req, err := http.NewRequest("GET", OpenAQStatusURL, nil)
	if err == nil {
		// Hent nøkkel fra miljøvariabel
		apiKey := os.Getenv("OPENAQ_API_KEY")
		if apiKey != "" {
			req.Header.Set("X-API-Key", apiKey)
		}

		resp, err := client.Do(req)
		if err == nil {
			openaqStatus = resp.StatusCode
			resp.Body.Close()
		}
	}

	status := StatusResponse{
		RestCountriesAPI: rcStatus,
		MeteoAPI:         meteoStatus,
		CurrencyAPI:      currStatus,
		OpenAQAPI:        openaqStatus,
		Version:          "v1",
		Uptime:           int64(time.Since(startTime).Seconds()),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

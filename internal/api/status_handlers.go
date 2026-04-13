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

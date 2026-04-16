package models

// RegistrationRequest representerer innholdet fra en POST/PUT forespørsel
type Registration struct {
	ID         string       `json:"id" firestore:"id"`
	Country    string       `json:"country,omitempty" firestore:"country,omitempty"`
	IsoCode    string       `json:"isoCode,omitempty" firestore:"isoCode,omitempty"`
	Features   FeatureFlags `json:"features" firestore:"features"`
	LastChange string       `json:"lastChange" firestore:"lastChange"` // Format: YYYYMMDD HH:mm
}

type FeatureFlags struct {
	Temperature      bool     `json:"temperature" firestore:"temperature"`
	Precipitation    bool     `json:"precipitation" firestore:"precipitation"`
	AirQuality       bool     `json:"airQuality" firestore:"airQuality"`
	Capital          bool     `json:"capital" firestore:"capital"`
	Coordinates      bool     `json:"coordinates" firestore:"coordinates"`
	Population       bool     `json:"population" firestore:"population"`
	Area             bool     `json:"area" firestore:"area"`
	TargetCurrencies []string `json:"targetCurrencies" firestore:"targetCurrencies"`
}

// Dashboard representerer en ferdig utfylt dashboard respons
type Dashboard struct {
	Country       string            `json:"country"`
	IsoCode       string            `json:"isoCode"`
	Features      DashboardFeatures `json:"features"`
	LastRetrieval string            `json:"lastRetrieval"`
}

type DashboardFeatures struct {
	Temperature      *float64           `json:"temperature,omitempty"`
	Precipitation    *float64           `json:"precipitation,omitempty"`
	AirQuality       *AirQualityData    `json:"airQuality,omitempty"`
	Capital          *string            `json:"capital,omitempty"`
	Coordinates      *CoordinatesData   `json:"coordinates,omitempty"`
	Population       *int               `json:"population,omitempty"`
	Area             *float64           `json:"area,omitempty"`
	TargetCurrencies map[string]float64 `json:"targetCurrencies,omitempty"`
}

type AirQualityData struct {
	Pm25  float64 `json:"pm25"`
	Pm10  float64 `json:"pm10"`
	Level string  `json:"level"`
}

type CoordinatesData struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// Notification representerer en registrert webhook
type Notification struct {
	ID        string     `json:"id" firestore:"id"`
	URL       string     `json:"url" firestore:"url"`         // URL-en vi skal sende data til
	Country   string     `json:"country" firestore:"country"` // ISO-koden til landet de vil overvåke
	Event     string     `json:"event" firestore:"event"`     // REGISTER, CHANGE, DELETE, INVOKE, THRESHOLD
	Threshold *Threshold `json:"threshold,omitempty" firestore:"threshold,omitempty"`
}

// Threshold inneholder data for en grenseverdi
type Threshold struct {
	Field    string  `json:"field" firestore:"field"`
	Operator string  `json:"operator" firestore:"operator"`
	Value    float64 `json:"value" firestore:"value"`
}

// WebhookPayload er standardformatet for livssyklus-hendelser (REGISTER, CHANGE, DELETE, INVOKE)
type WebhookPayload struct {
	ID      string `json:"id"`
	Country string `json:"country"`
	Event   string `json:"event"`
	Time    string `json:"time"`
}

// ThresholdDetails inneholder ekstra detaljer når en grenseverdi krysses
type ThresholdDetails struct {
	Field         string  `json:"field"`
	Operator      string  `json:"operator"`
	Threshold     float64 `json:"threshold"`
	MeasuredValue float64 `json:"measuredValue"`
}

// ThresholdPayload er formatet som sendes for THRESHOLD-hendelser
type ThresholdPayload struct {
	WebhookPayload
	Details ThresholdDetails `json:"details"`
}

// StatusResponse definerer hva /status/ skal returnere
type StatusResponse struct {
	RestCountriesAPI int    `json:"restcountriesapi"`
	MeteoAPI         int    `json:"meteoapi"`
	CurrencyAPI      int    `json:"currencyapi"`
	OpenAQAPI        int    `json:"openaq_api"`
	NotificationDB   int    `json:"notification_db"`
	Webhooks         int    `json:"webhooks"`
	Version          string `json:"version"`
	Uptime           int64  `json:"uptime"`
}

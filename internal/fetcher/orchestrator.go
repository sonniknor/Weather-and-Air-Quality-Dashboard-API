package fetcher

import (
	"log"
	"time"

	"assignment-2/internal/models"
)

// BuildDashboard bygger dashboardet basert på konfigurasjonen.
func BuildDashboard(reg *models.Registration) (*models.Dashboard, error) {
	dashboard := &models.Dashboard{
		Country:       reg.Country,
		IsoCode:       reg.IsoCode,
		LastRetrieval: time.Now().Format("20060102 15:04"), // Server-tid
		Features:      models.DashboardFeatures{},
	}

	// 1. HENT LANDSDATA (Påkrevd for å få koordinater og basisvaluta)
	countryData, err := FetchCountryData(reg.IsoCode)
	if err != nil {
		log.Printf("Feil ved henting av land: %v", err)
		return dashboard, err
	}

	if dashboard.Country == "" {
		dashboard.Country = countryData.Name.Common
	}

	// Mapper data basert på feature flags
	if reg.Features.Capital && len(countryData.Capital) > 0 {
		firstCapital := countryData.Capital[0] // Første by
		dashboard.Features.Capital = &firstCapital
	}
	if reg.Features.Population {
		pop := countryData.Population
		dashboard.Features.Population = &pop
	}
	if reg.Features.Area {
		area := countryData.Area
		dashboard.Features.Area = &area
	}
	if reg.Features.Coordinates && len(countryData.Latlng) >= 2 {
		dashboard.Features.Coordinates = &models.CoordinatesData{
			Latitude:  countryData.Latlng[0],
			Longitude: countryData.Latlng[1],
		}
	}

	// 2. HENT VÆRDATA
	if (reg.Features.Temperature || reg.Features.Precipitation) && len(countryData.Latlng) >= 2 {
		meanTemp, meanPrecip, err := FetchMeteoData(countryData.Latlng[0], countryData.Latlng[1])
		if err == nil {
			if reg.Features.Temperature {
				dashboard.Features.Temperature = &meanTemp
			}
			if reg.Features.Precipitation {
				dashboard.Features.Precipitation = &meanPrecip
			}
		} else {
			log.Printf("Kunne ikke hente vær (partial failure): %v", err) //
		}
	}

	// 3. HENT LUFTKVALITET
	if reg.Features.AirQuality && len(countryData.Latlng) >= 2 {
		pm25, pm10, level, err := FetchAirQuality(countryData.Latlng[0], countryData.Latlng[1])
		if err == nil {
			dashboard.Features.AirQuality = &models.AirQualityData{
				Pm25:  pm25,
				Pm10:  pm10,
				Level: level,
			}
		} else {
			log.Printf("Kunne ikke hente luftkvalitet (partial failure): %v", err) //
		}
	}

	// 4. HENT VALUTA
	if len(reg.Features.TargetCurrencies) > 0 && len(countryData.Currencies) > 0 {
		var baseCurrency string
		for key := range countryData.Currencies {
			baseCurrency = key
			break // Tar bare den første basisvalutaen vi finner
		}

		if baseCurrency != "" {
			rates, err := FetchCurrencies(baseCurrency, reg.Features.TargetCurrencies)
			if err == nil {
				dashboard.Features.TargetCurrencies = rates
			} else {
				log.Printf("Kunne ikke hente valuta (partial failure): %v", err) //
			}
		}
	}

	return dashboard, nil
}

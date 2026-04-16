package webhooks

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"assignment-2/internal/models"

	"cloud.google.com/go/firestore"
)

// TriggerNotifications sjekker om noen har abonnert på landet i dashboardet (INVOKE og THRESHOLD),
// og sender dem en webhook hvis de har det.
func TriggerNotifications(db *firestore.Client, dash *models.Dashboard) {
	ctx := context.Background()

	// 1. Hent ut ALLE notifications fra databasen (uten Where, slik at land="" også blir med)
	iter := db.Collection("notifications").Documents(ctx)
	defer iter.Stop()

	// 2. Gå gjennom alle webhooks
	for {
		doc, err := iter.Next()
		if err != nil {
			break
		}

		var notif models.Notification
		doc.DataTo(&notif)
		notif.ID = doc.Ref.ID

		// Filtrer på land (hvis webhooken har et spesifikt land)
		if notif.Country != "" && notif.Country != dash.IsoCode {
			continue
		}

		currentTime := time.Now().Format("20060102 15:04")

		// 1. Håndter INVOKE-hendelse (Utløses hver gang noen henter dashboardet)
		if notif.Event == "INVOKE" {
			payload := models.WebhookPayload{
				ID:      notif.ID,
				Country: dash.IsoCode,
				Event:   "INVOKE",
				Time:    currentTime,
			}
			payloadBytes, _ := json.Marshal(payload)
			go sendWebhook(notif.URL, payloadBytes)
		}

		// 2. Håndter THRESHOLD-hendelse (Utløses bare hvis data krysser grensen)
		if notif.Event == "THRESHOLD" && notif.Threshold != nil {
			measuredValue, exists := getFieldValue(dash, notif.Threshold.Field)

			if exists && isThresholdCrossed(measuredValue, notif.Threshold.Operator, notif.Threshold.Value) {
				payload := models.ThresholdPayload{
					WebhookPayload: models.WebhookPayload{
						ID:      notif.ID,
						Country: dash.IsoCode,
						Event:   "THRESHOLD",
						Time:    currentTime,
					},
					Details: models.ThresholdDetails{
						Field:         notif.Threshold.Field,
						Operator:      notif.Threshold.Operator,
						Threshold:     notif.Threshold.Value,
						MeasuredValue: measuredValue,
					},
				}
				payloadBytes, _ := json.Marshal(payload)
				go sendWebhook(notif.URL, payloadBytes)
			}
		}
	}
}

// TriggerLifecycleEvent håndterer hendelser som REGISTER, CHANGE og DELETE
// Denne kalles fra registration_handlers.go når en registrering endres.
func TriggerLifecycleEvent(db *firestore.Client, countryCode string, eventType string) {
	ctx := context.Background()
	iter := db.Collection("notifications").Documents(ctx)
	defer iter.Stop()

	for {
		doc, err := iter.Next()
		if err != nil {
			break
		}

		var notif models.Notification
		doc.DataTo(&notif)
		notif.ID = doc.Ref.ID

		// Sjekk om webhooken bryr seg om dette landet (tomt land = gjelder alle land)
		if notif.Country != "" && notif.Country != countryCode {
			continue
		}

		// Hvis webhooken lytter etter akkurat denne hendelsen (REGISTER, CHANGE, DELETE)
		if notif.Event == eventType {
			payload := models.WebhookPayload{
				ID:      notif.ID,
				Country: countryCode,
				Event:   eventType,
				Time:    time.Now().Format("20060102 15:04"),
			}
			payloadBytes, _ := json.Marshal(payload)
			go sendWebhook(notif.URL, payloadBytes)
		}
	}
}

// Hjelpefunksjon for å trekke ut riktig tall fra dashboardet basert på feltnavn
func getFieldValue(dash *models.Dashboard, field string) (float64, bool) {
	switch field {
	case "temperature":
		if dash.Features.Temperature != nil {
			return *dash.Features.Temperature, true
		}
	case "precipitation":
		if dash.Features.Precipitation != nil {
			return *dash.Features.Precipitation, true
		}
	case "pm25":
		if dash.Features.AirQuality != nil {
			return dash.Features.AirQuality.Pm25, true
		}
	case "pm10":
		if dash.Features.AirQuality != nil {
			return dash.Features.AirQuality.Pm10, true
		}
	}
	return 0, false
}

// Hjelpefunksjon for å sjekke om verdien krysser grensen
func isThresholdCrossed(measured float64, operator string, threshold float64) bool {
	if operator == ">" {
		return measured > threshold
	} else if operator == "<" {
		return measured < threshold
	}
	// Advanced task sier du kan støtte >= osv., det kan legges til her!
	return false
}

func sendWebhook(url string, payload []byte) {
	client := &http.Client{Timeout: 5 * time.Second}

	resp, err := client.Post(url, "application/json", bytes.NewBuffer(payload))
	if err != nil {
		log.Printf("Klarte ikke levere webhook til %s: %v", url, err)
		return
	}
	defer resp.Body.Close()

	log.Printf("Webhook levert til %s med statuskode %d", url, resp.StatusCode)
}

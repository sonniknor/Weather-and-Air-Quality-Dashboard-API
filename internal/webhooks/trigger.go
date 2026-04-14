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

// TriggerNotifications sjekker om noen har abonnert på landet i dashboardet,
// og sender dem en kopi av dataene hvis de har det.
func TriggerNotifications(db *firestore.Client, dash *models.Dashboard) {
	ctx := context.Background()

	// 1. Hent ut ALLE notifications fra databasen
	iter := db.Collection("notifications").Where("country", "==", dash.IsoCode).Documents(ctx)
	defer iter.Stop()

	// Gjør dashboardet om til JSON, for dette er meldingen vi skal sende
	payloadBytes, err := json.Marshal(dash)
	if err != nil {
		log.Printf("Webhook error: Could not make dashboard to JSON: %v", err)
		return
	}

	// 2. Gå gjennom alle webhooks
	for {
		doc, err := iter.Next()
		if err != nil {
			break
		}

		var notif models.Notification
		doc.DataTo(&notif)

		log.Printf("Sender webhook til %s for land %s", notif.URL, dash.IsoCode)

		// Fyr av meldingen i en egen "goroutine" (tråd)
		go sendWebhook(notif.URL, payloadBytes)
	}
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

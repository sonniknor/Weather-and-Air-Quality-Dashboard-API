package api

import (
	"assignment-2/internal/webhooks"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"assignment-2/internal/fetcher"
	"assignment-2/internal/models"
)

// HandleGetDashboard håndterer GET /assignment-2/v1/dashboards/{id}
func (h *Handler) HandleGetDashboard(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ctx := r.Context()

	// --- 1. SJEKK CACHE FØRST ---
	cachedDash, err := h.GetDashboardCache(ctx, id)
	if err == nil {
		// Vi fant en cache! Er den fersk nok? (La oss si 60 minutter)
		// Merk: Formatet må matche det dere lagrer ("20060102 15:04")
		cacheTime, parseErr := time.Parse("20060102 15:04", cachedDash.LastRetrieval)
		if parseErr == nil && time.Since(cacheTime) < 60*time.Minute {
			log.Printf("Bruker cachet dashboard for registrering %s", id)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(cachedDash)
			return // AVSLUTT HER! Vi sparte nettopp 4 API-kall!
		}
	}

	// --- 2. HENT REGISTRERING (hvis cachen var tom eller for gammel) ---
	doc, err := h.DB.Collection(RegistrationsCollection).Doc(id).Get(ctx)
	if err != nil {
		http.Error(w, "Dashboard/Registration ikke funnet", http.StatusNotFound)
		return
	}

	var reg models.Registration
	if err := doc.DataTo(&reg); err != nil {
		http.Error(w, "Feil ved lesing av data", http.StatusInternalServerError)
		return
	}
	reg.ID = doc.Ref.ID

	// --- 3. BYGG NYTT DASHBOARD FRA EKSTERNE APIER ---
	dashboard, err := fetcher.BuildDashboard(&reg)
	if err != nil {
		http.Error(w, "Klarte ikke å hente oppstrømsdata", http.StatusInternalServerError)
		return
	}

	// --- 4. LAGRE I CACHE & SEND WEBHOOKS (Asynkront) ---
	go func() {
		// Vi lagrer det nye dashboardet slik at neste bruker får det raskt
		h.SaveDashboardCache(context.Background(), id, dashboard)
		// Fyr av webhooks som før
		webhooks.TriggerNotifications(h.DB, dashboard)
	}()

	// --- 5. RETURNER TIL BRUKER ---
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dashboard)
}

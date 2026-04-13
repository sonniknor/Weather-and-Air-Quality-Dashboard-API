package api

import (
	"assignment-2/internal/webhooks"
	"encoding/json"
	"log"
	"net/http"

	"assignment-2/internal/fetcher"
	"assignment-2/internal/models"
)

// HandleGetDashboard håndterer GET /assignment-2/v1/dashboards/{id}
func (h *Handler) HandleGetDashboard(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ctx := r.Context()

	// 1. Hent registreringen fra databasen først
	doc, err := h.DB.Collection(RegistrationsCollection).Doc(id).Get(ctx)
	if err != nil {
		log.Printf("Fant ikke registrering med ID %s: %v", id, err)
		http.Error(w, "Dashboard/Registration ikke funnet", http.StatusNotFound)
		return
	}

	var reg models.Registration
	if err := doc.DataTo(&reg); err != nil {
		log.Printf("Klarte ikke parse database-dokument: %v", err)
		http.Error(w, "Feil ved lesing av data", http.StatusInternalServerError)
		return
	}
	reg.ID = doc.Ref.ID

	// 2. Bygg dashboardet via Orchestrator
	dashboard, err := fetcher.BuildDashboard(&reg)
	if err != nil {
		log.Printf("Feil under bygging av dashboard: %v", err)
		// Hvis alt feiler (f.eks. RestCountries er nede), sender vi en 500
		http.Error(w, "Klarte ikke å hente oppstrømsdata", http.StatusInternalServerError)
		return
	}

	/// 3. Skyt ut webhooks til de som abonnerer på dette landet
	// Dette kjører i bakgrunnen, så brukeren som ba om dashboardet slipper å vente.
	go func() {
		webhooks.TriggerNotifications(h.DB, dashboard)
	}()

	// 4. Returner det ferdige Dashboardet til brukeren
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dashboard)
}

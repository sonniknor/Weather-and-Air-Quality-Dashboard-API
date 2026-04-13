package api

import (
	"encoding/json"
	"log"
	"net/http"

	"assignment-2/internal/models"
)

// HandlePostNotification håndterer POST /assignment-2/v1/notifications/
func (h *Handler) HandlePostNotification(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var notif models.Notification
	if err := json.NewDecoder(r.Body).Decode(&notif); err != nil {
		http.Error(w, "Ugyldig JSON-payload", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	ref, _, err := h.DB.Collection(NotificationsCollection).Add(ctx, notif)
	if err != nil {
		log.Printf("Klarte ikke å lagre notification: %v", err)
		http.Error(w, "Feil ved lagring i database", http.StatusInternalServerError)
		return
	}

	notif.ID = ref.ID

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"id": notif.ID,
	})
}

// HandleGetNotification håndterer GET /assignment-2/v1/notifications/{id}
func (h *Handler) HandleGetNotification(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ctx := r.Context()

	doc, err := h.DB.Collection(NotificationsCollection).Doc(id).Get(ctx)
	if err != nil {
		http.Error(w, "Notification ikke funnet", http.StatusNotFound)
		return
	}

	var notif models.Notification
	if err := doc.DataTo(&notif); err != nil {
		http.Error(w, "Feil ved lesing av data", http.StatusInternalServerError)
		return
	}
	notif.ID = doc.Ref.ID

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notif)
}

// HandleGetAllNotifications håndterer GET /assignment-2/v1/notifications/
func (h *Handler) HandleGetAllNotifications(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	iter := h.DB.Collection(NotificationsCollection).Documents(ctx)
	defer iter.Stop()

	var results []models.Notification
	for {
		doc, err := iter.Next()
		if err != nil {
			if err.Error() == "iterator is done" || err.Error() == "no more items in iterator" {
				break
			}
			http.Error(w, "Feil ved uthenting av data", http.StatusInternalServerError)
			return
		}
		var notif models.Notification
		doc.DataTo(&notif)
		notif.ID = doc.Ref.ID
		results = append(results, notif)
	}

	if results == nil {
		results = []models.Notification{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

// HandleDeleteNotification håndterer DELETE /assignment-2/v1/notifications/{id}
func (h *Handler) HandleDeleteNotification(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ctx := r.Context()

	_, err := h.DB.Collection(NotificationsCollection).Doc(id).Delete(ctx)
	if err != nil {
		http.Error(w, "Klarte ikke slette notification", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

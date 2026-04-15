package api

import (
	"cloud.google.com/go/firestore"
)

type Handler struct {
	DB *firestore.Client
}

// Vi lagrer navnene på database-samlingene (collections) som konstanter.
// Dette gjør vi for å unngå skrivefeil i koden.
const (
	RegistrationsCollection = "registrations"
	NotificationsCollection = "notifications"
)

import (
"context"
"assignment-2/internal/models"
)

// Const for cache-samlingen (legg denne sammen med de andre konstantene i handlers.go)
const DashboardsCollection = "dashboards"

// GetDashboardCache prøver å hente et lagret dashboard fra Firestore
func (h *Handler) GetDashboardCache(ctx context.Context, id string) (*models.Dashboard, error) {
	doc, err := h.DB.Collection(DashboardsCollection).Doc(id).Get(ctx)
	if err != nil {
		return nil, err
	}
	var dash models.Dashboard
	err = doc.DataTo(&dash)
	return &dash, err
}

// SaveDashboardCache lagrer et nylig hentet dashboard i Firestore
func (h *Handler) SaveDashboardCache(ctx context.Context, id string, dash *models.Dashboard) error {
	_, err := h.DB.Collection(DashboardsCollection).Doc(id).Set(ctx, dash)
	return err
}

package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"assignment-2/internal/database"
)

func TestHandlePostNotification(t *testing.T) {
	db, err := database.GetFirebaseClient()
	if err != nil {
		t.Fatalf("Klarte ikke koble til Firestore for test: %v", err)
	}
	defer db.Close()
	h := &Handler{DB: db}

	tests := []struct {
		name           string
		payload        []byte
		expectedStatus int
	}{
		{
			name:           "Gyldig Webhook registrering",
			payload:        []byte(`{"url": "https://webhook.site/test", "country": "NO", "event": "INVOKE"}`),
			expectedStatus: http.StatusCreated,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/assignment-2/v1/notifications/", bytes.NewBuffer(tc.payload))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			h.HandlePostNotification(rr, req)

			if rr.Code != tc.expectedStatus {
				t.Errorf("Forventet %d, fikk %d", tc.expectedStatus, rr.Code)
			}
		})
	}
}

func TestHandleGetNotification(t *testing.T) {
	db, err := database.GetFirebaseClient()
	if err != nil {
		t.Fatalf("Klarte ikke koble til Firestore for test: %v", err)
	}
	defer db.Close()
	h := &Handler{DB: db}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /assignment-2/v1/notifications/{id}", h.HandleGetNotification)

	tests := []struct {
		name           string
		url            string
		expectedStatus int
	}{
		{
			name:           "Hent webhook med ID som ikke finnes",
			url:            "/assignment-2/v1/notifications/ugyldig-webhook-id-123",
			expectedStatus: http.StatusNotFound, // 404
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tc.url, nil)
			rr := httptest.NewRecorder()

			mux.ServeHTTP(rr, req)

			if rr.Code != tc.expectedStatus {
				t.Errorf("Forventet %d, fikk %d", tc.expectedStatus, rr.Code)
			}
		})
	}
}

func TestHandleGetAllNotifications(t *testing.T) {
	db, err := database.GetFirebaseClient()
	if err != nil {
		t.Fatalf("Klarte ikke koble til Firestore for test: %v", err)
	}
	defer db.Close()
	h := &Handler{DB: db}

	tests := []struct {
		name           string
		expectedStatus int
	}{
		{
			name:           "Hent alle registrerte webhooks",
			expectedStatus: http.StatusOK, // 200
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/assignment-2/v1/notifications/", nil)
			rr := httptest.NewRecorder()

			h.HandleGetAllNotifications(rr, req)

			if rr.Code != tc.expectedStatus {
				t.Errorf("Forventet %d, fikk %d", tc.expectedStatus, rr.Code)
			}
		})
	}
}

func TestHandleDeleteNotification(t *testing.T) {
	db, err := database.GetFirebaseClient()
	if err != nil {
		t.Fatalf("Klarte ikke koble til Firestore for test: %v", err)
	}
	defer db.Close()
	h := &Handler{DB: db}

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /assignment-2/v1/notifications/{id}", h.HandleDeleteNotification)

	tests := []struct {
		name           string
		url            string
		expectedStatus int
	}{
		{
			name:           "Slett en webhook (selv om ID kanskje ikke finnes)",
			url:            "/assignment-2/v1/notifications/test-id-for-webhook-sletting",
			expectedStatus: http.StatusNoContent, // 204 No Content forventes ved sletting
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("DELETE", tc.url, nil)
			rr := httptest.NewRecorder()

			mux.ServeHTTP(rr, req)

			if rr.Code != tc.expectedStatus {
				t.Errorf("Forventet %d, fikk %d", tc.expectedStatus, rr.Code)
			}
		})
	}
}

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

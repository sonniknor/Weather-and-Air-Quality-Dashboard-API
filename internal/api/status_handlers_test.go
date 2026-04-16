package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"assignment-2/internal/database"
)

func TestHandleGetStatus(t *testing.T) {
	// Koble til databasen!
	db, err := database.GetFirebaseClient()
	if err != nil {
		t.Fatalf("Klarte ikke koble til Firestore for test: %v", err)
	}
	defer db.Close()

	// Gi databasen til handleren
	h := &Handler{DB: db}

	// Table-driven test-caser
	tests := []struct {
		name           string
		method         string
		expectedStatus int
	}{
		{
			name:           "Vellykket status-sjekk",
			method:         "GET",
			expectedStatus: http.StatusOK, // Forventer 200 OK
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Lag forespørsel og recorder
			req := httptest.NewRequest(tc.method, "/assignment-2/v1/status/", nil)
			rr := httptest.NewRecorder()

			// Kjør funksjonen
			h.HandleGetStatus(rr, req)

			// Sjekk resultatet
			if rr.Code != tc.expectedStatus {
				t.Errorf("Forventet statuskode %d, men fikk %d", tc.expectedStatus, rr.Code)
			}
		})
	}
}

package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"assignment-2/internal/database"
)

func TestHandleGetDashboard(t *testing.T) {
	// 1. Koble til ekte database
	db, err := database.GetFirebaseClient()
	if err != nil {
		t.Fatalf("Klarte ikke koble til Firestore for test: %v", err)
	}
	defer db.Close()

	h := &Handler{DB: db}

	// 2. Siden koden din bruker r.PathValue("id") (Go 1.22+), MÅ vi sette opp en
	// falsk ruter (Mux) i testen for at Go skal skjønne hvordan den trekker ut ID-en fra URL-en.
	mux := http.NewServeMux()
	mux.HandleFunc("GET /assignment-2/v1/dashboards/{id}", h.HandleGetDashboard)

	// 3. Table-driven test-caser
	tests := []struct {
		name           string
		url            string
		expectedStatus int
	}{
		{
			name:           "Hent dashboard for registrering som ikke finnes",
			url:            "/assignment-2/v1/dashboards/denne-iden-finnes-garantert-ikke-123",
			expectedStatus: http.StatusNotFound, // Vi forventer 404 Not Found
		},
	}

	// 4. Kjør gjennom alle casene
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Lag en HTTP GET-forespørsel
			req := httptest.NewRequest("GET", tc.url, nil)

			// Recorderen fanger opp responsen fra serveren
			rr := httptest.NewRecorder()

			// Send forespørselen gjennom muxen (ruteren)
			mux.ServeHTTP(rr, req)

			// Sjekk at vi fikk riktig statuskode tilbake
			if rr.Code != tc.expectedStatus {
				t.Errorf("Test '%s' feilet: Forventet status %d, men fikk %d", tc.name, tc.expectedStatus, rr.Code)
			}
		})
	}
}

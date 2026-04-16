package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleGetStatus(t *testing.T) {
	// 1. Sett opp handleren (trenger ikke DB for status)
	h := &Handler{}

	// 2. Table-driven test-caser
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

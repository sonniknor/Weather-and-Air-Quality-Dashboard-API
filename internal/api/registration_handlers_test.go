package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"assignment-2/internal/database"
)

func TestHandlePostRegistration(t *testing.T) {
	// 1. Koble til ekte database
	db, err := database.GetFirebaseClient()
	if err != nil {
		t.Fatalf("Klarte ikke koble til Firestore for test: %v", err)
	}
	defer db.Close()

	h := &Handler{DB: db}

	// 2. Tabell med test-caser
	tests := []struct {
		name           string
		payload        []byte
		expectedStatus int
	}{
		{
			name:           "Gyldig registrering (Sverige)",
			payload:        []byte(`{"isoCode": "SE", "features": {"temperature": true}}`),
			expectedStatus: http.StatusCreated, // 201
		},
		{
			name:           "Ugyldig JSON",
			payload:        []byte(`{"isoCode": "SE"`), // Mangler klammeparantes
			expectedStatus: http.StatusBadRequest,      // 400
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/assignment-2/v1/registrations/", bytes.NewBuffer(tc.payload))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			h.HandlePostRegistration(rr, req)

			if rr.Code != tc.expectedStatus {
				t.Errorf("Test '%s' feilet: Forventet %d, fikk %d", tc.name, tc.expectedStatus, rr.Code)
			}
		})
	}
}

func TestHandleGetRegistration(t *testing.T) {
	db, _ := database.GetFirebaseClient()
	defer db.Close()
	h := &Handler{DB: db}

	// OPPTIL GO 1.22: Vi må bruke Mux for at r.PathValue("id") skal fungere!
	mux := http.NewServeMux()
	mux.HandleFunc("GET /assignment-2/v1/registrations/{id}", h.HandleGetRegistration)

	tests := []struct {
		name           string
		url            string
		expectedStatus int
	}{
		{
			name:           "Hent med ID som ikke finnes",
			url:            "/assignment-2/v1/registrations/ugyldig-id-som-ikke-finnes-123",
			expectedStatus: http.StatusNotFound, // 404
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tc.url, nil)
			rr := httptest.NewRecorder()

			// Vi sender forespørselen gjennom muxen i stedet for å kalle handleren direkte
			mux.ServeHTTP(rr, req)

			if rr.Code != tc.expectedStatus {
				t.Errorf("Forventet %d, fikk %d", tc.expectedStatus, rr.Code)
			}
		})
	}
}

func TestHandleGetAllRegistrations(t *testing.T) {
	db, _ := database.GetFirebaseClient()
	defer db.Close()
	h := &Handler{DB: db}

	tests := []struct {
		name           string
		expectedStatus int
	}{
		{
			name:           "Hent alle registreringer",
			expectedStatus: http.StatusOK, // Forventer 200 OK
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/assignment-2/v1/registrations/", nil)
			rr := httptest.NewRecorder()

			h.HandleGetAllRegistrations(rr, req)

			if rr.Code != tc.expectedStatus {
				t.Errorf("Forventet %d, fikk %d", tc.expectedStatus, rr.Code)
			}
		})
	}
}

func TestHandleDeleteRegistration(t *testing.T) {
	db, _ := database.GetFirebaseClient()
	defer db.Close()
	h := &Handler{DB: db}

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /assignment-2/v1/registrations/{id}", h.HandleDeleteRegistration)

	tests := []struct {
		name           string
		url            string
		expectedStatus int
	}{
		{
			name:           "Slett registrering (selv om ID kanskje ikke finnes)",
			url:            "/assignment-2/v1/registrations/test-id-for-sletting",
			expectedStatus: http.StatusNoContent, // 204 No Content er det vi forventer ved sletting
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

func TestHandlePutRegistration(t *testing.T) {
	db, err := database.GetFirebaseClient()
	if err != nil {
		t.Fatalf("Klarte ikke koble til Firestore for test: %v", err)
	}
	defer db.Close()
	h := &Handler{DB: db}

	// Vi trenger Mux fordi vi bruker {id} i URL-en
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /assignment-2/v1/registrations/{id}", h.HandlePutRegistration)

	tests := []struct {
		name           string
		url            string
		payload        []byte
		expectedStatus int
	}{
		{
			name:           "Oppdater en registrering vellykket",
			url:            "/assignment-2/v1/registrations/test-id-for-put-123",
			payload:        []byte(`{"isoCode": "DK", "features": {"temperature": false}}`),
			expectedStatus: http.StatusNoContent, // 204 No Content forventes ved suksess
		},
		{
			name:           "Ugyldig JSON format",
			url:            "/assignment-2/v1/registrations/test-id-for-put-123",
			payload:        []byte(`{"isoCode": "DK"`), // Mangler klammeparantes
			expectedStatus: http.StatusBadRequest,      // 400 Bad Request
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("PUT", tc.url, bytes.NewBuffer(tc.payload))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			mux.ServeHTTP(rr, req)

			if rr.Code != tc.expectedStatus {
				t.Errorf("Forventet %d, fikk %d", tc.expectedStatus, rr.Code)
			}
		})
	}
}

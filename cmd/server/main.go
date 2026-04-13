package main

import (
	"log"
	"net/http"
	"os"

	"assignment-2/internal/api"
	"assignment-2/internal/database"
)

func main() {
	// 1. Les port fra miljøvariabler (Viktig for Docker/OpenStack deployment)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// 2. START DATABASEN:
	// Vi kaller funksjonen vi lagde i firebaseinit.go
	client, errDb := database.GetFirebaseClient()
	if errDb != nil {
		log.Fatalf("Klarte ikke starte Firebase: %v", errDb) // Avslutter programmet hvis DB feiler
	}
	// defer sørger for at forbindelsen til databasen lukkes pent når serveren (main) skrus av.
	defer client.Close()

	// 3. SETT OPP HANDLER (Dependency Injection):
	// Vi gir databaseklienten vår til Handleren. Nå har alle rute-funksjonene tilgang til DB!
	h := &api.Handler{
		DB: client,
	}

	// 4. Sett opp ruting ved hjelp av standardbiblioteket
	mux := http.NewServeMux()

	// Registrations endpoints
	mux.HandleFunc("POST /assignment-2/v1/registrations/", h.HandlePostRegistration)
	mux.HandleFunc("GET /assignment-2/v1/registrations/{id}", h.HandleGetRegistration)
	mux.HandleFunc("GET /assignment-2/v1/registrations/", h.HandleGetAllRegistrations)
	mux.HandleFunc("PUT /assignment-2/v1/registrations/{id}", h.HandlePutRegistration)
	mux.HandleFunc("DELETE /assignment-2/v1/registrations/{id}", h.HandleDeleteRegistration)

	// Dashboards endpoint
	mux.HandleFunc("GET /assignment-2/v1/dashboards/{id}", h.HandleGetDashboard)

	// Notifications endpoints
	mux.HandleFunc("POST /assignment-2/v1/notifications/", h.HandlePostNotification)
	mux.HandleFunc("GET /assignment-2/v1/notifications/{id}", h.HandleGetNotification)
	mux.HandleFunc("GET /assignment-2/v1/notifications/", h.HandleGetAllNotifications)
	mux.HandleFunc("DELETE /assignment-2/v1/notifications/{id}", h.HandleDeleteNotification)

	// Status endpoint
	mux.HandleFunc("GET /assignment-2/v1/status/", handleGetStatus)

	log.Printf("Starter server på port %s", port)
	errSrv := http.ListenAndServe(":"+port, mux)
	if errSrv != nil {
		log.Fatalf("Kunne ikke starte server: %v", errSrv)
	}
}

// Notification representerer en registrert webhook
type Notification struct {
	ID      string `json:"id" firestore:"id"`
	URL     string `json:"url" firestore:"url"`         // URL-en vi skal sende data til
	Country string `json:"country" firestore:"country"` // ISO-koden til landet de vil overvåke
}

// Dummy handlers (Disse bør ligge i internal/api)

func handlePostNotification(w http.ResponseWriter, r *http.Request)    {}
func handleGetNotification(w http.ResponseWriter, r *http.Request)     {}
func handleGetAllNotifications(w http.ResponseWriter, r *http.Request) {}
func handleDeleteNotification(w http.ResponseWriter, r *http.Request)  {}
func handleGetStatus(w http.ResponseWriter, r *http.Request)           {}

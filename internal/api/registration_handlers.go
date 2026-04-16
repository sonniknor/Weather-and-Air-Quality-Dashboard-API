package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"assignment-2/internal/models"
	"assignment-2/internal/webhooks"
)

// HandlePostRegistration håndterer POST /envdash/v1/registrations/
func (h *Handler) HandlePostRegistration(w http.ResponseWriter, r *http.Request) {
	// frigjøre minne.
	defer r.Body.Close()

	var reg models.Registration

	// json.NewDecoder leser JSON-dataen fra forespørselen (r.Body) og prøver å
	// oversette det ("Decode") til Go-structen vår (reg).
	if err := json.NewDecoder(r.Body).Decode(&reg); err != nil {
		http.Error(w, "Ugyldig JSON-payload", http.StatusBadRequest)
		return
	}

	// Oppgaven krever at vi lagrer når dokumentet sist ble endret.
	reg.LastChange = time.Now().Format("20060102 15:04")

	ctx := r.Context()

	// h.DB.Collection().Add() legger til et nytt dokument i databasen.
	// Firestore vil automatisk generere en unik, tilfeldig ID for oss.
	ref, _, err := h.DB.Collection(RegistrationsCollection).Add(ctx, reg)
	if err != nil {
		log.Printf("Klarte ikke å lagre registrering i DB: %v", err)
		http.Error(w, "Feil ved lagring i database", http.StatusInternalServerError)
		return
	}

	// Vi lagrer den nye databasen-ID-en i structen vår, slik at vi kan sende den tilbake til brukeren.
	reg.ID = ref.ID

	go webhooks.TriggerLifecycleEvent(h.DB, reg.IsoCode, "REGISTER")

	// Forteller klienten som sendte forespørselen at de får JSON tilbake, og at alt gikk bra (201 Created).
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	// Gjør Go-map-en vår om til JSON og sender den ut i responskroppen (w).
	json.NewEncoder(w).Encode(map[string]string{
		"id": reg.ID,
	})
}

// HandleGetRegistration håndterer GET /envdash/v1/registrations/{id}
func (h *Handler) HandleGetRegistration(w http.ResponseWriter, r *http.Request) {
	// Trekker ut {id} fra URL-en. Dette fungerer innebygd i Go 1.22 og nyere.
	id := r.PathValue("id")
	ctx := r.Context()

	// Forsøker å hente det ene dokumentet som matcher ID-en.
	doc, err := h.DB.Collection(RegistrationsCollection).Doc(id).Get(ctx)
	if err != nil {
		log.Printf("Feil ved henting av dokument %s: %v", id, err)
		http.Error(w, "Registrering ikke funnet", http.StatusNotFound)
		return
	}

	var reg models.Registration
	// DataTo kopierer dataene fra Firestore-dokumentet over i Go-structen vår.
	if err := doc.DataTo(&reg); err != nil {
		log.Printf("Feil ved parsing av data: %v", err)
		http.Error(w, "Klarte ikke å lese data", http.StatusInternalServerError)
		return
	}

	// Firestore lagrer vanligvis ikke ID-en *inne* i selve dokumentet,
	// så vi må sette den manuelt basert på referansen for at den skal bli med i JSON-responsen.
	reg.ID = doc.Ref.ID

	// Sender structen tilbake til brukeren som JSON.
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(reg)
}

// HandleGetAllRegistrations håndterer GET /assignment-2/v1/registrations/
func (h *Handler) HandleGetAllRegistrations(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Vi henter alle dokumentene i "registrations"-samlingen
	iter := h.DB.Collection(RegistrationsCollection).Documents(ctx)
	defer iter.Stop()

	var results []models.Registration

	for {
		doc, err := iter.Next()
		// iterator.Done betyr at vi har gått gjennom alle dokumentene
		if err != nil {
			if err.Error() == "iterator is done" || err.Error() == "no more items in iterator" {
				break // Vi må bruke string-sjekk her siden cloud.google.com/go/firestore bytter internt på feilmeldingen av og til
			}
			// Fallback-sjekk for den korrekte måten i Go: (krever import av "google.golang.org/api/iterator")
			// if errors.Is(err, iterator.Done) { break }

			log.Printf("Feil ved henting av dokumenter: %v", err)
			http.Error(w, "Feil ved uthenting av data", http.StatusInternalServerError)
			return
		}

		var reg models.Registration
		if err := doc.DataTo(&reg); err != nil {
			log.Printf("Klarte ikke parse dokument: %v", err)
			continue // Hopper over ødelagte dokumenter i stedet for å krasje alt
		}

		reg.ID = doc.Ref.ID
		results = append(results, reg)
	}

	// Hvis det er tomt, returner en tom liste i stedet for 'null'
	if results == nil {
		results = []models.Registration{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

// HandlePutRegistration håndterer PUT /assignment-2/v1/registrations/{id}
func (h *Handler) HandlePutRegistration(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ctx := r.Context()
	defer r.Body.Close()

	var reg models.Registration
	if err := json.NewDecoder(r.Body).Decode(&reg); err != nil {
		http.Error(w, "Ugyldig JSON-payload", http.StatusBadRequest)
		return
	}

	// Oppdaterer tidspunkt for endring
	reg.LastChange = time.Now().Format("20060102 15:04")

	// I Firestore overskriver Set() hele dokumentet hvis det finnes.
	// Oppgaven din sier vanligvis ingenting om at PUT skal returnere en feil hvis den *ikke* finnes,
	// men standard oppførsel for REST APIer med PUT er å erstatte ressursen på den gitte ID-en.
	_, err := h.DB.Collection(RegistrationsCollection).Doc(id).Set(ctx, reg)
	if err != nil {
		log.Printf("Feil ved oppdatering av dokument %s: %v", id, err)
		http.Error(w, "Klarte ikke oppdatere registreringen", http.StatusInternalServerError)
		return
	}

	go webhooks.TriggerLifecycleEvent(h.DB, reg.IsoCode, "CHANGE")

	w.WriteHeader(http.StatusNoContent) // 204 betyr at det gikk bra, men vi returnerer ingen kropp
}

// HandleDeleteRegistration håndterer DELETE /assignment-2/v1/registrations/{id}
func (h *Handler) HandleDeleteRegistration(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ctx := r.Context()

	doc, err := h.DB.Collection(RegistrationsCollection).Doc(id).Get(ctx)
	if err != nil {
		http.Error(w, "Finner ikke registreringen", http.StatusNotFound)
		return
	}
	var deletedReg models.Registration
	doc.DataTo(&deletedReg)

	// Sletter dokumentet fra databasen
	_, err = h.DB.Collection(RegistrationsCollection).Doc(id).Delete(ctx)
	if err != nil {
		log.Printf("Feil ved sletting av dokument %s: %v", id, err)
		http.Error(w, "Klarte ikke slette registreringen", http.StatusInternalServerError)
		return
	}

	go webhooks.TriggerLifecycleEvent(h.DB, deletedReg.IsoCode, "DELETE")

	log.Printf("Slettet registrering: %s", id)
	w.WriteHeader(http.StatusNoContent) // 204 No Content er standard for vellykket DELETE
}

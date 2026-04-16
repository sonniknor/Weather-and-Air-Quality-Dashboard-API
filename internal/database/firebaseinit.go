package database

import (
	"context"
	"log"
	"os"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"google.golang.org/api/option"
)

// ctx (Context) brukes i Go for å håndtere tidsavbrudd (timeouts) og kanselleringer av funksjoner.
// Siden databasekall kan ta tid, krever Firebase at vi sender med en context.
var ctx context.Context

// GetFirebaseContext returnerer en standard context (Background) hvis den ikke allerede eksisterer.
func GetFirebaseContext() context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return ctx
}

// GetFirebaseClient setter opp forbindelsen til Firestore og returnerer klienten.
func GetFirebaseClient() (*firestore.Client, error) {
	ctx = GetFirebaseContext()

	var sa option.ClientOption

	// FINN CREDENTIALS:
	// Henter det som ligger i miljøvariabelen
	credData := os.Getenv("FIREBASE_CREDENTIALS")

	if credData != "" {
		sa = option.WithCredentialsJSON([]byte(credData))
	} else {
		// Sjekker om filen ligger i rotmappen (Når du kjører main.go)
		if _, err := os.Stat("./service-account.json"); err == nil {
			sa = option.WithCredentialsFile("./service-account.json")
		} else {
			// Kjører test og credentials ligger to mapper opp
			sa = option.WithCredentialsFile("../../service-account.json")
		}
	}

	app, err := firebase.NewApp(ctx, nil, sa)
	if err != nil {
		log.Printf("Feil ved initialisering av Firebase App: %v", err)
		return nil, err
	}

	// OPPRETT FIRESTORE-KLIENT:
	// Vi ber Firebase om å gi oss en spesifikk klient for Firestore-databasen.
	client, err := app.Firestore(ctx)
	if err != nil {
		log.Printf("Feil ved tilkobling til Firestore: %v", err)
		return nil, err
	}

	// Hvis alt gikk bra, returnerer vi klienten.
	return client, nil
}

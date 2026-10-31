package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/server"
	"github.com/cfung89/stmate/internal/stmapi"
)

const PURGE_INTERVAL = 15 * time.Minute

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if err := os.MkdirAll("db", 0755); err != nil {
		return err
	}

	// Start DB stores
	user_store, userErr := db.NewUserStore("db/users.json")
	if userErr != nil {
		return userErr
	}

	session_store, sessionErr := db.NewSessionStore("db/sessions.json")
	if sessionErr != nil {
		return sessionErr
	}

	// Start Session janitor
	ctx := context.Background()
	ctxWithCancel, cancel := context.WithCancel(ctx)
	defer cancel()
	session_store.StartJanitor(ctxWithCancel, PURGE_INTERVAL)

	var arrivals *server.ArrivalData
	fixturePath := os.Getenv("STMATE_ARRIVALS_FIXTURE")
	fixedNow := os.Getenv("STMATE_ARRIVALS_NOW")
	if fixedNow != "" && fixturePath == "" {
		return fmt.Errorf("STMATE_ARRIVALS_NOW requires STMATE_ARRIVALS_FIXTURE")
	}

	if fixturePath != "" {
		log.Printf("Detected STMATE_ARRIVALS_FIXTURE: %s", fixturePath)
		if fixedNow == "" {
			return fmt.Errorf("development arrivals require STMATE_ARRIVALS_NOW")
		}
		now, err := time.Parse(time.RFC3339, fixedNow)
		if err != nil {
			return err
		}

		directory, err := os.MkdirTemp("", "stmate-arrivals-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(directory)

		arrivals, err = loadDevelopmentArrivals(fixturePath, directory)
		if err != nil {
			return err
		}
		log.Printf("STMATE_ARRIVALS_FIXTURE: %s", fixturePath)
		arrivals.Now = func() time.Time { return now }
		log.Printf("DEVELOPMENT arrivals: file=%s clock=%s", fixturePath, fixedNow)
	} else {
		log.Print("Arrivals unavailable: live STM dependencies are not configured")
	}

	// Start server
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           server.NewWithMetroStatus(user_store, session_store, stmapi.GetMetroLineStatuses, arrivals),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("STMate server listening on %s", srv.Addr)
	return srv.ListenAndServe()
}

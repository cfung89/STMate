package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/server"
)

const PURGE_INTERVAL = 15 * time.Minute

func main() {
	if err := os.MkdirAll("db", 0755); err != nil {
		log.Fatal(err)
	}

	// Start DB stores
	user_store, userErr := db.NewUserStore("db/users.json")
	if userErr != nil {
		log.Fatal(userErr)
	}

	session_store, sessionErr := db.NewSessionStore("db/sessions.json")
	if sessionErr != nil {
		log.Fatal(sessionErr)
	}

	// Start Session janitor
	ctx := context.Background()
	ctxWithCancel, cancel := context.WithCancel(ctx)
	defer cancel()
	session_store.StartJanitor(ctxWithCancel, PURGE_INTERVAL)

	// Start server
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           server.New(user_store, session_store),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("STMate server listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}

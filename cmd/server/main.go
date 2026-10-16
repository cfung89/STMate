package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/server"
)

func main() {
	if err := os.MkdirAll("db", 0755); err != nil {
		log.Fatal(err)
	}
	users, err := db.NewUserStore("db/users.json")
	if err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           server.New(users),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("STMate server listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}

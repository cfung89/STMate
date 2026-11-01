package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/server"
	"github.com/cfung89/stmate/internal/stmapi"
	"github.com/cfung89/stmate/internal/utils"
)

const PURGE_INTERVAL = 15 * time.Minute

const DB_DIR = "db"

func main() {
	testPtr := flag.Bool("test", false, "Run server with test data.")
	flag.Parse()

	if err := run(*testPtr); err != nil {
		log.Fatal(err)
	}
}

func run(isTestMode bool) error {
	if err := os.MkdirAll("db", 0755); err != nil {
		return err
	}

	// Start User store DB
	user_store, err := db.NewUserStore(fmt.Sprintf("%s/users.json", DB_DIR))
	if err != nil {
		return err
	}

	// Start Session store DB
	session_store, err := db.NewSessionStore(fmt.Sprintf("%s/sessions.json", DB_DIR))
	if err != nil {
		return err
	}

	// Start session janitor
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
		Addr:              fmt.Sprintf(":%d", utils.PORT),
		Handler:           server.NewWithMetroStatus(user_store, session_store, stmapi.GetMetroLineStatuses, arrivals),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("STMate server listening on port %d", utils.PORT)
	return srv.ListenAndServe()
}

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/server"
	"github.com/cfung89/stmate/internal/stm"
	"github.com/cfung89/stmate/internal/utils"
)

const (
	DB_DIR         = "db"
	PURGE_INTERVAL = 15 * time.Minute
)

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
	var userPath string
	if isTestMode {
		userPath = filepath.Join(DB_DIR, "users_test.json")
	} else {
		userPath = filepath.Join(DB_DIR, "users.json")
	}
	userStore, err := db.NewUserStore(userPath)
	if err != nil {
		return err
	}

	// Start Session store DB
	var sessionPath string
	if isTestMode {
		sessionPath = filepath.Join(DB_DIR, "sessions_test.json")
	} else {
		sessionPath = filepath.Join(DB_DIR, "sessions.json")
	}
	sessionStore, err := db.NewSessionStore(sessionPath)
	if err != nil {
		return err
	}

	// Start session janitor
	ctx := context.Background()
	ctxWithCancel, cancel := context.WithCancel(ctx)
	defer cancel()
	sessionStore.StartJanitor(ctxWithCancel, PURGE_INTERVAL)

	// Get Schedule from DB
	schedule, err := stm.GetSchedule(fmt.Sprintf("%s/schedule.json", DB_DIR))
	if err != nil {
		return err
	}

	// Get AccessibilityMap from DB
	accessibility, err := stm.GetAccessibilityMap(fmt.Sprintf("%s/accessibility.json", DB_DIR))
	if err != nil {
		return err
	}

	// Create server handler
	serverData := &server.ServerData{
		UserStore:         userStore,
		SessionStore:      sessionStore,
		MetroStatusReader: stm.GetMetroLineStatuses,
		Accessibility:     accessibility,
		Schedule:          schedule,
	}
	handler := serverData.NewServer()

	// Start server
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", utils.PORT),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("STMate server listening on port %d", utils.PORT)
	return srv.ListenAndServe()
}

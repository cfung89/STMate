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
	timeStrPtr := flag.String("time", "", "Mock time for testing in HH:MM format (e.g., 08:30)")
	flag.Parse()

	if err := run(*testPtr, *timeStrPtr); err != nil {
		log.Fatal(err)
	}
}

func run(isTestMode bool, mockTimeStr string) error {
	// Load environment variables into memory (API key)
	if err := utils.LoadEnv(".env"); err != nil {
		return err
	}

	// Create `db` directory if it doesn't exist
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

	// Start Incident store DB
	var incidentPath string
	if isTestMode {
		incidentPath = filepath.Join(DB_DIR, "incidents_test.json")
	} else {
		incidentPath = filepath.Join(DB_DIR, "incidents.json")
	}
	incidentStore, err := db.NewIncidentStore(incidentPath)
	if err != nil {
		return err
	}

	// Start Route store DB
	var routePath string
	if isTestMode {
		routePath = filepath.Join(DB_DIR, "routes_test.json")
	} else {
		routePath = filepath.Join(DB_DIR, "routes.json")
	}
	routeStore, err := db.NewRouteStore(routePath)
	if err != nil {
		return err
	}

	// Get Schedule from DB
	schedule, err := stm.GetSchedule(filepath.Join(DB_DIR, "schedule.json"))
	if err != nil {
		return err
	}

	// Get AccessibilityMap from DB
	accessibility, err := stm.GetAccessibilityMap(filepath.Join(DB_DIR, "accessibility.json"))
	if err != nil {
		return err
	}

	// Configure the mock time function if provided
	var now func() time.Time
	if isTestMode && mockTimeStr != "" {
		parsedTime, err := time.Parse("15:04", mockTimeStr)
		if err != nil {
			return fmt.Errorf("Invalid time format, expected HH:MM: %w", err)
		}
		now = func() time.Time {
			t := time.Now() // TODO: Set actual mock time
			return time.Date(t.Year(), t.Month(), t.Day(), parsedTime.Hour(), parsedTime.Minute(), 0, 0, t.Location())
		}
	} else {
		now = time.Now
	}

	// Create server handler
	serverData := &server.ServerData{
		UserStore:         userStore,
		SessionStore:      sessionStore,
		IncidentStore:     incidentStore,
		RouteStore:        routeStore,
		MetroStatusReader: stm.GetMetroLineStatuses,
		Accessibility:     accessibility,
		Schedule:          schedule,
		Now:               now,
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

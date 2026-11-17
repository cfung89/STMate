package sprintb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"reflect"
	"time"

	"github.com/cfung89/stmate/internal/auth"
	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
	"github.com/cucumber/godog"
)

type deleteTestContext struct {
	account  *testContext
	users    map[string]model.User
	sessions []model.Session
}

func InitializeDeleteUserAccountScenario(scenario *godog.ScenarioContext) {
	tc := &deleteTestContext{account: &testContext{}}
	scenario.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		return ctx, tc.account.setup()
	})
	scenario.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		tc.account.stop()
		return ctx, nil
	})
	scenario.Step(`^the following users exist in the STMate system:$`, tc.registeredUsersExist)
	scenario.Step(`^user (.*) is logged in to STMate$`, tc.userIsLoggedIn)
	scenario.Step(`^user is not logged in to STMate$`, tc.account.userIsNotLoggedIn)
	scenario.Step(`^user attempts to delete their account$`, tc.attemptDeleteAccount)
	scenario.Step(`^user confirms (.*) in the delete confirmation dialogue$`, tc.deleteAccount)
	scenario.Step(`^the system succeeds with the message (.*)$`, tc.account.systemSucceedsWithMessage)
	scenario.Step(`^the error "?(.*?)"? shall be raised$`, tc.errorShallBeRaised)
	scenario.Step(`^the user account is successfully deleted$`, func() error { return tc.checkState(true) })
	scenario.Step(`^the user account is not deleted$`, func() error { return tc.checkState(false) })
}

func (tc *deleteTestContext) registeredUsersExist(table *godog.Table) error {
	if err := tc.account.registeredUsersExist(table); err != nil {
		return err
	}
	tc.users = make(map[string]model.User)
	tc.sessions = nil
	for name, record := range tc.account.users {
		user, ok := tc.account.userStore.GetByEmail(record.Email)
		if !ok {
			return fmt.Errorf("registered user %q not found", record.Email)
		}
		tc.users[name] = user
		session, err := auth.NewSession(user.ID, time.Hour)
		if err != nil {
			return err
		}
		if err := tc.account.sessionStore.Add(session); err != nil {
			return err
		}
		tc.sessions = append(tc.sessions, session)
	}
	return nil
}

func (tc *deleteTestContext) userIsLoggedIn(name string) error {
	if err := tc.account.userIsLoggedIn(name); err != nil {
		return err
	}
	session, ok := tc.account.sessionStore.GetByToken(model.Token(tc.account.token))
	if !ok {
		return fmt.Errorf("login session not found")
	}
	tc.sessions = append(tc.sessions, session)
	return nil
}

func (tc *deleteTestContext) attemptDeleteAccount() error {
	// Authenticated requests wait for the confirmation choice.
	if tc.account.token != "" {
		return nil
	}
	return tc.deleteAccount("")
}

func (tc *deleteTestContext) deleteAccount(choice string) error {
	body, err := json.Marshal(map[string]string{"choice": choice})
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodDelete, tc.account.server.URL+"/account", bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if tc.account.token != "" {
		req.Header.Set("Authorization", "Bearer "+tc.account.token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	response, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	tc.account.statusCode = resp.StatusCode
	tc.account.contentType = resp.Header.Get("Content-Type")
	tc.account.response = string(response)
	return nil
}

func (tc *deleteTestContext) errorShallBeRaised(message string) error {
	expected := http.StatusBadRequest
	if tc.account.token == "" {
		expected = http.StatusUnauthorized
	}
	if tc.account.statusCode != expected {
		return fmt.Errorf("expected status %d, got %d: %s", expected, tc.account.statusCode, tc.account.response)
	}
	if err := tc.account.errorShallBeRaised(message); err != nil {
		return err
	}
	return tc.checkState(false)
}

func (tc *deleteTestContext) checkState(deleted bool) error {
	users, err := db.NewUserStore(filepath.Join(tc.account.tempDir, "users.json"))
	if err != nil {
		return err
	}
	sessions, err := db.NewSessionStore(filepath.Join(tc.account.tempDir, "sessions.json"))
	if err != nil {
		return err
	}
	target := tc.users[tc.account.currentUser.Username]
	for _, user := range tc.users {
		wantExists := !(deleted && user.ID == target.ID)
		for _, store := range []*db.UserStore{tc.account.userStore, users} {
			got, exists := store.GetByID(user.ID)
			if exists != wantExists || (exists && !reflect.DeepEqual(got, user)) {
				return fmt.Errorf("unexpected account state for %q: exists=%t, want=%t", user.Email, exists, wantExists)
			}
		}
	}
	for _, session := range tc.sessions {
		wantExists := !(deleted && session.UserID == target.ID)
		for _, store := range []*db.SessionStore{tc.account.sessionStore, sessions} {
			got, exists := store.GetByToken(session.Token)
			if exists != wantExists || (exists && (got.UserID != session.UserID || !got.ExpiresAt.Equal(session.ExpiresAt))) {
				return fmt.Errorf("unexpected session state for user %s: exists=%t, want=%t", session.UserID, exists, wantExists)
			}
		}
	}
	return nil
}

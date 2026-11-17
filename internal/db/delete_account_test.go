package db

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/cfung89/stmate/internal/model"
	"github.com/google/uuid"
)

func TestDeleteAccountPersistence(t *testing.T) {
	for _, name := range []string{"success", "save failure"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "users.json")
			store, err := NewUserStore(path)
			if err != nil {
				t.Fatal(err)
			}
			user := model.NewUser("User", "user@example.com", "hash")
			user.Favourites = []uuid.UUID{uuid.New()}
			other := model.NewUser("Other", "other@example.com", "hash")
			for _, account := range []model.User{*user, *other} {
				if err := store.Add(account); err != nil {
					t.Fatal(err)
				}
			}
			failSave := name == "save failure"
			if failSave {
				// The existing JSON file cannot be used as a directory.
				store.filePath = filepath.Join(path, "blocked.json")
			}
			if err := store.DeleteAccount(user.ID); (err != nil) != failSave {
				t.Fatalf("expected save failure=%t, got %v", failSave, err)
			}
			reloaded, err := NewUserStore(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, saved := range []*UserStore{store, reloaded} {
				got, exists := saved.GetByID(user.ID)
				if exists != failSave || (exists && !reflect.DeepEqual(got, *user)) {
					t.Fatal("unexpected deleted account state")
				}
				got, exists = saved.GetByID(other.ID)
				if !exists || !reflect.DeepEqual(got, *other) {
					t.Fatal("deletion changed another account")
				}
			}
		})
	}
}

func TestRevokeUserSessionsPersistence(t *testing.T) {
	for _, name := range []string{"success", "save failure"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "sessions.json")
			store, err := NewSessionStore(path)
			if err != nil {
				t.Fatal(err)
			}
			userID := uuid.New()
			sessions := []model.Session{
				{Token: "first", UserID: userID},
				{Token: "second", UserID: userID},
				{Token: "other", UserID: uuid.New()},
			}
			for _, session := range sessions {
				if err := store.Add(session); err != nil {
					t.Fatal(err)
				}
			}
			failSave := name == "save failure"
			if failSave {
				store.filePath = filepath.Join(path, "blocked.json")
			}
			if err := store.RevokeUserSessions(userID); (err != nil) != failSave {
				t.Fatalf("expected save failure=%t, got %v", failSave, err)
			}
			reloaded, err := NewSessionStore(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, saved := range []*SessionStore{store, reloaded} {
				for _, session := range sessions {
					wantExists := failSave || session.UserID != userID
					got, exists := saved.GetByToken(session.Token)
					if exists != wantExists || (exists && !reflect.DeepEqual(got, session)) {
						t.Fatalf("unexpected session state for %q", session.Token)
					}
				}
			}
		})
	}
}

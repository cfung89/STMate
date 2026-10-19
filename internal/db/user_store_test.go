package db

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/cfung89/stmate/internal/model"
	"github.com/google/uuid"
)

func TestNewUserStore(t *testing.T) {
	t.Run("missing file produces a usable store", func(t *testing.T) {
		users, err := NewUserStore(filepath.Join(t.TempDir(), "users.json"))
		if err != nil {
			t.Fatal(err)
		}
		if len(users.users) != 0 {
			t.Fatal("Expected an empty user store")
		}
		if err := users.Add(*CreateDefaultUser()); err != nil {
			t.Fatalf("Could not add a user to the new store: %v", err)
		}
	})

	// Generic file/JSON cases are covered in db_test.go; check error propagation here.
	t.Run("invalid file returns an error", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "users.json")
		if err := os.WriteFile(path, []byte(`{`), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := NewUserStore(path); err == nil {
			t.Error("Expected an error loading invalid user storage")
		}
	})
}

func TestUserStoreAddAndLookup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "users.json")
	users, err := NewUserStore(path)
	if err != nil {
		t.Fatal(err)
	}

	first := *CreateDefaultUser()
	second := *CreateDefaultUser()
	second.Email = "another@example.com"
	for _, user := range []model.User{first, second} {
		if err := users.Add(user); err != nil {
			t.Fatalf("Users with the same name and different emails should be allowed: %v", err)
		}
		got, ok := users.GetByID(user.ID)
		if !ok || !reflect.DeepEqual(got, user) {
			t.Error("Added user could not be retrieved by ID")
		}
		got, ok = users.GetByEmail(strings.ToUpper(user.Email))
		if !ok || !reflect.DeepEqual(got, user) {
			t.Error("Added user could not be retrieved by case-insensitive email")
		}
	}

	if got, ok := users.GetByID(uuid.New()); ok || !reflect.DeepEqual(got, model.User{}) {
		t.Error("Missing ID should return a zero user and false")
	}
	if got, ok := users.GetByEmail("missing@example.com"); ok || !reflect.DeepEqual(got, model.User{}) {
		t.Error("Missing email should return a zero user and false")
	}

	reopened, err := NewUserStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(reopened.users) != 2 || !reflect.DeepEqual(reopened.users, users.users) {
		t.Error("Reopening storage did not preserve both accounts")
	}
}

func TestUserStoreRejectsDuplicates(t *testing.T) {
	for _, kind := range []string{"UUID", "email", "email case"} {
		t.Run(kind, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "users.json")
			users, err := NewUserStore(path)
			if err != nil {
				t.Fatal(err)
			}
			original := *CreateDefaultUser()
			if err := users.Add(original); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			candidate := *CreateDefaultUser()
			candidate.Name = "Attempted replacement"
			candidate.PasswordHash = "different-test-hash"
			switch kind {
			case "UUID":
				candidate.ID = original.ID
				candidate.Email = "different@example.com"
			case "email case":
				candidate.Email = strings.ToUpper(original.Email)
			}

			err = users.Add(candidate)
			if kind == "UUID" {
				if err == nil || err.Error() != "User already exists." {
					t.Fatalf("Expected duplicate UUID error, got %v", err)
				}
			} else if !errors.Is(err, ErrEmailExists) {
				t.Fatalf("Expected ErrEmailExists, got %v", err)
			}

			got, ok := users.GetByID(original.ID)
			if len(users.users) != 1 || !ok || !reflect.DeepEqual(got, original) {
				t.Error("Rejected addition added or replaced a user in memory")
			}
			if candidate.ID != original.ID {
				if _, ok := users.GetByID(candidate.ID); ok {
					t.Error("Rejected user remains accessible by ID")
				}
			} else if _, ok := users.GetByEmail(candidate.Email); ok {
				t.Error("Rejected email remains accessible")
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Error("Rejected addition changed persisted data")
			}
		})
	}
}

func TestUserStoreSaveFailureRollback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "users.json")
	users, err := NewUserStore(path)
	if err != nil {
		t.Fatal(err)
	}
	original := *CreateDefaultUser()
	if err := users.Add(original); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	// A directory blocks the temporary write without relying on file permissions.
	if err := os.Mkdir(path+".tmp", 0700); err != nil {
		t.Fatal(err)
	}
	candidate := *CreateDefaultUser()
	candidate.Email = "new@example.com"
	if err := users.Add(candidate); err == nil {
		t.Fatal("Expected a save error")
	}

	if _, ok := users.GetByEmail(candidate.Email); ok {
		t.Error("Failed save left the new account in memory")
	}
	got, ok := users.GetByID(original.ID)
	if len(users.users) != 1 || !ok || !reflect.DeepEqual(got, original) {
		t.Error("Failed save changed the original account")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Error("Failed save changed persisted users")
	}
}

func TestUserStoreConcurrentAdd(t *testing.T) {
	for _, sameEmail := range []bool{true, false} {
		t.Run(fmt.Sprintf("same email %t", sameEmail), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "users.json")
			users, err := NewUserStore(path)
			if err != nil {
				t.Fatal(err)
			}

			const count = 8
			candidates := make([]model.User, count)
			results := make(chan error, count)
			start := make(chan struct{})
			var wg sync.WaitGroup
			for i := range candidates {
				candidates[i] = *CreateDefaultUser()
				if !sameEmail {
					candidates[i].Email = fmt.Sprintf("user%d@example.com", i)
				} else if i%2 == 0 {
					candidates[i].Email = strings.ToUpper(candidates[i].Email)
				}

				wg.Add(1)
				go func(user model.User) {
					defer wg.Done()
					<-start
					users.GetByEmail(user.Email)
					results <- users.Add(user)
					users.GetByID(user.ID)
				}(candidates[i])
			}
			close(start)
			wg.Wait()
			close(results)

			successes := 0
			for err := range results {
				if err == nil {
					successes++
				} else if !sameEmail || !errors.Is(err, ErrEmailExists) {
					t.Errorf("Unexpected concurrent Add error: %v", err)
				}
			}
			want := count
			if sameEmail {
				want = 1
			}
			if successes != want || len(users.users) != want {
				t.Fatalf("Expected %d additions and stored users, got %d additions and %d users", want, successes, len(users.users))
			}
			for _, user := range candidates {
				got, ok := users.GetByID(user.ID)
				if sameEmail && !ok {
					continue
				}
				if !ok || !reflect.DeepEqual(got, user) {
					t.Error("Concurrent addition lost or changed a user")
				}
			}

			reopened, err := NewUserStore(path)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(reopened.users, users.users) {
				t.Error("Concurrent additions were not all persisted")
			}
		})
	}
}

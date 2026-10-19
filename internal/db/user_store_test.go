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

func newTestUserStore(t *testing.T) (*UserStore, string) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "users.json")
	store, err := NewUserStore(path)
	if err != nil {
		t.Fatal(err)
	}

	return store, path
}

func assertStoredUsers(t *testing.T, store *UserStore, path string, want map[uuid.UUID]model.User) {
	t.Helper()

	reopened, err := NewUserStore(path)
	if err != nil {
		t.Fatalf("Reopen user store: %v", err)
	}

	for _, current := range []*UserStore{store, reopened} {
		if !reflect.DeepEqual(current.users, want) {
			t.Fatal("User store contents differ from the expected accounts")
		}

		for id, expected := range want {
			byID, ok := current.GetByID(id)
			if !ok || !reflect.DeepEqual(byID, expected) {
				t.Errorf("User %s was not preserved by ID", id)
			}

			byEmail, ok := current.GetByEmail(strings.ToUpper(expected.Email))
			if !ok || !reflect.DeepEqual(byEmail, expected) {
				t.Errorf("User %s was not preserved by case-insensitive email lookup", id)
			}
		}
	}
}

// Goal: Initialize a usable user store and report storage-loading failures.
// Inputs: Missing or empty storage, invalid user JSON, and a directory used as a file.
// Assertion Expected: Empty stores accept and persist users; invalid storage returns an error.
func TestNewUserStore(t *testing.T) {

	// Generic JSON parsing is covered in db_test.go. These cases verify that
	// initialization produces a usable user map, not just a successful read.
	for _, initial := range []string{"missing", "", " \n\t", "null", "{}"} {
		t.Run(fmt.Sprintf("initial %q", initial), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "users.json")
			if initial != "missing" {
				if err := os.WriteFile(path, []byte(initial), 0600); err != nil {
					t.Fatal(err)
				}
			}

			store, err := NewUserStore(path)
			if err != nil {
				t.Fatal(err)
			}
			if store.users == nil || len(store.users) != 0 {
				t.Fatal("Expected an initialized empty user map")
			}

			user := *CreateDefaultUser()
			if err := store.Add(user); err != nil {
				t.Fatalf("Add to initialized store: %v", err)
			}

			assertStoredUsers(t, store, path, map[uuid.UUID]model.User{user.ID: user})
		})
	}

	for _, content := range []string{`{`, `[]`, `{"not-a-uuid":{}}`} {
		t.Run("reject "+content, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "users.json")
			if err := os.WriteFile(path, []byte(content), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := NewUserStore(path); err == nil {
				t.Error("Invalid user storage did not produce an initialization error")
			}
		})
	}

	t.Run("read failure", func(t *testing.T) {
		if _, err := NewUserStore(t.TempDir()); err == nil {
			t.Error("Reading a directory as a user store must fail")
		}
	})
}

// Goal: Add users and retrieve them without requiring unique names.
// Inputs: Two users with the same name and different emails, plus missing lookup keys.
// Assertion Expected: Both users persist and reload; missing lookups return a zero user and false.
func TestUserStoreAddAndLookup(t *testing.T) {
	store, path := newTestUserStore(t)

	first := *CreateDefaultUser()
	second := *CreateDefaultUser()
	second.Email = "another@example.com"

	for _, user := range []model.User{first, second} {
		if err := store.Add(user); err != nil {
			t.Fatalf("Add user with duplicate name and distinct email: %v", err)
		}
	}

	if got, ok := store.GetByID(uuid.New()); ok || !reflect.DeepEqual(got, model.User{}) {
		t.Error("Missing ID must return the zero user and false")
	}
	if got, ok := store.GetByEmail("missing@example.com"); ok || !reflect.DeepEqual(got, model.User{}) {
		t.Error("Missing email must return the zero user and false")
	}

	assertStoredUsers(t, store, path, map[uuid.UUID]model.User{first.ID: first, second.ID: second})
	if _, err := os.Stat(path + ".tmp"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Successful save left a temporary file: %v", err)
	}
}

// Goal: Reject duplicate identities without replacing an existing account.
// Inputs: An existing user and candidates sharing its UUID or email, including different email casing.
// Assertion Expected: The correct error is returned and existing users remain unchanged in memory and on disk.
func TestUserStoreRejectsDuplicates(t *testing.T) {
	for _, kind := range []string{"UUID", "email", "email case"} {
		t.Run(kind, func(t *testing.T) {
			store, path := newTestUserStore(t)
			original := *CreateDefaultUser()
			if err := store.Add(original); err != nil {
				t.Fatal(err)
			}

			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			candidate := *CreateDefaultUser()
			candidate.Name = "Attempted replacement"
			candidate.PasswordHash = "different-opaque-hash"
			switch kind {
			case "UUID":
				candidate.ID = original.ID
				candidate.Email = "different@example.com"
			case "email case":
				candidate.Email = strings.ToUpper(original.Email)
			}

			err = store.Add(candidate)
			if kind == "UUID" {
				if err == nil || err.Error() != "User already exists." {
					t.Fatalf("Expected duplicate UUID error; got %v", err)
				}
			} else if !errors.Is(err, ErrEmailExists) {
				t.Fatalf("Expected ErrEmailExists; got %v", err)
			}

			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Error("Rejected addition changed persisted data")
			}

			assertStoredUsers(t, store, path, map[uuid.UUID]model.User{original.ID: original})
		})
	}
}

// Goal: Roll back an addition when saving the user store fails.
// Inputs: An existing account and directories that force temporary-file write or final-rename failures.
// Assertion Expected: The new user is absent and the original account and persisted data are preserved.
func TestUserStoreSaveFailureRollback(t *testing.T) {
	for _, kind := range []string{"write", "rename"} {
		t.Run(kind, func(t *testing.T) {
			store, path := newTestUserStore(t)
			original := *CreateDefaultUser()
			if err := store.Add(original); err != nil {
				t.Fatal(err)
			}

			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			backup := path + ".saved"
			if kind == "write" {
				// A directory at the temporary-file path fails even as root.
				if err := os.Mkdir(path+".tmp", 0700); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := os.Rename(path, backup); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(path, 0700); err != nil {
					t.Fatal(err)
				}
			}

			candidate := *CreateDefaultUser()
			candidate.Email = "new@example.com"
			if err := store.Add(candidate); err == nil {
				t.Fatal("Expected save failure")
			}
			if _, ok := store.GetByID(candidate.ID); ok {
				t.Error("Failed save left the candidate in memory")
			}
			if _, ok := store.GetByEmail(candidate.Email); ok {
				t.Error("Failed save left the candidate accessible by email")
			}

			if kind == "rename" {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
				if err := os.Rename(backup, path); err != nil {
					t.Fatal(err)
				}
			}

			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Error("Failed addition changed existing persisted users")
			}

			assertStoredUsers(t, store, path, map[uuid.UUID]model.User{original.ID: original})
		})
	}
}

// Goal: Keep user additions and lookups consistent during concurrent access.
// Inputs: Eight workers adding either the same email or distinct emails while also reading the store.
// Assertion Expected: One same-email addition succeeds; all distinct users persist and remain retrievable.
func TestUserStoreConcurrentAdd(t *testing.T) {
	for _, sameEmail := range []bool{true, false} {
		t.Run(fmt.Sprintf("same email %t", sameEmail), func(t *testing.T) {
			store, path := newTestUserStore(t)

			const count = 8
			type result struct {
				user  model.User
				err   error
				found bool
			}

			start := make(chan struct{})
			results := make(chan result, count)
			var wg sync.WaitGroup

			for i := 0; i < count; i++ {
				user := *CreateDefaultUser()
				if !sameEmail {
					user.Email = fmt.Sprintf("user%d@example.com", i)
				} else if i%2 == 0 {
					user.Email = strings.ToUpper(user.Email)
				}

				wg.Add(1)
				go func(user model.User) {
					defer wg.Done()
					<-start

					store.GetByEmail(user.Email)
					store.GetByID(user.ID)

					err := store.Add(user)
					byID, idOK := store.GetByID(user.ID)
					byEmail, emailOK := store.GetByEmail(user.Email)
					results <- result{user, err, idOK && emailOK && byID.ID == user.ID && byEmail.ID == user.ID}
				}(user)
			}

			close(start)
			wg.Wait()
			close(results)

			want := make(map[uuid.UUID]model.User)
			for result := range results {
				if result.err == nil {
					want[result.user.ID] = result.user
					if !result.found {
						t.Error("Successfully added user could not be retrieved")
					}
				} else if !sameEmail || !errors.Is(result.err, ErrEmailExists) {
					t.Errorf("Unexpected concurrent Add error: %v", result.err)
				}
			}

			expected := count
			if sameEmail {
				expected = 1
			}
			if len(want) != expected {
				t.Errorf("Expected %d successful additions; got %d", expected, len(want))
			}

			assertStoredUsers(t, store, path, want)
		})
	}
}

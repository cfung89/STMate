package server_test

import (
	"bytes"
	"crypto/pbkdf2"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
	"github.com/cfung89/stmate/internal/server"
	"github.com/google/uuid"
)

func newRegistrationServer(t *testing.T) (*db.UserStore, *httptest.Server, string) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "users.json")
	users, err := db.NewUserStore(path)
	if err != nil {
		t.Fatal(err)
	}
	sessions, err := db.NewSessionStore(filepath.Join(dir, "sessions.json"))
	if err != nil {
		os.RemoveAll(dir)
		return err
	}
	testServer := httptest.NewServer(server.New(users, sessions))
	t.Cleanup(testServer.Close)

	return users, testServer, path
}

// Keep request handling here so table cases cannot leave response bodies open.
func registrationRequest(t *testing.T, testServer *httptest.Server, method, body string) (*http.Response, []byte) {
	t.Helper()

	req, err := http.NewRequest(method, testServer.URL+"/register", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	response, err := testServer.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	data, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}

	return response, data
}

func TestRegistrationSucceeds(t *testing.T) {
	const valid = `{"name":"Gintoki Sakata","email":"sakagin@gintama.edo","password":"iLuvDesserts1010"}`
	cases := []struct {
		name      string
		body      string
		wantName  string
		wantEmail string
		password  string
		existing  *model.User
	}{
		{"ID001 normal", valid, "Gintoki Sakata", "sakagin@gintama.edo", "iLuvDesserts1010", nil},
		{
			"ID001 duplicate name",
			`{"name":"Kagura","email":"kagura@gintama.edo","password":"iLuvRice1103"}`,
			"Kagura", "kagura@gintama.edo", "iLuvRice1103",
			model.NewUser("Kagura", "sakagin@gintama.edo", "existing-test-hash"),
		},
		{
			"trim name and normalize email with minimum-length password",
			`{"name":"  Gintoki Sakata \t","email":"  SAKAGIN@Gintama.EDO  ","password":"Abcdefg1"}`,
			"Gintoki Sakata", "sakagin@gintama.edo", "Abcdefg1", nil,
		},
		{"4095 bytes", valid + strings.Repeat(" ", 4095-len(valid)), "Gintoki Sakata", "sakagin@gintama.edo", "iLuvDesserts1010", nil},
		{"4096 bytes", valid + strings.Repeat(" ", 4096-len(valid)), "Gintoki Sakata", "sakagin@gintama.edo", "iLuvDesserts1010", nil},
		{"trailing whitespace", valid + " \n\t\r", "Gintoki Sakata", "sakagin@gintama.edo", "iLuvDesserts1010", nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			users, testServer, path := newRegistrationServer(t)
			// An opaque hash is enough for a pre-existing name; no authentication is involved.
			if tc.existing != nil {
				if err := users.Add(*tc.existing); err != nil {
					t.Fatal(err)
				}
			}

			response, body := registrationRequest(t, testServer, http.MethodPost, tc.body)
			if response.StatusCode != http.StatusCreated {
				t.Fatalf("Expected 201, got %d", response.StatusCode)
			}
			if response.Header.Get("Content-Type") != "application/json" {
				t.Error("Expected a JSON response")
			}
			var result map[string]string
			if err := json.Unmarshal(body, &result); err != nil {
				t.Fatal(err)
			}
			if len(result) != 4 || result["message"] != "Account created successfully!" || result["name"] != tc.wantName || result["email"] != tc.wantEmail {
				t.Fatal("Unexpected public account fields or success message")
			}
			id, err := uuid.Parse(result["id"])
			if err != nil || id == uuid.Nil {
				t.Fatal("Expected a valid, nonzero account ID")
			}

			user, ok := users.GetByID(id)
			if !ok || user.ID != id || user.Name != tc.wantName || user.Email != tc.wantEmail {
				t.Fatal("Registered account is missing or differs from the response")
			}
			byEmail, ok := users.GetByEmail(tc.wantEmail)
			if !ok || !reflect.DeepEqual(byEmail, user) {
				t.Error("Registered account could not be retrieved by email")
			}
			assertCredentialHash(t, tc.password, user.PasswordHash)
			if bytes.Contains(body, []byte(tc.password)) || bytes.Contains(body, []byte(user.PasswordHash)) {
				t.Error("Response exposed credentials")
			}

			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var saved map[uuid.UUID]model.User
			if err := json.Unmarshal(data, &saved); err != nil {
				t.Fatal(err)
			}
			wantCount := 1
			if tc.existing != nil {
				wantCount = 2
				original, ok := users.GetByID(tc.existing.ID)
				if id == tc.existing.ID || !ok || !reflect.DeepEqual(original, *tc.existing) || !reflect.DeepEqual(saved[tc.existing.ID], *tc.existing) {
					t.Error("Duplicate-name registration changed the existing account")
				}
			}
			if len(saved) != wantCount || !reflect.DeepEqual(saved[id], user) {
				t.Error("Registration did not persist the expected accounts")
			}
			if bytes.Contains(data, []byte(tc.password)) || bytes.Contains(data, []byte(`"password"`)) {
				t.Error("Storage contains a plaintext password")
			}
			reopened, err := db.NewUserStore(path)
			if err != nil {
				t.Fatal(err)
			}
			loaded, ok := reopened.GetByID(id)
			if !ok || !reflect.DeepEqual(loaded, user) {
				t.Error("Reopening storage did not preserve the account and hash")
			}
		})
	}
}

func TestRegistrationRejectsInvalidInput(t *testing.T) {
	const valid = `{"name":"Gintoki Sakata","email":"sakagin@gintama.edo","password":"iLuvDesserts1010"}`
	const emailError = "Email is not valid. Please change your email."
	const jsonError = "Invalid registration JSON."
	const shortPassword = "Password must contain at least 8 characters. Please change your password."
	cases := []struct {
		name      string
		body      string
		email     string
		message   string
		plainText bool
	}{
		// All rejected ID001 examples, plus normalized duplicate detection.
		{
			"ID001 duplicate email",
			`{"name":"Shinpachi Shimura","email":"otsufanboy@gintama.edo","password":"iLuvOtsu0812"}`,
			"otsufanboy@gintama.edo",
			"User with this email already exists. Please change your email.",
			false,
		},
		{
			"normalized duplicate email",
			`{"name":"Shinpachi Shimura","email":"  OTSUFANBOY@Gintama.EDO  ","password":"iLuvOtsu0812"}`,
			"  OTSUFANBOY@Gintama.EDO  ",
			"User with this email already exists. Please change your email.",
			false,
		},
		{"ID001 missing domain dot", strings.Replace(valid, "sakagin@gintama.edo", "sakagin@gintama", 1), "sakagin@gintama", emailError, false},
		{"ID001 missing at sign", strings.Replace(valid, "sakagin@gintama.edo", "sakagin.gintama", 1), "sakagin.gintama", emailError, false},
		{"ID001 trailing domain dot", strings.Replace(valid, "sakagin@gintama.edo", "sakagin@gintama.edo.", 1), "sakagin@gintama.edo.", emailError, false},
		{"ID001 comma in email", strings.Replace(valid, "sakagin@gintama.edo", "saka,gin@gintama.edo", 1), "saka,gin@gintama.edo", emailError, false},
		{
			"ID001 missing digit",
			strings.Replace(valid, "iLuvDesserts1010", "iLuvDesserts", 1),
			"sakagin@gintama.edo",
			"Password must contain at least 1 numerical number. Please change your password.",
			true,
		},
		{
			"ID001 missing uppercase",
			strings.Replace(valid, "iLuvDesserts1010", "iluvdesserts1010", 1),
			"sakagin@gintama.edo",
			"Password must contain at least 1 capitalized letter. Please change your password.",
			true,
		},
		{
			"ID001 missing both letter cases",
			strings.Replace(valid, "iLuvDesserts1010", "1010101010", 1),
			"sakagin@gintama.edo",
			"Password must contain at least 1 lowercase letter and 1 capitalized letter. Please change your password.",
			true,
		},
		{"ID001 short password", strings.Replace(valid, "iLuvDesserts1010", "iLuv10", 1), "sakagin@gintama.edo", shortPassword, true},
		{
			"missing lowercase",
			strings.Replace(valid, "iLuvDesserts1010", "ABCDEFG1", 1),
			"sakagin@gintama.edo",
			"Password must contain at least 1 lowercase letter. Please change your password.",
			true,
		},

		{"missing name", `{"email":"sakagin@gintama.edo","password":"iLuvDesserts1010"}`, "sakagin@gintama.edo", "Name is required.", false},
		{"empty name", strings.Replace(valid, "Gintoki Sakata", "", 1), "sakagin@gintama.edo", "Name is required.", false},
		{"whitespace name", strings.Replace(valid, "Gintoki Sakata", ` \t\n `, 1), "sakagin@gintama.edo", "Name is required.", false},
		{"missing email", `{"name":"Gintoki Sakata","password":"iLuvDesserts1010"}`, "", emailError, false},
		{"empty email", strings.Replace(valid, "sakagin@gintama.edo", "", 1), "", emailError, false},
		{"missing password", `{"name":"Gintoki Sakata","email":"sakagin@gintama.edo"}`, "sakagin@gintama.edo", shortPassword, true},
		{"empty password", strings.Replace(valid, "iLuvDesserts1010", "", 1), "sakagin@gintama.edo", shortPassword, true},

		{"empty body", "", "", jsonError, false},
		{"whitespace body", " \n\t", "", jsonError, false},
		{"malformed JSON", `{"name":}`, "", jsonError, false},
		{"truncated JSON", strings.TrimSuffix(valid, "}"), "sakagin@gintama.edo", jsonError, false},
		{"unknown field", strings.TrimSuffix(valid, "}") + `,"extra":true}`, "sakagin@gintama.edo", jsonError, false},
		{"numeric name", strings.Replace(valid, `"Gintoki Sakata"`, `123`, 1), "sakagin@gintama.edo", jsonError, false},
		{"boolean email", strings.Replace(valid, `"sakagin@gintama.edo"`, `true`, 1), "", jsonError, false},
		{"object password", strings.Replace(valid, `"iLuvDesserts1010"`, `{}`, 1), "sakagin@gintama.edo", jsonError, false},
		{"array body", "[]", "", jsonError, false},
		{"string body", `"registration"`, "", jsonError, false},
		{"null body", "null", "", "Name is required.", false},
		{"empty object", "{}", "", "Name is required.", false},
		{"multiple JSON objects", valid + ` {}`, "sakagin@gintama.edo", jsonError, false},
		{"trailing null", valid + ` null`, "sakagin@gintama.edo", jsonError, false},
		{"trailing garbage", valid + ` !`, "sakagin@gintama.edo", jsonError, false},
		{"4097 bytes", valid + strings.Repeat(" ", 4097-len(valid)), "sakagin@gintama.edo", jsonError, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			users, testServer, path := newRegistrationServer(t)
			original := *model.NewUser("Gintoki Sakata", "otsufanboy@gintama.edo", "existing-test-hash")
			if err := users.Add(original); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			response, body := registrationRequest(t, testServer, http.MethodPost, tc.body)
			if response.StatusCode != http.StatusBadRequest {
				t.Fatalf("Expected 400, got %d", response.StatusCode)
			}
			if tc.plainText {
				if response.Header.Get("Content-Type") != "text/plain; charset=utf-8" || string(body) != tc.message+"\n" {
					t.Errorf("Expected plain-text error %q, got %q", tc.message, body)
				}
			} else {
				var result map[string]string
				if err := json.Unmarshal(body, &result); err != nil {
					t.Fatal(err)
				}
				if response.Header.Get("Content-Type") != "application/json" || len(result) != 1 || result["message"] != tc.message {
					t.Errorf("Expected only JSON error %q, got %q", tc.message, body)
				}
			}

			// A duplicate must still resolve to the original; other attempted emails must be absent.
			email := strings.ToLower(strings.TrimSpace(tc.email))
			got, ok := users.GetByEmail(email)
			if email == original.Email {
				if !ok || !reflect.DeepEqual(got, original) {
					t.Error("Duplicate-email rejection left a new or changed account in memory")
				}
			} else if ok {
				t.Error("Rejected registration left a new account in memory")
			}
			got, ok = users.GetByID(original.ID)
			if !ok || !reflect.DeepEqual(got, original) {
				t.Error("Rejected registration changed the original account")
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Error("Rejected registration changed persisted users")
			}
		})
	}
}

func TestRegistrationUnsupportedMethods(t *testing.T) {
	users, testServer, path := newRegistrationServer(t)
	original := *db.CreateDefaultUser()
	if err := users.Add(original); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	const body = `{"name":"New User","email":"new@example.com","password":"Abcdefg1"}`

	for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions} {
		t.Run(method, func(t *testing.T) {
			response, data := registrationRequest(t, testServer, method, body)
			if response.StatusCode != http.StatusMethodNotAllowed || response.Header.Get("Allow") != "POST" {
				t.Errorf("Expected 405 with Allow: POST, got %d with Allow: %q", response.StatusCode, response.Header.Get("Allow"))
			}
			if method == http.MethodHead {
				if len(data) != 0 {
					t.Error("HEAD response must have no body")
				}
			} else if string(data) != "Method Not Allowed\n" {
				t.Error("Unexpected method error response")
			}
			if _, ok := users.GetByEmail("new@example.com"); ok {
				t.Error("Unsupported method registered a new account in memory")
			}
			got, ok := users.GetByID(original.ID)
			if !ok || !reflect.DeepEqual(got, original) {
				t.Error("Unsupported method changed the original account")
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Error("Unsupported method changed persisted users")
			}
		})
	}
}

func TestRegistrationPersistenceFailure(t *testing.T) {
	users, testServer, path := newRegistrationServer(t)
	original := *db.CreateDefaultUser()
	if err := users.Add(original); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// Force a save error without changing the original JSON file.
	if err := os.Mkdir(path+".tmp", 0700); err != nil {
		t.Fatal(err)
	}

	response, body := registrationRequest(t, testServer, http.MethodPost,
		`{"name":"New User","email":"new@example.com","password":"Abcdefg1"}`)
	var result map[string]string
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusBadRequest || response.Header.Get("Content-Type") != "application/json" || len(result) != 1 || result["message"] != "Unable to create account." {
		t.Error("Expected 400 with the account creation error")
	}

	if _, ok := users.GetByEmail("new@example.com"); ok {
		t.Error("Failed save left the new account in memory")
	}
	got, ok := users.GetByID(original.ID)
	if !ok || !reflect.DeepEqual(got, original) {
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

func assertCredentialHash(t *testing.T, password, storedHash string) {
	t.Helper()

	if storedHash == "" || storedHash == password {
		t.Fatal("Stored credentials are not hashed")
	}

	// The verifier is private to server. Independently derive the key here
	// rather than exercising login or exporting production helpers for tests.
	parts := strings.Split(storedHash, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2-sha256" {
		t.Fatal("Stored password is not a PBKDF2-SHA256 hash")
	}

	iterations, err := strconv.Atoi(parts[1])
	if err != nil || iterations <= 0 {
		t.Fatal("Invalid hash iteration count")
	}

	salt, err := hex.DecodeString(parts[2])
	if err != nil || len(salt) == 0 {
		t.Fatal("Invalid hash salt")
	}
	want, err := hex.DecodeString(parts[3])
	if err != nil || len(want) == 0 {
		t.Fatal("Invalid derived key")
	}

	got, err := pbkdf2.Key(sha256.New, password, salt, iterations, len(want))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Error("Stored hash does not verify against the submitted password")
	}
}

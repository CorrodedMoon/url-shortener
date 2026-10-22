package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestSignup(t *testing.T) {
	if err := initDB("sqlite", ":memory:"); err != nil {
		t.Fatalf("something failed: %v", err)
	}
	body := strings.NewReader(`{"email": "john@example.com", "password": "abcd1234"}`)
	method := http.MethodPost
	target := "/signup"
	request := httptest.NewRequest(method, target, body)
	recorder := httptest.NewRecorder()

	signup(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Errorf("recorder.Code: %v", recorder.Code)
	}
}

func TestLogin(t *testing.T) {
	if err := initDB("sqlite", ":memory:"); err != nil {
		t.Fatalf("something failed: %v", err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("abcd1234"), 12)
	if err != nil {
		t.Fatalf("something failed: %v, %v", hash, err)
	}

	body := strings.NewReader(`{"email": "john@example.com", "password": "abcd1234"}`)
	method := http.MethodPost
	target := "/login"
	request := httptest.NewRequest(method, target, body)
	recorder := httptest.NewRecorder()

	createUser("john@example.com", string(hash))
	login(recorder, request)

	cookies := recorder.Result().Cookies()

	if len(cookies) != 1 {
		t.Fatalf("expected 1 session cookie, got %d", len(cookies))
	}

	if _, err := getSession(cookies[0].Value); err != nil {
		t.Errorf("session cookie did not resolve to a valid session: %v", err)
	}

	if recorder.Code != http.StatusOK {
		t.Errorf("recorder.Code: %v", recorder.Code)
	}
}

func TestShorten(t *testing.T) {
	if err := initDB("sqlite", ":memory:"); err != nil {
		t.Fatalf("something failed: %v", err)
	}
	if err := createUser("john@example.com", "fakehash"); err != nil {
		t.Fatalf("something failed: %v", err)
	}
	userID, _, err := getUserByEmail("john@example.com")
	if err != nil {
		t.Fatalf("something failed: %v", err)
	}

	recorder := httptest.NewRecorder()
	body := strings.NewReader("https://example.com")
	request := httptest.NewRequest(http.MethodPost, "/shorten", body)

	token := "test-token"
	if err := createSession(token, userID); err != nil {
		t.Fatalf("something failed: %v", err)
	}

	request.AddCookie(&http.Cookie{Name: "session", Value: token})
	shorten(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("recorder.Code: %v", recorder.Code)
	}
}

func TestRedirect(t *testing.T) {
	if err := initDB("sqlite", ":memory:"); err != nil {
		t.Fatalf("something failed: %v", err)
	}
	if err := saveURL("abc123", "https://example.com", 1); err != nil {
		t.Fatalf("error %v", err)
	}

	method := http.MethodGet
	recorder := httptest.NewRecorder()
	target := "/abc123"
	request := httptest.NewRequest(method, target, nil)

	redirect(recorder, request)

	expectedCount := 1
	count, err := getClickCount("abc123")
	if err != nil {
		t.Fatalf("getClickCount: %v", err)
	}
	if count != expectedCount {
		t.Errorf("getClickCount() = %d, want %d", count, expectedCount)
	}

	if recorder.Code != http.StatusMovedPermanently {
		t.Errorf("recorder.Code: %v", recorder.Code)
	}

	if recorder.Header().Get("Location") != "https://example.com" {
		t.Errorf("recorder.Header Location: %v", recorder.Header().Get("Location"))
	}
}

func TestStats(t *testing.T) {
	if err := initDB("sqlite", ":memory:"); err != nil {
		t.Fatalf("something failed: %v", err)
	}
	if err := createUser("john@example.com", "fakehash"); err != nil {
		t.Fatalf("something failed: %v", err)
	}

	userID, _, err := getUserByEmail("john@example.com")
	if err != nil {
		t.Fatalf("something failed: %v", err)
	}

	if err := saveURL("abc123", "https://example.com", userID); err != nil {
		t.Fatalf("something failed: %v", err)
	}

	if err := recordClick("abc123"); err != nil {
		t.Fatalf("something failed: %v", err)
	}
	if err := recordClick("abc123"); err != nil {
		t.Fatalf("something failed: %v", err)
	}

	method := http.MethodGet
	recorder := httptest.NewRecorder()
	target := "/stats/abc123"
	request := httptest.NewRequest(method, target, nil)

	token := "test-token"
	if err := createSession(token, userID); err != nil {
		t.Fatalf("something failed: %v", err)
	}

	request.AddCookie(&http.Cookie{Name: "session", Value: token})
	stats(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("recorder.Code: %v", recorder.Code)
	}

	if recorder.Body.String() != "2" {
		t.Errorf("recorder.Body: %v", recorder.Body.String())
	}
}

func TestStatsNotOwner(t *testing.T) {
	if err := initDB("sqlite", ":memory:"); err != nil {
		t.Fatalf("something failed: %v", err)
	}

	// two different users
	if err := createUser("owner@example.com", "fakehash"); err != nil {
		t.Fatalf("something failed: %v", err)
	}
	if err := createUser("other@example.com", "fakehash"); err != nil {
		t.Fatalf("something failed: %v", err)
	}

	ownerID, _, err := getUserByEmail("owner@example.com")
	if err != nil {
		t.Fatalf("something failed: %v", err)
	}
	otherID, _, err := getUserByEmail("other@example.com")
	if err != nil {
		t.Fatalf("something failed: %v", err)
	}

	if err := saveURL("abc123", "https://example.com", ownerID); err != nil {
		t.Fatalf("something failed: %v", err)
	}

	if err := saveURL("", "https://example.com", otherID); err != nil {
		t.Fatalf("something failed: %v", err)
	}

	if err := recordClick("abc123"); err != nil {
		t.Fatalf("something failed: %v", err)
	}

	method := http.MethodGet
	recorder := httptest.NewRecorder()
	target := "/stats/abc123"
	request := httptest.NewRequest(method, target, nil)

	token := "test-token"
	if err := createSession(token, otherID); err != nil {
		t.Fatalf("something failed: %v", err)
	}

	request.AddCookie(&http.Cookie{Name: "session", Value: token})
	stats(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Errorf("recorder.Code: %v", recorder.Code)
	}
}

func TestLoginRateLimit(t *testing.T) {
	visitors = map[string]visitor{}

	if err := initDB("sqlite", ":memory:"); err != nil {
		t.Fatalf("something failed: %v", err)
	}

	for range 10 {
		body := strings.NewReader(`{"email": "john@example.com", "password": "abcd1234"}`)
		request := httptest.NewRequest(http.MethodPost, "/login", body)
		recorder := httptest.NewRecorder()
		login(recorder, request)
	}
	body := strings.NewReader(`{"email": "john@example.com", "password": "abcd1234"}`)
	request := httptest.NewRequest(http.MethodPost, "/login", body)
	recorder := httptest.NewRecorder()
	login(recorder, request)

	if recorder.Code != http.StatusTooManyRequests {
		t.Errorf("expected 429 on the 11th request, got %v", recorder.Code)
	}
}

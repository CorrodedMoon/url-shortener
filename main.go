package main

import (
	cryptorand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math/rand"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var visitors = map[string]visitor{}
var visitorsMu sync.Mutex
var statusCounts = map[int]int{}
var statusCountsMu sync.Mutex

func health(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "OK")
}

func shorten(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	url := string(body)

	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	code := make([]byte, 6)
	for i := range code {
		code[i] = charset[rand.Intn(len(charset))]
	}

	cookie, err := r.Cookie("session")
	if err != nil {
		http.Error(w, "invalid request", http.StatusUnauthorized)
		return
	}

	userID, err := getSession(cookie.Value)
	if err != nil {
		http.Error(w, "invalid request", http.StatusUnauthorized)
		return
	}

	if err := saveURL(string(code), url, userID); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "%s", code)
}

// clientIP returns the caller's IP. On Render the request passes through
// Cloudflare and Render's load balancer, which each append to
// X-Forwarded-For, so the real client is third from the right.
// Anything further left can be forged by the client.
func clientIP(r *http.Request) (string, error) {
	parts := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	if len(parts) >= 3 {
		return strings.TrimSpace(parts[len(parts)-3]), nil
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	return ip, err
}

func login(w http.ResponseWriter, r *http.Request) {
	ip, err := clientIP(r)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if !allow(ip) {
		http.Error(w, "too many requests", http.StatusTooManyRequests)
		return
	}

	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	userID, hash, err := getUserByEmail(req.Email)
	if err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)); err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	tokenBytes := make([]byte, 32)
	cryptorand.Read(tokenBytes)
	token := hex.EncodeToString(tokenBytes)

	if err := createSession(string(token), userID); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    string(token),
		HttpOnly: true,
		Path:     "/",
		Secure:   true,
	})
}

func signup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if req.Email == "" || len(req.Password) < 8 {
		http.Error(w, "email and password (8+ chars) required", http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := createUser(req.Email, string(hash)); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func redirect(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Path[1:]

	url, ok := getURL(code)

	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	err := recordClick(code)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, url, http.StatusMovedPermanently)
}

func stats(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Path[len("/stats/"):]

	cookie, err := r.Cookie("session")
	if err != nil {
		http.Error(w, "invalid request", http.StatusUnauthorized)
		return
	}

	userID, err := getSession(cookie.Value)
	if err != nil {
		http.Error(w, "invalid request", http.StatusUnauthorized)
		return
	}

	ownerID, err := getLinkOwner(code)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if ownerID != userID {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	count, err := getClickCount(code)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	fmt.Fprintf(w, "%d", count)

}

type visitor struct {
	count       int
	windowStart time.Time
}

func allow(ip string) bool {
	visitorsMu.Lock()
	defer visitorsMu.Unlock()

	v := visitors[ip]
	now := time.Now()

	if now.Sub(v.windowStart) > time.Minute {
		v.count = 0
		v.windowStart = now
	}
	v.count++
	visitors[ip] = v

	return v.count <= 10
}

type statusRecorder struct {
	http.ResponseWriter
	statusOut int
}

func (rec *statusRecorder) WriteHeader(code int) {
	rec.statusOut = code
	rec.ResponseWriter.WriteHeader(code)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, statusOut: http.StatusOK}
		next.ServeHTTP(rec, r)
		statusCountsMu.Lock()
		statusCounts[rec.statusOut]++
		statusCountsMu.Unlock()
		slog.Info("request", "duration", time.Since(start), "method", r.Method, "path", r.URL.Path, "status", rec.statusOut)
	})
}

func metrics(w http.ResponseWriter, r *http.Request) {
	statusCountsMu.Lock()
	defer statusCountsMu.Unlock()

	for status, count := range statusCounts {
		fmt.Fprintf(w, "http_requests_total{status=\"%d\"} %d\n", status, count)
	}
}

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "urls.db"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	driver := "sqlite"
	dsn := dbPath
	tursoURL := os.Getenv("TURSO_DATABASE_URL")
	if tursoURL != "" {
		driver = "libsql"
		dsn = tursoURL + "?authToken=" + os.Getenv("TURSO_AUTH_TOKEN")
	}

	if err := initDB(driver, dsn); err != nil {
		panic(err)
	}

	slog.Info("server up and running", "port", ":"+port)

	http.HandleFunc("/health", health)
	http.HandleFunc("/signup", signup)
	http.HandleFunc("/shorten", shorten)
	http.HandleFunc("/login", login)
	http.HandleFunc("/stats/", stats)
	http.HandleFunc("/metrics", metrics)
	http.HandleFunc("/", redirect)

	if err := http.ListenAndServe(":"+port, logRequests(http.DefaultServeMux)); err != nil {
		panic(err)
	}
}

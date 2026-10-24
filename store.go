package main

import (
	"database/sql"
	"log/slog"
	"time"

	_ "modernc.org/sqlite"
	_ "github.com/tursodatabase/libsql-client-go/libsql"

)

var db *sql.DB

func initDB(driver, path string) error {
	var err error
	db, err = sql.Open(driver, path)
	if err != nil {
		return err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS links (
	code     TEXT PRIMARY KEY,
	long_url TEXT NOT NULL,
	user_id  INTEGER)`)
	if err != nil {
		return err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS sessions (
	token     TEXT PRIMARY KEY,
	user_id   INTEGER NOT NULL)`)
	if err != nil {
		return err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS clicks (
	id	INTEGER PRIMARY KEY AUTOINCREMENT,
	code TEXT NOT NULL,
	clicked_at TEXT NOT NULL )   -- ISO timestamp`)
	if err != nil {
		return err
	}

	_, err = db.Exec(`CREATE INDEX IF NOT EXISTS idx_clicks_code ON clicks (code)`)
	if err != nil {
		return err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	email TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL)`)
	return err
}

func saveURL(code, longURL string, userID int) error {
	_, err := db.Exec("INSERT INTO links (code, long_url, user_id) VALUES (?, ?, ?)", code, longURL, userID)
	return err
}

func getURL(code string) (string, bool) {
	var longURL string
	err := db.QueryRow("SELECT long_url FROM links WHERE code = ?", code).Scan(&longURL)
	if err != nil {
		return "", false
	}
	return longURL, true
}

func createSession(token string, userID int) error {
	_, err := db.Exec("INSERT INTO sessions (token, user_id) VALUES (?, ?)", token, userID)
	return err
}

func getSession(token string) (userID int, err error) {
	err = db.QueryRow("SELECT user_id FROM sessions WHERE token = ?", token).Scan(&userID)
	return
}

func createUser(email, passwordHash string) error {
	_, err := db.Exec("INSERT INTO users (email, password_hash) VALUES (?, ?)", email, passwordHash)
	return err
}

func recordClick(code string) error {
	_, err := db.Exec("INSERT INTO clicks (code, clicked_at) VALUES (?, ?)", code, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		slog.Error("failed to record click", "code", code, "error", err.Error())
	}
	return err
}

func getClickCount(code string) (count int, err error) {
	err = db.QueryRow("SELECT COUNT(*) FROM clicks WHERE code = ?", code).Scan(&count)
	return
}

func getLinkOwner(code string) (userID int, err error) {
	err = db.QueryRow("SELECT user_id FROM links WHERE code = ?", code).Scan(&userID)
	return
}

func getUserByEmail(email string) (id int, passwordHash string, err error) {
	err = db.QueryRow("SELECT id, password_hash FROM users WHERE email = ?", email).Scan(&id, &passwordHash)
	if err != nil {
		return 0, "", err
	}
	return id, passwordHash, nil
}

package main

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

var db *sql.DB

func initDB() error {
	var err error
	db, err = sql.Open("sqlite", "urls.db")
	if err != nil {
		return err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS links (
	code     TEXT PRIMARY KEY,
	long_url TEXT NOT NULL)`)
	return err
}

func saveURL(code, longURL string) error {
	_, err := db.Exec("INSERT INTO links (code, long_url) VALUES (?, ?)", code, longURL)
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

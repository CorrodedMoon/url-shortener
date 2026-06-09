package main

import (
	"fmt"
	"io"
	"math/rand"
	"net/http"
)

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

	if err := saveURL(string(code), url); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "%s", code)
}

func redirect(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Path[1:]

	url, ok := getURL(code)

	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, url, http.StatusMovedPermanently)
}

func main() {
	if err := initDB(); err != nil {
		panic(err)
	}

	http.HandleFunc("/health", health)
	http.HandleFunc("/shorten", shorten)
	http.HandleFunc("/", redirect)

	http.ListenAndServe(":8000", nil)
}

package main

import (
	"testing"
)

func TestSaveAndGetURL(t *testing.T) {
	if err := initDB("sqlite", ":memory:"); err != nil {
		t.Fatalf("something failed: %v", err)
	}
	if err := saveURL("abc123", "https://example.com", 1); err != nil {
		t.Errorf("error %v", err)
	}

	gotURL, ok := getURL("abc123")
	if gotURL != "https://example.com" {
		t.Errorf("gotURL %v, ok %v", gotURL, ok)
	}
}

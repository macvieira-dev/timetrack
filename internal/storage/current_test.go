// internal/storage/current_test.go
package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadCurrent_FileMissing(t *testing.T) {
	dir := t.TempDir()
	got, err := LoadCurrent(filepath.Join(dir, "current.json"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Fatalf("expected nil state for missing file, got %+v", got)
	}
}

func TestSaveCurrent_ThenLoadCurrent_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "current.json")

	want := &CurrentState{
		TaskID:     "erp",
		StartTime:  "2026-09-21T09:00:00",
		LastUpdate: "2026-09-21T10:15:00",
		Status:     "running",
	}

	if err := SaveCurrent(path, want); err != nil {
		t.Fatalf("unexpected error saving: %v", err)
	}

	got, err := LoadCurrent(path)
	if err != nil {
		t.Fatalf("unexpected error loading: %v", err)
	}
	if got == nil || *got != *want {
		t.Fatalf("round trip mismatch: got %+v, want %+v", got, want)
	}
}

func TestLoadCurrent_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "current.json")
	if err := os.WriteFile(path, []byte("not json"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := LoadCurrent(path)
	if err == nil {
		t.Fatal("expected error for invalid json, got nil")
	}
}

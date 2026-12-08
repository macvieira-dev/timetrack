// internal/storage/bootstrap_test.go
package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureDataFiles_CreatesMissingFilesAndDir(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data") // never separately created

	if err := EnsureDataFiles(dataDir); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	daily, err := LoadDailySummary(filepath.Join(dataDir, "daily-summary.json"))
	if err != nil {
		t.Fatalf("expected daily-summary.json to be readable, got error: %v", err)
	}
	if len(daily) != 0 {
		t.Fatalf("expected empty daily summary, got %+v", daily)
	}

	sessions, err := LoadSessions(filepath.Join(dataDir, "sessions.jsonl"))
	if err != nil {
		t.Fatalf("expected sessions.jsonl to be readable, got error: %v", err)
	}
	if len(sessions) != 0 {
		t.Fatalf("expected empty sessions, got %+v", sessions)
	}

	if _, err := os.Stat(filepath.Join(dataDir, "current.json")); !os.IsNotExist(err) {
		t.Fatalf("expected current.json to NOT be created, got err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "window-state.json")); !os.IsNotExist(err) {
		t.Fatalf("expected window-state.json to NOT be created, got err=%v", err)
	}
}

func TestEnsureDataFiles_NeverOverwritesExistingContent(t *testing.T) {
	dataDir := t.TempDir()
	dailyPath := filepath.Join(dataDir, "daily-summary.json")
	sessionsPath := filepath.Join(dataDir, "sessions.jsonl")

	want := DailySummary{"2026-09-21": {"erp": 3600}}
	if err := SaveDailySummary(dailyPath, want); err != nil {
		t.Fatal(err)
	}
	wantSession := SessionRecord{TaskID: "erp", Start: "2026-09-21T09:00:00", End: "2026-09-21T10:00:00", Seconds: 3600}
	if err := AppendSession(sessionsPath, wantSession); err != nil {
		t.Fatal(err)
	}

	if err := EnsureDataFiles(dataDir); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	daily, err := LoadDailySummary(dailyPath)
	if err != nil {
		t.Fatal(err)
	}
	if daily["2026-09-21"]["erp"] != 3600 {
		t.Fatalf("expected existing daily summary preserved, got %+v", daily)
	}

	sessions, err := LoadSessions(sessionsPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 1 || sessions[0] != wantSession {
		t.Fatalf("expected existing session preserved, got %+v", sessions)
	}
}

func TestEnsureDataFiles_Idempotent(t *testing.T) {
	dataDir := t.TempDir()

	if err := EnsureDataFiles(dataDir); err != nil {
		t.Fatal(err)
	}
	if err := EnsureDataFiles(dataDir); err != nil {
		t.Fatalf("second call should be a no-op, got error: %v", err)
	}
}

// internal/storage/daily_test.go
package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDailySummary_FileMissing(t *testing.T) {
	dir := t.TempDir()
	got, err := LoadDailySummary(filepath.Join(dir, "daily-summary.json"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil || len(got) != 0 {
		t.Fatalf("expected empty non-nil map, got %+v", got)
	}
}

func TestAddSeconds_NewDateAndTask(t *testing.T) {
	d := DailySummary{}
	d.AddSeconds("2026-09-21", "erp", 60)
	if d["2026-09-21"]["erp"] != 60 {
		t.Fatalf("expected 60, got %d", d["2026-09-21"]["erp"])
	}
}

func TestAddSeconds_AccumulatesExistingTask(t *testing.T) {
	d := DailySummary{"2026-09-21": {"erp": 100}}
	d.AddSeconds("2026-09-21", "erp", 60)
	if d["2026-09-21"]["erp"] != 160 {
		t.Fatalf("expected 160, got %d", d["2026-09-21"]["erp"])
	}
}

func TestSaveDailySummary_ThenLoad_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "daily-summary.json")

	want := DailySummary{
		"2026-09-21": {"erp": 14400, "crm": 3600, "meet": 1800},
	}
	if err := SaveDailySummary(path, want); err != nil {
		t.Fatalf("unexpected error saving: %v", err)
	}

	got, err := LoadDailySummary(path)
	if err != nil {
		t.Fatalf("unexpected error loading: %v", err)
	}
	if got["2026-09-21"]["erp"] != 14400 || got["2026-09-21"]["crm"] != 3600 || got["2026-09-21"]["meet"] != 1800 {
		t.Fatalf("round trip mismatch: got %+v", got)
	}
}

func TestLoadDailySummary_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "daily-summary.json")
	if err := os.WriteFile(path, []byte("not json"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := LoadDailySummary(path)
	if err == nil {
		t.Fatal("expected error for invalid json, got nil")
	}
}

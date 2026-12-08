package storage

import (
	"path/filepath"
	"testing"
)

func TestLoadWindowState_FileMissing(t *testing.T) {
	dir := t.TempDir()
	got, err := LoadWindowState(filepath.Join(dir, "window-state.json"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Fatalf("expected nil for missing file, got %+v", got)
	}
}

func TestSaveWindowState_ThenLoad_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "window-state.json")

	want := WindowState{X: 1500, Y: 120, Width: 520, Height: 480}
	if err := SaveWindowState(path, want); err != nil {
		t.Fatalf("unexpected error saving: %v", err)
	}

	got, err := LoadWindowState(path)
	if err != nil {
		t.Fatalf("unexpected error loading: %v", err)
	}
	if got == nil || *got != want {
		t.Fatalf("round trip mismatch: got %+v, want %+v", got, want)
	}
}

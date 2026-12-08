// internal/storage/sessions_test.go
package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSessions_FileMissing(t *testing.T) {
	dir := t.TempDir()
	got, err := LoadSessions(filepath.Join(dir, "sessions.jsonl"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty slice, got %+v", got)
	}
}

func TestAppendSession_ThenLoadSessions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sessions.jsonl")

	s1 := SessionRecord{TaskID: "erp", Start: "2026-09-21T09:00:00", End: "2026-09-21T10:30:00", Seconds: 5400}
	s2 := SessionRecord{TaskID: "crm", Start: "2026-09-21T10:30:00", End: "2026-09-21T11:15:00", Seconds: 2700}

	if err := AppendSession(path, s1); err != nil {
		t.Fatalf("unexpected error appending s1: %v", err)
	}
	if err := AppendSession(path, s2); err != nil {
		t.Fatalf("unexpected error appending s2: %v", err)
	}

	got, err := LoadSessions(path)
	if err != nil {
		t.Fatalf("unexpected error loading: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 sessions, got %d: %+v", len(got), got)
	}
	if got[0] != s1 || got[1] != s2 {
		t.Fatalf("mismatch: got %+v", got)
	}
}

func TestLoadSessions_SkipsBlankLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sessions.jsonl")
	content := "{\"taskId\":\"erp\",\"start\":\"2026-09-21T09:00:00\",\"end\":\"2026-09-21T09:01:00\",\"seconds\":60}\n\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	got, err := LoadSessions(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 session, got %d: %+v", len(got), got)
	}
}

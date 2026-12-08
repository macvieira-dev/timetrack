package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"timetrack/internal/config"
	"timetrack/internal/storage"
)

func mustParse(s string) time.Time {
	t, err := time.ParseInLocation(storage.TimeLayout, s, time.Local)
	if err != nil {
		panic(err)
	}
	return t
}

func testConfig() *config.Config {
	return &config.Config{Tasks: []config.Task{
		{ID: "erp", Name: "ERP Financeiro"},
		{ID: "crm", Name: "CRM"},
		{ID: "meet", Name: "Reuniões"},
	}}
}

func TestGenerate_SumsSecondsPerTaskWithinRange(t *testing.T) {
	sessions := []storage.SessionRecord{
		{TaskID: "erp", Start: "2026-09-21T09:00:00", End: "2026-09-21T13:00:00", Seconds: 14400},
		{TaskID: "crm", Start: "2026-09-21T13:00:00", End: "2026-09-21T14:00:00", Seconds: 3600},
		{TaskID: "meet", Start: "2026-09-21T14:00:00", End: "2026-09-21T14:30:00", Seconds: 1800},
		{TaskID: "erp", Start: "2026-09-22T09:00:00", End: "2026-09-22T09:10:00", Seconds: 600},
	}

	from := mustParse("2026-09-21T00:00:00")
	to := mustParse("2026-09-21T23:59:59")

	got := Generate(sessions, testConfig(), from, to)

	if got.TotalSeconds != 19800 {
		t.Fatalf("expected total 19800, got %d", got.TotalSeconds)
	}
	if len(got.Totals) != 3 {
		t.Fatalf("expected 3 task totals, got %d: %+v", len(got.Totals), got.Totals)
	}
	if got.Totals[0].TaskID != "erp" || got.Totals[0].Seconds != 14400 || got.Totals[0].Name != "ERP Financeiro" {
		t.Fatalf("unexpected first total: %+v", got.Totals[0])
	}
}

func TestGenerate_OmitsTasksWithZeroSeconds(t *testing.T) {
	sessions := []storage.SessionRecord{
		{TaskID: "erp", Start: "2026-09-21T09:00:00", End: "2026-09-21T10:00:00", Seconds: 3600},
	}
	from := mustParse("2026-09-21T00:00:00")
	to := mustParse("2026-09-21T23:59:59")

	got := Generate(sessions, testConfig(), from, to)
	if len(got.Totals) != 1 || got.Totals[0].TaskID != "erp" {
		t.Fatalf("expected only erp in totals, got %+v", got.Totals)
	}
}

func TestGenerate_EmptyResult_MarshalsTotalsAsEmptyArrayNotNull(t *testing.T) {
	sessions := []storage.SessionRecord{
		{TaskID: "erp", Start: "2026-09-21T09:00:00", End: "2026-09-21T10:00:00", Seconds: 3600},
	}
	// Faixa de datas sem nenhuma sessão correspondente.
	from := mustParse("2027-01-01T00:00:00")
	to := mustParse("2027-01-31T23:59:59")

	got := Generate(sessions, testConfig(), from, to)

	if got.Totals == nil {
		t.Fatal("expected Totals to be a non-nil empty slice, got nil")
	}
	if len(got.Totals) != 0 {
		t.Fatalf("expected 0 totals, got %d: %+v", len(got.Totals), got.Totals)
	}

	data, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("unexpected marshal error: %v", err)
	}
	if !strings.Contains(string(data), `"totals":[]`) {
		t.Fatalf("expected marshaled JSON to contain \"totals\":[], got: %s", string(data))
	}
	if strings.Contains(string(data), `"totals":null`) {
		t.Fatalf("regression: marshaled JSON has \"totals\":null, which crashes the frontend's report.totals.map(...): %s", string(data))
	}
}

func TestFormatDuration(t *testing.T) {
	cases := []struct {
		seconds int64
		want    string
	}{
		{0, "0h0m"},
		{3600, "1h0m"},
		{267600, "74h20m"},
		{31500, "8h45m"},
	}
	for _, c := range cases {
		got := FormatDuration(c.seconds)
		if got != c.want {
			t.Errorf("FormatDuration(%d) = %q, want %q", c.seconds, got, c.want)
		}
	}
}

func TestExportCSV_WritesHeaderAndDecimalHours(t *testing.T) {
	report := Report{
		Totals: []TaskTotal{
			{TaskID: "erp", Name: "ERP Financeiro", Seconds: 267600}, // 74.33h
			{TaskID: "crm", Name: "CRM", Seconds: 115776},            // 32.16h
		},
		TotalSeconds: 383376,
	}

	var buf bytes.Buffer
	if err := ExportCSV(&buf, report); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := "Task,Hours\nERP Financeiro,74.33\nCRM,32.16\n"
	if buf.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", buf.String(), want)
	}
}

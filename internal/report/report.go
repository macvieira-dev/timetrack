package report

import (
	"encoding/csv"
	"fmt"
	"io"
	"time"

	"timetrack/internal/config"
	"timetrack/internal/storage"
)

type TaskTotal struct {
	TaskID  string `json:"taskId"`
	Name    string `json:"name"`
	Seconds int64  `json:"seconds"`
}

type Report struct {
	Totals       []TaskTotal `json:"totals"`
	TotalSeconds int64       `json:"totalSeconds"`
}

func Generate(sessions []storage.SessionRecord, cfg *config.Config, from, to time.Time) Report {
	seconds := map[string]int64{}
	for _, s := range sessions {
		start, err := time.ParseInLocation(storage.TimeLayout, s.Start, time.Local)
		if err != nil {
			continue
		}
		day := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, start.Location())
		if day.Before(dateOnly(from)) || day.After(dateOnly(to)) {
			continue
		}
		seconds[s.TaskID] += s.Seconds
	}

	totals := []TaskTotal{}
	var total int64
	for _, task := range cfg.Tasks {
		sec := seconds[task.ID]
		if sec == 0 {
			continue
		}
		totals = append(totals, TaskTotal{TaskID: task.ID, Name: task.Name, Seconds: sec})
		total += sec
	}

	return Report{Totals: totals, TotalSeconds: total}
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func FormatDuration(seconds int64) string {
	hours := seconds / 3600
	minutes := (seconds % 3600) / 60
	return fmt.Sprintf("%dh%dm", hours, minutes)
}

func ExportCSV(w io.Writer, report Report) error {
	writer := csv.NewWriter(w)
	defer writer.Flush()

	if err := writer.Write([]string{"Task", "Hours"}); err != nil {
		return fmt.Errorf("report: write csv header: %w", err)
	}
	for _, t := range report.Totals {
		hours := float64(t.Seconds) / 3600.0
		if err := writer.Write([]string{t.Name, fmt.Sprintf("%.2f", hours)}); err != nil {
			return fmt.Errorf("report: write csv row for %s: %w", t.TaskID, err)
		}
	}
	writer.Flush()
	return writer.Error()
}

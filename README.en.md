# TimeTracker

[Português](README.md) | **English**

Desktop app to track the hours you spend on each project or task. One click on a card
starts the task; switching cards pauses the previous one. Everything stays local: no
account, no cloud.

Built with **Go + Wails v2**. Plain HTML/CSS/JS frontend, no Node and no bundler.

<p align="center">
  <img src="docs/timetrack.png" alt="Task list" width="340">
  <img src="docs/relatorio.png" alt="Report view" width="340">
</p>

## Motivation

If you work on several projects and switch between code, meetings, support and technical
decisions, the end of the day arrives without a real picture of where the effort went.
Without visibility you lose predictability. Spreadsheets depend on manual discipline;
traditional tools add too much friction to the daily routine.

TimeTracker gives you traceability without breaking your flow: one click switches context,
and the day's running total is always visible.

### Design decisions

- **Zero friction beats features.** In a tracking tool, every extra click leads to
  abandonment. Hence: offline, local files, no login.
- **Precision builds trust in the data.** Rounding the daily total to HH:MM made the number
  "jump" on screen. The total is shown with second precision.
- **Architectural simplicity.** Go + Wails v2 with a plain HTML/CSS/JS frontend, no Node and
  no bundler. Backend split by responsibility (config, storage, timer, report), with unit
  tests, JSON persistence and an append-only JSONL history, in a single executable.

## Features

- Color-coded task cards with today's running total (second precision)
- Only one active task at a time
- Always-on-top window; position and size are remembered
- Interruption recovery (power loss or abrupt close) without losing tracked time
- Period report with CSV export
- Data in local files (`data/`): `current.json`, `daily-summary.json`, `sessions.jsonl`

> The UI is currently in Portuguese.

## Configuration

Copy `config.example.json` to `config.json` and edit your tasks:

```json
{ "tasks": [ { "id": "project_a", "name": "Project A", "color": "#2563EB" } ] }
```

If `config.json` does not exist, a default one is created on first launch. The file and
the `data/` folder live next to the executable and are not versioned.

## Build

Requirements: Go 1.25+, WebView2 (already present on Windows 11).

With the Wails CLI (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`):

    wails build

With Go only (the exe has no Windows icon/manifest):

    go build -tags desktop,production -ldflags "-w -s -H windowsgui" -o build/bin/TimeTracker.exe .

## Development

    wails dev      # serves frontend/ straight from disk; reload the window after edits
    go test ./...  # backend tests (config, storage, timer, report)

## Project layout

    main.go, app.go      Wails bindings, window, ticker
    internal/config      config.json loading
    internal/storage     persistence (JSON/JSONL)
    internal/timer       business rules: selection, pause, recovery
    internal/report      period aggregation and CSV
    frontend/            UI (index.html, app.js, styles.css)

## License

MIT

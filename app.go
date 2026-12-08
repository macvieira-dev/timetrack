// app.go
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"timetrack/internal/appstate"
	"timetrack/internal/config"
	"timetrack/internal/report"
	"timetrack/internal/storage"
	"timetrack/internal/timer"
)

const tickInterval = 60 * time.Second

type App struct {
	ctx             context.Context
	configPath      string
	dataDir         string
	windowStatePath string
	baseDirErr      error
	cfg             *config.Config
	svc             *timer.Service
	recoveryInfo    timer.RecoveryInfo
}

func NewApp() *App {
	baseDir, err := exeDir()
	return &App{
		configPath:      filepath.Join(baseDir, "config.json"),
		dataDir:         filepath.Join(baseDir, "data"),
		windowStatePath: filepath.Join(baseDir, "data", "window-state.json"),
		baseDirErr:      err,
	}
}

// exeDir resolves the directory containing the running executable, so
// config.json/data/ are found next to the .exe regardless of the process's
// working directory — a double-click sets CWD to the exe's folder, but a
// pinned shortcut's "Start in" (or any other launcher) may not.
func exeDir() (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return ".", fmt.Errorf("app: resolve executable path: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exePath); err == nil {
		exePath = resolved
	}
	return filepath.Dir(exePath), nil
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	if a.baseDirErr != nil {
		runtime.LogErrorf(ctx, "app: resolve exe dir, falling back to cwd: %v", a.baseDirErr)
	}

	if err := config.EnsureDefault(a.configPath); err != nil {
		runtime.LogErrorf(ctx, "config: ensure default: %v", err)
	}
	cfg, err := config.Load(a.configPath)
	if err != nil {
		runtime.LogErrorf(ctx, "config: load: %v", err)
		cfg = &config.DefaultConfig
	}
	a.cfg = cfg

	if err := storage.EnsureDataFiles(a.dataDir); err != nil {
		runtime.LogErrorf(ctx, "storage: ensure data files: %v", err)
	}

	a.svc = timer.NewService(a.dataDir, timer.RealClock{})
	info, err := a.svc.LoadOnStartup()
	if err != nil {
		runtime.LogErrorf(ctx, "timer: load on startup: %v", err)
	}
	a.recoveryInfo = info

	if ws, err := storage.LoadWindowState(a.windowStatePath); err != nil {
		runtime.LogErrorf(ctx, "window state: load on startup: %v", err)
	} else if ws != nil {
		runtime.WindowSetPosition(ctx, ws.X, ws.Y)
		runtime.WindowSetSize(ctx, ws.Width, ws.Height)
	}

	go a.runTicker(ctx)
}

func (a *App) runTicker(ctx context.Context) {
	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := a.svc.Tick(); err != nil {
				runtime.LogErrorf(ctx, "timer: tick: %v", err)
				continue
			}
			state, err := a.GetState()
			if err != nil {
				runtime.LogErrorf(ctx, "timer: get state after tick: %v", err)
				continue
			}
			runtime.EventsEmit(ctx, "state-updated", state)
		}
	}
}

func (a *App) beforeClose(ctx context.Context) bool {
	x, y := runtime.WindowGetPosition(ctx)
	width, height := runtime.WindowGetSize(ctx)
	ws := storage.WindowState{X: x, Y: y, Width: width, Height: height}
	if err := storage.SaveWindowState(a.windowStatePath, ws); err != nil {
		runtime.LogErrorf(ctx, "window state: save on close: %v", err)
	}

	if err := a.svc.Pause(); err != nil {
		runtime.LogErrorf(ctx, "timer: finalize session on close: %v", err)
	}

	return false
}

func (a *App) GetConfig() config.Config {
	return *a.cfg
}

func (a *App) GetState() (appstate.StateDTO, error) {
	cur, today, err := a.svc.Snapshot()
	if err != nil {
		return appstate.StateDTO{}, fmt.Errorf("app: get state: %w", err)
	}
	return appstate.StateDTO{Current: cur, TodaySeconds: today}, nil
}

func (a *App) GetRecoveryInfo() timer.RecoveryInfo {
	return a.recoveryInfo
}

func (a *App) SelectTask(taskID string) error {
	return a.svc.SelectTask(taskID)
}

func (a *App) Pause() error {
	return a.svc.Pause()
}

func (a *App) ResolveRecovery(discard bool) error {
	if err := a.svc.ResolveRecovery(discard); err != nil {
		return err
	}
	a.recoveryInfo = timer.RecoveryInfo{}
	return nil
}

func (a *App) GetReport(from, to string) (report.Report, error) {
	fromT, err := time.ParseInLocation("2006-01-02", from, time.Local)
	if err != nil {
		return report.Report{}, fmt.Errorf("app: parse from date: %w", err)
	}
	toT, err := time.ParseInLocation("2006-01-02", to, time.Local)
	if err != nil {
		return report.Report{}, fmt.Errorf("app: parse to date: %w", err)
	}

	sessions, err := storage.LoadSessions(filepath.Join(a.dataDir, "sessions.jsonl"))
	if err != nil {
		return report.Report{}, fmt.Errorf("app: load sessions: %w", err)
	}

	return report.Generate(sessions, a.cfg, fromT, toT), nil
}

func (a *App) ExportReportCSV(from, to string) error {
	rep, err := a.GetReport(from, to)
	if err != nil {
		return err
	}

	dest, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: fmt.Sprintf("timetracker-%s-a-%s.csv", from, to),
		Filters: []runtime.FileFilter{
			{DisplayName: "CSV (*.csv)", Pattern: "*.csv"},
		},
	})
	if err != nil {
		return fmt.Errorf("app: save dialog: %w", err)
	}
	if dest == "" {
		return nil // usuário cancelou
	}

	f, err := createFile(dest)
	if err != nil {
		return fmt.Errorf("app: create csv file: %w", err)
	}
	defer f.Close()

	return report.ExportCSV(f, rep)
}

func createFile(path string) (*os.File, error) {
	return os.Create(path)
}

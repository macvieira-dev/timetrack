// internal/timer/service_test.go
package timer

import (
	"path/filepath"
	"testing"
	"time"

	"timetrack/internal/storage"
)

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

func (c *fakeClock) advance(d time.Duration) { c.now = c.now.Add(d) }

func newTestService(t *testing.T) (*Service, *fakeClock, string) {
	t.Helper()
	dir := t.TempDir()
	clock := &fakeClock{now: mustParse("2026-09-21T09:00:00")}
	svc := NewService(dir, clock)
	return svc, clock, dir
}

func mustParse(s string) time.Time {
	t, err := time.ParseInLocation(storage.TimeLayout, s, time.Local)
	if err != nil {
		panic(err)
	}
	return t
}

func TestSelectTask_CreatesDataDirWhenMissing(t *testing.T) {
	// Simula um install limpo: só o executável, sem data/ ainda criado (o
	// repo só "funciona" hoje por causa do data/.gitkeep commitado).
	dir := filepath.Join(t.TempDir(), "data")
	clock := &fakeClock{now: mustParse("2026-09-21T09:00:00")}
	svc := NewService(dir, clock)

	if _, err := svc.LoadOnStartup(); err != nil {
		t.Fatalf("unexpected error on LoadOnStartup against missing dir: %v", err)
	}
	if err := svc.SelectTask("erp"); err != nil {
		t.Fatalf("SelectTask should create the data dir on demand, got error: %v", err)
	}

	cur, _, err := svc.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if cur == nil || cur.TaskID != "erp" || cur.Status != "running" {
		t.Fatalf("unexpected current state: %+v", cur)
	}
}

func TestLoadOnStartup_NoCurrentFile(t *testing.T) {
	svc, _, _ := newTestService(t)
	info, err := svc.LoadOnStartup()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Interrupted {
		t.Fatalf("expected no interruption, got %+v", info)
	}
}

func TestSelectTask_StartsRunningState(t *testing.T) {
	svc, _, _ := newTestService(t)
	if _, err := svc.LoadOnStartup(); err != nil {
		t.Fatal(err)
	}

	if err := svc.SelectTask("erp"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cur, _, err := svc.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if cur == nil || cur.TaskID != "erp" || cur.Status != "running" {
		t.Fatalf("unexpected current state: %+v", cur)
	}
}

func TestTick_AccumulatesDailySummary(t *testing.T) {
	svc, clock, dir := newTestService(t)
	if _, err := svc.LoadOnStartup(); err != nil {
		t.Fatal(err)
	}
	if err := svc.SelectTask("erp"); err != nil {
		t.Fatal(err)
	}

	clock.advance(60 * time.Second)
	if err := svc.Tick(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	daily, err := storage.LoadDailySummary(filepath.Join(dir, "daily-summary.json"))
	if err != nil {
		t.Fatal(err)
	}
	if daily["2026-09-21"]["erp"] != 60 {
		t.Fatalf("expected 60s accumulated, got %+v", daily)
	}

	clock.advance(60 * time.Second)
	if err := svc.Tick(); err != nil {
		t.Fatal(err)
	}
	daily, err = storage.LoadDailySummary(filepath.Join(dir, "daily-summary.json"))
	if err != nil {
		t.Fatal(err)
	}
	if daily["2026-09-21"]["erp"] != 120 {
		t.Fatalf("expected 120s accumulated after second tick, got %+v", daily)
	}
}

func TestTick_NoOpWhenNoTaskActive(t *testing.T) {
	svc, clock, _ := newTestService(t)
	if _, err := svc.LoadOnStartup(); err != nil {
		t.Fatal(err)
	}
	clock.advance(60 * time.Second)
	if err := svc.Tick(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	cur, _, err := svc.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if cur != nil {
		t.Fatalf("expected nil current state, got %+v", cur)
	}
}

func TestSelectTask_SwitchingFinalizesPreviousSession(t *testing.T) {
	svc, clock, dir := newTestService(t)
	if _, err := svc.LoadOnStartup(); err != nil {
		t.Fatal(err)
	}
	if err := svc.SelectTask("erp"); err != nil {
		t.Fatal(err)
	}

	clock.advance(90 * time.Second) // 1 tick de 60s + 30s de resto não flushado
	if err := svc.Tick(); err != nil {
		t.Fatal(err)
	}

	clock.advance(30 * time.Second) // total 120s desde o start
	if err := svc.SelectTask("crm"); err != nil {
		t.Fatalf("unexpected error switching task: %v", err)
	}

	daily, err := storage.LoadDailySummary(filepath.Join(dir, "daily-summary.json"))
	if err != nil {
		t.Fatal(err)
	}
	if daily["2026-09-21"]["erp"] != 120 {
		t.Fatalf("expected 120s total for erp (60 do tick + 60 do resto), got %+v", daily)
	}

	sessions, err := storage.LoadSessions(filepath.Join(dir, "sessions.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session recorded, got %d: %+v", len(sessions), sessions)
	}
	if sessions[0].TaskID != "erp" || sessions[0].Seconds != 120 {
		t.Fatalf("unexpected session: %+v", sessions[0])
	}

	cur, _, err := svc.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if cur == nil || cur.TaskID != "crm" || cur.Status != "running" {
		t.Fatalf("expected crm running, got %+v", cur)
	}
}

func TestPause_FinalizesSessionAndClearsActiveTask(t *testing.T) {
	svc, clock, dir := newTestService(t)
	if _, err := svc.LoadOnStartup(); err != nil {
		t.Fatal(err)
	}
	if err := svc.SelectTask("erp"); err != nil {
		t.Fatal(err)
	}
	clock.advance(45 * time.Second)

	if err := svc.Pause(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cur, _, err := svc.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if cur == nil || cur.Status != "paused" || cur.TaskID != "" {
		t.Fatalf("expected paused/empty state, got %+v", cur)
	}

	sessions, err := storage.LoadSessions(filepath.Join(dir, "sessions.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 1 || sessions[0].Seconds != 45 {
		t.Fatalf("expected 1 session of 45s, got %+v", sessions)
	}
}

func TestPause_NoOpWhenNothingRunning(t *testing.T) {
	svc, _, _ := newTestService(t)
	if _, err := svc.LoadOnStartup(); err != nil {
		t.Fatal(err)
	}
	if err := svc.Pause(); err != nil {
		t.Fatalf("expected no-op, got error: %v", err)
	}
}

func TestLoadOnStartup_ShortGap_ResumesSeamlessly(t *testing.T) {
	dir := t.TempDir()
	clock := &fakeClock{now: mustParse("2026-09-21T09:00:00")}
	svc := NewService(dir, clock)
	if _, err := svc.LoadOnStartup(); err != nil {
		t.Fatal(err)
	}
	if err := svc.SelectTask("erp"); err != nil {
		t.Fatal(err)
	}
	clock.advance(60 * time.Second)
	if err := svc.Tick(); err != nil {
		t.Fatal(err)
	}

	// Simula reinício do app: nova instância de Service sobre o mesmo dataDir,
	// com um gap de 2 minutos (menor que o limite de 5 minutos do SPEC).
	clock.advance(2 * time.Minute)
	svc2 := NewService(dir, clock)
	info, err := svc2.LoadOnStartup()
	if err != nil {
		t.Fatal(err)
	}
	if info.Interrupted {
		t.Fatalf("expected seamless resume, got interrupted=%+v", info)
	}
}

func TestLoadOnStartup_LongGap_ReportsInterruption(t *testing.T) {
	dir := t.TempDir()
	clock := &fakeClock{now: mustParse("2026-09-21T09:00:00")}
	svc := NewService(dir, clock)
	if _, err := svc.LoadOnStartup(); err != nil {
		t.Fatal(err)
	}
	if err := svc.SelectTask("erp"); err != nil {
		t.Fatal(err)
	}
	clock.advance(60 * time.Second)
	if err := svc.Tick(); err != nil {
		t.Fatal(err)
	}

	clock.advance(10 * time.Minute) // gap > 5 minutos
	svc2 := NewService(dir, clock)
	info, err := svc2.LoadOnStartup()
	if err != nil {
		t.Fatal(err)
	}
	if !info.Interrupted || info.TaskID != "erp" {
		t.Fatalf("expected interruption for erp, got %+v", info)
	}
}

func TestResolveRecovery_Discard_ClosesSessionAtLastUpdate(t *testing.T) {
	dir := t.TempDir()
	clock := &fakeClock{now: mustParse("2026-09-21T09:00:00")}
	svc := NewService(dir, clock)
	if _, err := svc.LoadOnStartup(); err != nil {
		t.Fatal(err)
	}
	if err := svc.SelectTask("erp"); err != nil {
		t.Fatal(err)
	}
	clock.advance(60 * time.Second)
	if err := svc.Tick(); err != nil {
		t.Fatal(err)
	}

	clock.advance(10 * time.Minute)
	svc2 := NewService(dir, clock)
	info, err := svc2.LoadOnStartup()
	if err != nil {
		t.Fatal(err)
	}
	if !info.Interrupted {
		t.Fatal("expected interruption")
	}

	if err := svc2.ResolveRecovery(true); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	sessions, err := storage.LoadSessions(filepath.Join(dir, "sessions.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 1 || sessions[0].Seconds != 60 {
		t.Fatalf("expected session closed at lastUpdate (60s), got %+v", sessions)
	}

	cur, _, err := svc2.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if cur == nil || cur.Status != "paused" {
		t.Fatalf("expected paused state after discard, got %+v", cur)
	}
}

func TestTick_NoOpWhilePendingRecovery(t *testing.T) {
	dir := t.TempDir()
	clock := &fakeClock{now: mustParse("2026-09-21T09:00:00")}
	svc := NewService(dir, clock)
	if _, err := svc.LoadOnStartup(); err != nil {
		t.Fatal(err)
	}
	if err := svc.SelectTask("erp"); err != nil {
		t.Fatal(err)
	}
	clock.advance(60 * time.Second)
	if err := svc.Tick(); err != nil {
		t.Fatal(err)
	}

	clock.advance(10 * time.Minute) // gap > 5 minutos
	svc2 := NewService(dir, clock)
	info, err := svc2.LoadOnStartup()
	if err != nil {
		t.Fatal(err)
	}
	if !info.Interrupted {
		t.Fatal("expected interruption")
	}

	dailyPath := filepath.Join(dir, "daily-summary.json")
	before, err := storage.LoadDailySummary(dailyPath)
	if err != nil {
		t.Fatal(err)
	}

	// Usuário não respondeu ao diálogo de recuperação ainda; o ticker de
	// 60s do app.go dispara mesmo assim. Tick() não pode bancar o gap nem
	// avançar lastUpdate, senão "Descartar período" perde o efeito.
	if err := svc2.Tick(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	after, err := storage.LoadDailySummary(dailyPath)
	if err != nil {
		t.Fatal(err)
	}
	if after["2026-09-21"]["erp"] != before["2026-09-21"]["erp"] {
		t.Fatalf("Tick() during pending recovery must not modify daily-summary.json: before=%+v after=%+v", before, after)
	}

	curBefore, _, err := svc2.Snapshot()
	if err != nil {
		t.Fatal(err)
	}

	// Resolve como "Descartar período": a sessão deve fechar no lastUpdate
	// antigo (60s), não em algo inflado pelo Tick() acima.
	if err := svc2.ResolveRecovery(true); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	sessions, err := storage.LoadSessions(filepath.Join(dir, "sessions.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 1 || sessions[0].Seconds != 60 {
		t.Fatalf("expected session closed at stale lastUpdate (60s), got %+v (lastUpdate before discard: %s)", sessions, curBefore.LastUpdate)
	}
}

func TestResolveRecovery_Continue_KeepsTaskRunning(t *testing.T) {
	dir := t.TempDir()
	clock := &fakeClock{now: mustParse("2026-09-21T09:00:00")}
	svc := NewService(dir, clock)
	if _, err := svc.LoadOnStartup(); err != nil {
		t.Fatal(err)
	}
	if err := svc.SelectTask("erp"); err != nil {
		t.Fatal(err)
	}
	clock.advance(60 * time.Second)
	if err := svc.Tick(); err != nil {
		t.Fatal(err)
	}

	clock.advance(10 * time.Minute)
	svc2 := NewService(dir, clock)
	if _, err := svc2.LoadOnStartup(); err != nil {
		t.Fatal(err)
	}

	if err := svc2.ResolveRecovery(false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cur, _, err := svc2.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if cur == nil || cur.Status != "running" || cur.TaskID != "erp" {
		t.Fatalf("expected erp still running, got %+v", cur)
	}
}

func TestSnapshot_ActiveTaskExcludesOwnUnflushedSecondsFromToday(t *testing.T) {
	svc, clock, _ := newTestService(t)
	if _, err := svc.LoadOnStartup(); err != nil {
		t.Fatal(err)
	}
	if err := svc.SelectTask("erp"); err != nil {
		t.Fatal(err)
	}

	clock.advance(30 * time.Second) // no tick yet, nothing flushed
	_, today, err := svc.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if today["erp"] != 0 {
		t.Fatalf("expected erp's own unflushed session to be excluded (0), got %d", today["erp"])
	}
}

func TestSnapshot_SwitchingBackToPreviousTask_ShowsPriorSessionBaseline(t *testing.T) {
	svc, clock, _ := newTestService(t)
	if _, err := svc.LoadOnStartup(); err != nil {
		t.Fatal(err)
	}

	// Sessão 1: erp por 5 minutos, finalizada ao trocar pra crm.
	if err := svc.SelectTask("erp"); err != nil {
		t.Fatal(err)
	}
	clock.advance(5 * time.Minute)
	if err := svc.SelectTask("crm"); err != nil {
		t.Fatal(err)
	}
	clock.advance(3 * time.Minute)

	// Volta pra erp: nova sessão, flushedSeconds reseta a 0 pra ela.
	if err := svc.SelectTask("erp"); err != nil {
		t.Fatal(err)
	}
	clock.advance(2 * time.Minute) // 2min já passados nesta 2a sessão de erp, sem tick ainda

	_, today, err := svc.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	// erp: a 1a sessão (300s) já finalizada deve aparecer — é a base que o
	// frontend soma ao elapsed ao vivo da 2a sessão. Sem o fix, isso vinha 0
	// (o "Hoje" antigo "sumia" ao voltar pra uma tarefa já trabalhada hoje).
	if today["erp"] != 300 {
		t.Fatalf("expected erp baseline 300 (1st finalized session), got %d", today["erp"])
	}
	// crm: não é a tarefa ativa, deve mostrar o total normal já flushado.
	if today["crm"] != 180 {
		t.Fatalf("expected crm 180 (fully finalized), got %d", today["crm"])
	}
}

func TestSnapshot_AfterAppRestart_ShowsHistoricalTotalsWithNothingRunning(t *testing.T) {
	dir := t.TempDir()
	clock := &fakeClock{now: mustParse("2026-09-21T09:00:00")}
	svc := NewService(dir, clock)
	if _, err := svc.LoadOnStartup(); err != nil {
		t.Fatal(err)
	}

	// Trabalha um pouco em duas tarefas e fecha o app (Pause finaliza a
	// sessão em progresso, como beforeClose faz na aplicação real).
	if err := svc.SelectTask("erp"); err != nil {
		t.Fatal(err)
	}
	clock.advance(45 * time.Second)
	if err := svc.SelectTask("crm"); err != nil {
		t.Fatal(err)
	}
	clock.advance(20 * time.Second)
	if err := svc.Pause(); err != nil {
		t.Fatal(err)
	}

	// Simula reabrir o app: nova instância de Service sobre o mesmo dataDir.
	svc2 := NewService(dir, clock)
	if _, err := svc2.LoadOnStartup(); err != nil {
		t.Fatal(err)
	}

	cur, today, err := svc2.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if cur != nil && cur.Status == "running" {
		t.Fatalf("expected nothing running after a clean restart, got %+v", cur)
	}
	if today["erp"] != 45 {
		t.Errorf("expected erp=45 on restart, got %d (todaySeconds=%+v)", today["erp"], today)
	}
	if today["crm"] != 20 {
		t.Errorf("expected crm=20 on restart, got %d (todaySeconds=%+v)", today["crm"], today)
	}
}

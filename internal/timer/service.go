// internal/timer/service.go
package timer

import (
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"timetrack/internal/storage"
)

type Clock interface {
	Now() time.Time
}

type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now() }

const interruptionThreshold = 5 * time.Minute

type RecoveryInfo struct {
	Interrupted bool   `json:"interrupted"`
	TaskID      string `json:"taskId"`
	LastUpdate  string `json:"lastUpdate"`
}

type Service struct {
	mu              sync.Mutex
	currentPath     string
	dailyPath       string
	sessionsPath    string
	clock           Clock
	current         *storage.CurrentState
	flushedSeconds  int64
	pendingRecovery bool
}

func NewService(dataDir string, clock Clock) *Service {
	return &Service{
		currentPath:  filepath.Join(dataDir, "current.json"),
		dailyPath:    filepath.Join(dataDir, "daily-summary.json"),
		sessionsPath: filepath.Join(dataDir, "sessions.jsonl"),
		clock:        clock,
	}
}

func (s *Service) LoadOnStartup() (RecoveryInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cur, err := storage.LoadCurrent(s.currentPath)
	if err != nil {
		return RecoveryInfo{}, fmt.Errorf("timer: load current on startup: %w", err)
	}
	s.current = cur
	s.flushedSeconds = 0

	if cur == nil || cur.Status != "running" {
		return RecoveryInfo{}, nil
	}

	start, err := time.ParseInLocation(storage.TimeLayout, cur.StartTime, time.Local)
	if err != nil {
		return RecoveryInfo{}, fmt.Errorf("timer: parse startTime: %w", err)
	}
	lastUpdate, err := time.ParseInLocation(storage.TimeLayout, cur.LastUpdate, time.Local)
	if err != nil {
		return RecoveryInfo{}, fmt.Errorf("timer: parse lastUpdate: %w", err)
	}
	s.flushedSeconds = int64(lastUpdate.Sub(start).Seconds())

	gap := s.clock.Now().Sub(lastUpdate)
	if gap > interruptionThreshold {
		s.pendingRecovery = true
		return RecoveryInfo{Interrupted: true, TaskID: cur.TaskID, LastUpdate: cur.LastUpdate}, nil
	}
	return RecoveryInfo{}, nil
}

func (s *Service) SelectTask(taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.clock.Now()
	if s.current != nil && s.current.Status == "running" {
		if err := s.finalizeSessionLocked(now); err != nil {
			return err
		}
	}

	s.current = &storage.CurrentState{
		TaskID:     taskID,
		StartTime:  now.Format(storage.TimeLayout),
		LastUpdate: now.Format(storage.TimeLayout),
		Status:     "running",
	}
	s.flushedSeconds = 0
	return storage.SaveCurrent(s.currentPath, s.current)
}

func (s *Service) Pause() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.current == nil || s.current.Status != "running" {
		return nil
	}
	now := s.clock.Now()
	if err := s.finalizeSessionLocked(now); err != nil {
		return err
	}
	s.current = &storage.CurrentState{
		LastUpdate: now.Format(storage.TimeLayout),
		Status:     "paused",
	}
	s.flushedSeconds = 0
	return storage.SaveCurrent(s.currentPath, s.current)
}

func (s *Service) Tick() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.pendingRecovery {
		// Uma recuperação de interrupção ainda não foi resolvida pelo
		// usuário; não bancar o gap nem avançar lastUpdate enquanto isso
		// (ver ResolveRecovery), senão "Descartar período" perde o efeito.
		return nil
	}

	if s.current == nil || s.current.Status != "running" {
		return nil
	}

	start, err := time.ParseInLocation(storage.TimeLayout, s.current.StartTime, time.Local)
	if err != nil {
		return fmt.Errorf("timer: parse startTime on tick: %w", err)
	}
	now := s.clock.Now()
	totalWhole := int64(now.Sub(start).Seconds())
	toAdd := totalWhole - s.flushedSeconds
	if toAdd > 0 {
		daily, err := storage.LoadDailySummary(s.dailyPath)
		if err != nil {
			return fmt.Errorf("timer: load daily summary on tick: %w", err)
		}
		daily.AddSeconds(start.Format("2006-01-02"), s.current.TaskID, toAdd)
		if err := storage.SaveDailySummary(s.dailyPath, daily); err != nil {
			return fmt.Errorf("timer: save daily summary on tick: %w", err)
		}
		s.flushedSeconds = totalWhole
	}

	s.current.LastUpdate = now.Format(storage.TimeLayout)
	return storage.SaveCurrent(s.currentPath, s.current)
}

func (s *Service) ResolveRecovery(discard bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.pendingRecovery = false

	if s.current == nil {
		return nil
	}

	if discard {
		lastUpdate, err := time.ParseInLocation(storage.TimeLayout, s.current.LastUpdate, time.Local)
		if err != nil {
			return fmt.Errorf("timer: parse lastUpdate on discard: %w", err)
		}
		if err := s.finalizeSessionLocked(lastUpdate); err != nil {
			return err
		}
		s.current = &storage.CurrentState{
			LastUpdate: s.clock.Now().Format(storage.TimeLayout),
			Status:     "paused",
		}
		s.flushedSeconds = 0
		return storage.SaveCurrent(s.currentPath, s.current)
	}

	s.current.LastUpdate = s.clock.Now().Format(storage.TimeLayout)
	return storage.SaveCurrent(s.currentPath, s.current)
}

func (s *Service) Snapshot() (*storage.CurrentState, map[string]int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var curCopy *storage.CurrentState
	if s.current != nil {
		c := *s.current
		curCopy = &c
	}

	today := s.clock.Now().Format("2006-01-02")
	daily, err := storage.LoadDailySummary(s.dailyPath)
	if err != nil {
		return nil, nil, fmt.Errorf("timer: load daily summary on snapshot: %w", err)
	}
	todayMap := map[string]int64{}
	for taskID, seconds := range daily[today] {
		todayMap[taskID] = seconds
	}

	// Para a tarefa ativa, o valor devolvido aqui exclui o que a própria
	// sessão em andamento já flushou — sobra só o total de sessões
	// anteriores dessa tarefa hoje. O frontend soma de volta o elapsed
	// completo da sessão atual (now - startTime) pra montar um total ao
	// vivo, contando segundo a segundo, sem duplicar o que o próximo Tick
	// ainda vai persistir. Sem isso, trocar de tarefa e voltar pra uma já
	// trabalhada hoje faz o card ativo mostrar só o tempo da sessão nova
	// (voltando a 00:00:00), dando a impressão de que o "Hoje" anterior
	// sumiu — ele está intacto em disco, só não aparecia.
	if curCopy != nil && curCopy.Status == "running" {
		todayMap[curCopy.TaskID] -= s.flushedSeconds
	}

	return curCopy, todayMap, nil
}

// finalizeSessionLocked fecha a sessão em progresso em `until`, gravando o
// resto não flushado no daily-summary e o registro completo em sessions.jsonl.
// O chamador já deve segurar s.mu.
func (s *Service) finalizeSessionLocked(until time.Time) error {
	start, err := time.ParseInLocation(storage.TimeLayout, s.current.StartTime, time.Local)
	if err != nil {
		return fmt.Errorf("timer: parse startTime on finalize: %w", err)
	}
	totalWhole := int64(until.Sub(start).Seconds())
	toAdd := totalWhole - s.flushedSeconds
	if toAdd > 0 {
		daily, err := storage.LoadDailySummary(s.dailyPath)
		if err != nil {
			return fmt.Errorf("timer: load daily summary on finalize: %w", err)
		}
		daily.AddSeconds(start.Format("2006-01-02"), s.current.TaskID, toAdd)
		if err := storage.SaveDailySummary(s.dailyPath, daily); err != nil {
			return fmt.Errorf("timer: save daily summary on finalize: %w", err)
		}
	}

	record := storage.SessionRecord{
		TaskID:  s.current.TaskID,
		Start:   s.current.StartTime,
		End:     until.Format(storage.TimeLayout),
		Seconds: totalWhole,
	}
	if err := storage.AppendSession(s.sessionsPath, record); err != nil {
		return fmt.Errorf("timer: append session on finalize: %w", err)
	}
	return nil
}

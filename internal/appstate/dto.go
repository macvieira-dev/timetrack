// internal/appstate/dto.go
package appstate

import "timetrack/internal/storage"

type StateDTO struct {
	Current      *storage.CurrentState `json:"current"`
	TodaySeconds map[string]int64      `json:"todaySeconds"`
}

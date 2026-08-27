package model

import (
	"strings"
	"time"
)

const (
	WarmupStatusPending   = "pending"
	WarmupStatusRunning   = "running"
	WarmupStatusCompleted = "completed"
	WarmupStatusFailed    = "failed"
)

type CacheWarmup struct {
	ID          string    `json:"id"`
	NamespaceID string    `json:"namespace_id"`
	Pattern     string    `json:"pattern"`
	Status      string    `json:"status"`
	Progress    int       `json:"progress"`
	Result      string    `json:"result"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (w *CacheWarmup) Validate() error {
	w.Pattern = strings.TrimSpace(w.Pattern)
	if w.NamespaceID == "" {
		return NewValidationError("namespace_id", "命名空间 ID 不能为空")
	}
	if w.Pattern == "" {
		return NewValidationError("pattern", "预热模式不能为空")
	}
	if w.Status == "" {
		w.Status = WarmupStatusPending
	}
	valid := false
	for _, s := range []string{WarmupStatusPending, WarmupStatusRunning, WarmupStatusCompleted, WarmupStatusFailed} {
		if w.Status == s {
			valid = true
			break
		}
	}
	if !valid {
		return NewValidationError("status", "预热状态不合法")
	}
	if w.Progress < 0 || w.Progress > 100 {
		return NewValidationError("progress", "进度必须在 0-100 之间")
	}
	return nil
}

type CacheWarmupFilter struct {
	NamespaceID string
	Status      string
	Keyword     string
}

func (f CacheWarmupFilter) Match(w *CacheWarmup) bool {
	if f.NamespaceID != "" && w.NamespaceID != f.NamespaceID {
		return false
	}
	if f.Status != "" && w.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(w.Pattern), k) {
			return false
		}
	}
	return true
}

var warmupTransitions = map[string]map[string]bool{
	WarmupStatusPending:   {WarmupStatusRunning: true, WarmupStatusFailed: true},
	WarmupStatusRunning:   {WarmupStatusCompleted: true, WarmupStatusFailed: true},
	WarmupStatusCompleted: {},
	WarmupStatusFailed:    {WarmupStatusPending: true},
}

func WarmupCanTransition(from, to string) bool {
	if m, ok := warmupTransitions[from]; ok {
		return m[to]
	}
	return false
}

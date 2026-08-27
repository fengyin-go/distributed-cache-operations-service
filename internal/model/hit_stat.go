package model

import (
	"time"
)

type HitStat struct {
	ID            string    `json:"id"`
	NamespaceID   string    `json:"namespace_id"`
	WindowStart   time.Time `json:"window_start"`
	Hits          int       `json:"hits"`
	Misses        int       `json:"misses"`
	HitRate       float64   `json:"hit_rate"`
	CreatedAt     time.Time `json:"created_at"`
}

func (h *HitStat) Validate() error {
	if h.NamespaceID == "" {
		return NewValidationError("namespace_id", "命名空间 ID 不能为空")
	}
	if h.Hits < 0 {
		return NewValidationError("hits", "命中次数不能为负数")
	}
	if h.Misses < 0 {
		return NewValidationError("misses", "未命中次数不能为负数")
	}
	return nil
}

func (h *HitStat) ComputeHitRate() {
	total := h.Hits + h.Misses
	if total == 0 {
		h.HitRate = 0
		return
	}
	h.HitRate = float64(h.Hits) / float64(total)
}

type HitStatFilter struct {
	NamespaceID string
	WindowFrom  time.Time
	WindowTo    time.Time
}

func (f HitStatFilter) Match(h *HitStat) bool {
	if f.NamespaceID != "" && h.NamespaceID != f.NamespaceID {
		return false
	}
	if !f.WindowFrom.IsZero() && h.WindowStart.Before(f.WindowFrom) {
		return false
	}
	if !f.WindowTo.IsZero() && h.WindowStart.After(f.WindowTo) {
		return false
	}
	return true
}

type HitStatSummary struct {
	NamespaceID string  `json:"namespace_id"`
	TotalHits   int     `json:"total_hits"`
	TotalMisses int     `json:"total_misses"`
	AvgHitRate  float64 `json:"avg_hit_rate"`
}

func (s *HitStatSummary) ComputeAvg() {
	total := s.TotalHits + s.TotalMisses
	if total == 0 {
		s.AvgHitRate = 0
		return
	}
	s.AvgHitRate = float64(s.TotalHits) / float64(total)
}

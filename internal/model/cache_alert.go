package model

import (
	"strings"
	"time"
)

const (
	AlertTypeHitRateLow = "hit_rate_low"
	AlertTypeMemoryHigh = "memory_high"
	AlertTypeNodeDown   = "node_down"
)

const (
	AlertStatusActive   = "active"
	AlertStatusResolved = "resolved"
)

type CacheAlert struct {
	ID           string    `json:"id"`
	NamespaceID  string    `json:"namespace_id"`
	AlertType    string    `json:"alert_type"`
	Threshold    float64   `json:"threshold"`
	CurrentValue float64   `json:"current_value"`
	Status       string    `json:"status"`
	Message      string    `json:"message"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (a *CacheAlert) Validate() error {
	a.AlertType = strings.TrimSpace(a.AlertType)
	if a.NamespaceID == "" {
		return NewValidationError("namespace_id", "命名空间 ID 不能为空")
	}
	if a.AlertType == "" {
		return NewValidationError("alert_type", "告警类型不能为空")
	}
	valid := false
	for _, t := range []string{AlertTypeHitRateLow, AlertTypeMemoryHigh, AlertTypeNodeDown} {
		if a.AlertType == t {
			valid = true
			break
		}
	}
	if !valid {
		return NewValidationError("alert_type", "告警类型不合法")
	}
	if a.Status == "" {
		a.Status = AlertStatusActive
	}
	if a.Status != AlertStatusActive && a.Status != AlertStatusResolved {
		return NewValidationError("status", "告警状态不合法")
	}
	if a.Threshold < 0 {
		return NewValidationError("threshold", "阈值不能为负数")
	}
	return nil
}

type CacheAlertFilter struct {
	NamespaceID string
	AlertType   string
	Status      string
}

func (f CacheAlertFilter) Match(a *CacheAlert) bool {
	if f.NamespaceID != "" && a.NamespaceID != f.NamespaceID {
		return false
	}
	if f.AlertType != "" && a.AlertType != f.AlertType {
		return false
	}
	if f.Status != "" && a.Status != f.Status {
		return false
	}
	return true
}

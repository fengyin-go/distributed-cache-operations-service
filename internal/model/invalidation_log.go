package model

import (
	"strings"
	"time"
)

const (
	InvalidationReasonExpired = "expired"
	InvalidationReasonEvicted = "evicted"
	InvalidationReasonManual  = "manual"
)

type InvalidationLog struct {
	ID          string    `json:"id"`
	EntryID     string    `json:"entry_id"`
	NamespaceID string    `json:"namespace_id"`
	Reason      string    `json:"reason"`
	At          time.Time `json:"at"`
}

func (l *InvalidationLog) Validate() error {
	l.Reason = strings.TrimSpace(l.Reason)
	if l.EntryID == "" {
		return NewValidationError("entry_id", "条目 ID 不能为空")
	}
	if l.NamespaceID == "" {
		return NewValidationError("namespace_id", "命名空间 ID 不能为空")
	}
	if l.Reason == "" {
		return NewValidationError("reason", "失效原因不能为空")
	}
	valid := false
	for _, r := range []string{InvalidationReasonExpired, InvalidationReasonEvicted, InvalidationReasonManual} {
		if l.Reason == r {
			valid = true
			break
		}
	}
	if !valid {
		return NewValidationError("reason", "失效原因不合法，可选: expired/evicted/manual")
	}
	return nil
}

type InvalidationLogFilter struct {
	NamespaceID string
	Reason      string
}

func (f InvalidationLogFilter) Match(l *InvalidationLog) bool {
	if f.NamespaceID != "" && l.NamespaceID != f.NamespaceID {
		return false
	}
	if f.Reason != "" && l.Reason != f.Reason {
		return false
	}
	return true
}

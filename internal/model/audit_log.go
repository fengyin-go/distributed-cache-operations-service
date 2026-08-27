package model

import (
	"strings"
	"time"
)

const (
	AuditOperationSet    = "set"
	AuditOperationGet    = "get"
	AuditOperationDelete = "delete"
	AuditOperationEvict  = "evict"
	AuditOperationFlush  = "flush"
)

type AuditLog struct {
	ID          string    `json:"id"`
	NamespaceID string    `json:"namespace_id"`
	Operation   string    `json:"operation"`
	Key         string    `json:"key"`
	Detail      string    `json:"detail"`
	At          time.Time `json:"at"`
}

func (a *AuditLog) Validate() error {
	a.Operation = strings.TrimSpace(a.Operation)
	if a.NamespaceID == "" {
		return NewValidationError("namespace_id", "命名空间 ID 不能为空")
	}
	if a.Operation == "" {
		return NewValidationError("operation", "操作类型不能为空")
	}
	valid := false
	for _, op := range []string{AuditOperationSet, AuditOperationGet, AuditOperationDelete, AuditOperationEvict, AuditOperationFlush} {
		if a.Operation == op {
			valid = true
			break
		}
	}
	if !valid {
		return NewValidationError("operation", "操作类型不合法，可选: set/get/delete/evict/flush")
	}
	return nil
}

type AuditLogFilter struct {
	NamespaceID string
	Operation   string
	Keyword     string
}

func (f AuditLogFilter) Match(a *AuditLog) bool {
	if f.NamespaceID != "" && a.NamespaceID != f.NamespaceID {
		return false
	}
	if f.Operation != "" && a.Operation != f.Operation {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(a.Key), k) && !strings.Contains(strings.ToLower(a.Detail), k) {
			return false
		}
	}
	return true
}

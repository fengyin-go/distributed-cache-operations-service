package model

import (
	"strings"
	"time"
)

const (
	NamespaceStatusActive   = "active"
	NamespaceStatusDisabled = "disabled"
)

type Namespace struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Description     string    `json:"description"`
	DefaultTTLSeconds int     `json:"default_ttl_seconds"`
	MaxEntries      int       `json:"max_entries"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (n *Namespace) Validate() error {
	n.Name = strings.TrimSpace(n.Name)
	n.Description = strings.TrimSpace(n.Description)
	if n.Name == "" {
		return NewValidationError("name", "命名空间名称不能为空")
	}
	if len(n.Name) > 64 {
		return NewValidationError("name", "命名空间名称长度不能超过 64")
	}
	if n.DefaultTTLSeconds < 0 {
		return NewValidationError("default_ttl_seconds", "默认 TTL 不能为负数")
	}
	if n.MaxEntries < 0 {
		return NewValidationError("max_entries", "最大条目数不能为负数")
	}
	if n.Status == "" {
		n.Status = NamespaceStatusActive
	}
	if n.Status != NamespaceStatusActive && n.Status != NamespaceStatusDisabled {
		return NewValidationError("status", "命名空间状态不合法")
	}
	return nil
}

type NamespaceFilter struct {
	Status  string
	Keyword string
}

func (f NamespaceFilter) Match(n *Namespace) bool {
	if f.Status != "" && n.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(n.Name), k) {
			return false
		}
	}
	return true
}

var namespaceTransitions = map[string]map[string]bool{
	NamespaceStatusActive:   {NamespaceStatusDisabled: true},
	NamespaceStatusDisabled: {NamespaceStatusActive: true},
}

func NamespaceCanTransition(from, to string) bool {
	if m, ok := namespaceTransitions[from]; ok {
		return m[to]
	}
	return false
}

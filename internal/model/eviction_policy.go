package model

import (
	"strings"
	"time"
)

const (
	EvictionStrategyLRU = "lru"
	EvictionStrategyLFU = "lfu"
	EvictionStrategyFIFO = "fifo"
	EvictionStrategyTTL = "ttl"
)

type EvictionPolicy struct {
	ID         string    `json:"id"`
	NamespaceID string   `json:"namespace_id"`
	Strategy   string    `json:"strategy"`
	MaxEntries int       `json:"max_entries"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (e *EvictionPolicy) Validate() error {
	e.Strategy = strings.TrimSpace(e.Strategy)
	if e.NamespaceID == "" {
		return NewValidationError("namespace_id", "命名空间 ID 不能为空")
	}
	if e.Strategy == "" {
		return NewValidationError("strategy", "淘汰策略不能为空")
	}
	valid := false
	for _, s := range []string{EvictionStrategyLRU, EvictionStrategyLFU, EvictionStrategyFIFO, EvictionStrategyTTL} {
		if e.Strategy == s {
			valid = true
			break
		}
	}
	if !valid {
		return NewValidationError("strategy", "淘汰策略不合法，可选: lru/lfu/fifo/ttl")
	}
	if e.MaxEntries <= 0 {
		return NewValidationError("max_entries", "最大条目数必须大于 0")
	}
	return nil
}

type EvictionPolicyFilter struct {
	NamespaceID string
	Strategy    string
}

func (f EvictionPolicyFilter) Match(e *EvictionPolicy) bool {
	if f.NamespaceID != "" && e.NamespaceID != f.NamespaceID {
		return false
	}
	if f.Strategy != "" && e.Strategy != f.Strategy {
		return false
	}
	return true
}

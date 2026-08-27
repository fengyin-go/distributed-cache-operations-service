package model

import (
	"strings"
	"time"
)

type CacheEntry struct {
	ID          string    `json:"id"`
	NamespaceID string    `json:"namespace_id"`
	Key         string    `json:"key"`
	Value       string    `json:"value"`
	TTLSeconds  int       `json:"ttl_seconds"`
	ExpiresAt   time.Time `json:"expires_at"`
	HitCount    int       `json:"hit_count"`
	SizeBytes   int       `json:"size_bytes"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (e *CacheEntry) Validate() error {
	e.Key = strings.TrimSpace(e.Key)
	if e.NamespaceID == "" {
		return NewValidationError("namespace_id", "命名空间 ID 不能为空")
	}
	if e.Key == "" {
		return NewValidationError("key", "缓存键不能为空")
	}
	if len(e.Key) > 256 {
		return NewValidationError("key", "缓存键长度不能超过 256")
	}
	if e.TTLSeconds < 0 {
		return NewValidationError("ttl_seconds", "TTL 不能为负数")
	}
	if e.SizeBytes < 0 {
		return NewValidationError("size_bytes", "大小不能为负数")
	}
	return nil
}

func (e *CacheEntry) IsExpired() bool {
	return !e.ExpiresAt.IsZero() && time.Now().After(e.ExpiresAt)
}

func (e *CacheEntry) ComputeSize() {
	e.SizeBytes = len(e.Key) + len(e.Value)
}

type CacheEntryFilter struct {
	NamespaceID string
	Keyword     string
	ExpiredOnly bool
}

func (f CacheEntryFilter) Match(e *CacheEntry) bool {
	if f.NamespaceID != "" && e.NamespaceID != f.NamespaceID {
		return false
	}
	if f.ExpiredOnly && !e.IsExpired() {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(e.Key), k) {
			return false
		}
	}
	return true
}

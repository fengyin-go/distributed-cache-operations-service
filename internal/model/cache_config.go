package model

import (
	"strings"
	"time"
)

const (
	ConfigScopeGlobal     = "global"
	ConfigScopeNamespace  = "namespace"
)

type CacheConfig struct {
	ID          string    `json:"id"`
	Scope       string    `json:"scope"`
	NamespaceID string    `json:"namespace_id"`
	Key         string    `json:"key"`
	Value       string    `json:"value"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (c *CacheConfig) Validate() error {
	c.Key = strings.TrimSpace(c.Key)
	c.Value = strings.TrimSpace(c.Value)
	c.Scope = strings.TrimSpace(c.Scope)
	if c.Key == "" {
		return NewValidationError("key", "配置键不能为空")
	}
	if c.Scope == "" {
		c.Scope = ConfigScopeGlobal
	}
	if c.Scope != ConfigScopeGlobal && c.Scope != ConfigScopeNamespace {
		return NewValidationError("scope", "作用域不合法，可选: global/namespace")
	}
	if c.Scope == ConfigScopeNamespace && c.NamespaceID == "" {
		return NewValidationError("namespace_id", "namespace 作用域时命名空间 ID 不能为空")
	}
	return nil
}

type CacheConfigFilter struct {
	Scope       string
	NamespaceID string
	Key         string
}

func (f CacheConfigFilter) Match(c *CacheConfig) bool {
	if f.Scope != "" && c.Scope != f.Scope {
		return false
	}
	if f.NamespaceID != "" && c.NamespaceID != f.NamespaceID {
		return false
	}
	if f.Key != "" && c.Key != f.Key {
		return false
	}
	return true
}

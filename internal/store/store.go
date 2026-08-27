// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"cacheservice/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// Namespace
	CreateNamespace(n *model.Namespace) error
	GetNamespace(id string) (*model.Namespace, error)
	GetNamespaceByName(name string) (*model.Namespace, error)
	ListNamespaces() []*model.Namespace
	UpdateNamespace(n *model.Namespace) error
	DeleteNamespace(id string) error

	// CacheEntry
	CreateCacheEntry(e *model.CacheEntry) error
	GetCacheEntry(id string) (*model.CacheEntry, error)
	GetCacheEntryByKey(namespaceID, key string) (*model.CacheEntry, error)
	ListCacheEntries() []*model.CacheEntry
	ListCacheEntriesByNamespace(namespaceID string) []*model.CacheEntry
	UpdateCacheEntry(e *model.CacheEntry) error
	DeleteCacheEntry(id string) error
	DeleteCacheEntriesByNamespace(namespaceID string) error

	// EvictionPolicy
	CreateEvictionPolicy(e *model.EvictionPolicy) error
	GetEvictionPolicy(id string) (*model.EvictionPolicy, error)
	GetEvictionPolicyByNamespaceID(namespaceID string) (*model.EvictionPolicy, error)
	ListEvictionPolicies() []*model.EvictionPolicy
	UpdateEvictionPolicy(e *model.EvictionPolicy) error
	DeleteEvictionPolicy(id string) error

	// CacheNode
	CreateCacheNode(n *model.CacheNode) error
	GetCacheNode(id string) (*model.CacheNode, error)
	ListCacheNodes() []*model.CacheNode
	UpdateCacheNode(n *model.CacheNode) error
	DeleteCacheNode(id string) error

	// HitStat
	CreateHitStat(h *model.HitStat) error
	GetHitStat(id string) (*model.HitStat, error)
	ListHitStats() []*model.HitStat
	UpdateHitStat(h *model.HitStat) error
	DeleteHitStat(id string) error

	// InvalidationLog
	CreateInvalidationLog(l *model.InvalidationLog) error
	GetInvalidationLog(id string) (*model.InvalidationLog, error)
	ListInvalidationLogs() []*model.InvalidationLog
	DeleteInvalidationLog(id string) error

	// AuditLog
	CreateAuditLog(a *model.AuditLog) error
	GetAuditLog(id string) (*model.AuditLog, error)
	ListAuditLogs() []*model.AuditLog
	DeleteAuditLog(id string) error

	// CacheWarmup
	CreateCacheWarmup(w *model.CacheWarmup) error
	GetCacheWarmup(id string) (*model.CacheWarmup, error)
	ListCacheWarmups() []*model.CacheWarmup
	UpdateCacheWarmup(w *model.CacheWarmup) error
	DeleteCacheWarmup(id string) error

	// NodeShard
	CreateNodeShard(sh *model.NodeShard) error
	GetNodeShard(id string) (*model.NodeShard, error)
	ListNodeShards() []*model.NodeShard
	UpdateNodeShard(sh *model.NodeShard) error
	DeleteNodeShard(id string) error

	// CacheAlert
	CreateCacheAlert(a *model.CacheAlert) error
	GetCacheAlert(id string) (*model.CacheAlert, error)
	ListCacheAlerts() []*model.CacheAlert
	UpdateCacheAlert(a *model.CacheAlert) error
	DeleteCacheAlert(id string) error

	// CacheBackup
	CreateCacheBackup(b *model.CacheBackup) error
	GetCacheBackup(id string) (*model.CacheBackup, error)
	ListCacheBackups() []*model.CacheBackup
	UpdateCacheBackup(b *model.CacheBackup) error
	DeleteCacheBackup(id string) error

	// CacheConfig
	CreateCacheConfig(c *model.CacheConfig) error
	GetCacheConfig(id string) (*model.CacheConfig, error)
	GetCacheConfigByKey(scope, namespaceID, key string) (*model.CacheConfig, error)
	ListCacheConfigs() []*model.CacheConfig
	UpdateCacheConfig(c *model.CacheConfig) error
	DeleteCacheConfig(id string) error
}

package store

import (
	"sync"

	"cacheservice/internal/model"
)

type MemoryStore struct {
	mu               sync.RWMutex
	namespaces       map[string]*model.Namespace
	cacheEntries     map[string]*model.CacheEntry
	evictionPolicies map[string]*model.EvictionPolicy
	cacheNodes       map[string]*model.CacheNode
	hitStats         map[string]*model.HitStat
	invalidationLogs map[string]*model.InvalidationLog
	auditLogs        map[string]*model.AuditLog
	cacheWarmups     map[string]*model.CacheWarmup
	nodeShards       map[string]*model.NodeShard
	cacheAlerts      map[string]*model.CacheAlert
	cacheBackups     map[string]*model.CacheBackup
	cacheConfigs     map[string]*model.CacheConfig
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		namespaces:       make(map[string]*model.Namespace),
		cacheEntries:     make(map[string]*model.CacheEntry),
		evictionPolicies: make(map[string]*model.EvictionPolicy),
		cacheNodes:       make(map[string]*model.CacheNode),
		hitStats:         make(map[string]*model.HitStat),
		invalidationLogs: make(map[string]*model.InvalidationLog),
		auditLogs:        make(map[string]*model.AuditLog),
		cacheWarmups:     make(map[string]*model.CacheWarmup),
		nodeShards:       make(map[string]*model.NodeShard),
		cacheAlerts:      make(map[string]*model.CacheAlert),
		cacheBackups:     make(map[string]*model.CacheBackup),
		cacheConfigs:     make(map[string]*model.CacheConfig),
	}
}

var _ Store = (*MemoryStore)(nil)

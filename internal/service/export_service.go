package service

import (
	"cacheservice/internal/model"
)

type ExportData struct {
	Namespaces       []*model.Namespace       `json:"namespaces"`
	CacheEntries     []*model.CacheEntry      `json:"cache_entries"`
	EvictionPolicies []*model.EvictionPolicy  `json:"eviction_policies"`
	CacheNodes       []*model.CacheNode       `json:"cache_nodes"`
	HitStats         []*model.HitStat         `json:"hit_stats"`
	InvalidationLogs []*model.InvalidationLog `json:"invalidation_logs"`
	AuditLogs        []*model.AuditLog        `json:"audit_logs"`
}

func (s *Service) ExportAll() (*ExportData, error) {
	return &ExportData{
		Namespaces:       s.store.ListNamespaces(),
		CacheEntries:     s.store.ListCacheEntries(),
		EvictionPolicies: s.store.ListEvictionPolicies(),
		CacheNodes:       s.store.ListCacheNodes(),
		HitStats:         s.store.ListHitStats(),
		InvalidationLogs: s.store.ListInvalidationLogs(),
		AuditLogs:        s.store.ListAuditLogs(),
	}, nil
}

package service

import (
	"sort"
	"time"

	"cacheservice/internal/model"
	"cacheservice/pkg/idgen"
)

func (s *Service) CreateAuditLog(input model.AuditLog) (*model.AuditLog, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	a := &model.AuditLog{
		ID:          idgen.Hex(),
		NamespaceID: input.NamespaceID,
		Operation:   input.Operation,
		Key:         input.Key,
		Detail:      input.Detail,
		At:          time.Now(),
	}
	if err := s.store.CreateAuditLog(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) GetAuditLog(id string) (*model.AuditLog, error) {
	return s.store.GetAuditLog(id)
}

func (s *Service) ListAuditLogs(filter model.AuditLogFilter, page, size int) ([]*model.AuditLog, int, error) {
	all := s.store.ListAuditLogs()
	matched := make([]*model.AuditLog, 0, len(all))
	for _, a := range all {
		if filter.Match(a) {
			matched = append(matched, a)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].At.After(matched[j].At)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.AuditLog{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteAuditLog(id string) error {
	if _, err := s.store.GetAuditLog(id); err != nil {
		return err
	}
	return s.store.DeleteAuditLog(id)
}

func (s *Service) ExportSummary() (map[string]interface{}, error) {
	namespaces := s.store.ListNamespaces()
	entries := s.store.ListCacheEntries()
	nodes := s.store.ListCacheNodes()
	hitStats := s.store.ListHitStats()
	invalidations := s.store.ListInvalidationLogs()
	auditLogs := s.store.ListAuditLogs()

	var totalHits, totalMisses int
	for _, h := range hitStats {
		totalHits += h.Hits
		totalMisses += h.Misses
	}
	var totalHitRate float64
	if totalHits+totalMisses > 0 {
		totalHitRate = float64(totalHits) / float64(totalHits+totalMisses)
	}

	var totalSize int
	for _, e := range entries {
		totalSize += e.SizeBytes
	}

	nsSummaries := make([]map[string]interface{}, 0, len(namespaces))
	for _, ns := range namespaces {
		nsEntries := s.store.ListCacheEntriesByNamespace(ns.ID)
		var nsSize int
		for _, e := range nsEntries {
			nsSize += e.SizeBytes
		}
		nsSummaries = append(nsSummaries, map[string]interface{}{
			"id":           ns.ID,
			"name":         ns.Name,
			"entry_count":  len(nsEntries),
			"size_bytes":   nsSize,
			"status":       ns.Status,
		})
	}

	return map[string]interface{}{
		"namespace_count":    len(namespaces),
		"entry_count":        len(entries),
		"node_count":         len(nodes),
		"hit_stat_count":     len(hitStats),
		"invalidation_count": len(invalidations),
		"audit_log_count":    len(auditLogs),
		"total_hits":         totalHits,
		"total_misses":       totalMisses,
		"total_hit_rate":     totalHitRate,
		"total_size_bytes":   totalSize,
		"namespaces":         nsSummaries,
	}, nil
}

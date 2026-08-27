package service

import (
	"sort"
	"time"

	"cacheservice/internal/model"
	"cacheservice/pkg/idgen"
)

func (s *Service) SetCacheEntry(input model.CacheEntry) (*model.CacheEntry, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetNamespace(input.NamespaceID); err != nil {
		return nil, model.NewValidationError("namespace_id", "命名空间不存在")
	}

	existing, err := s.store.GetCacheEntryByKey(input.NamespaceID, input.Key)
	if err == nil {
		existing.Value = input.Value
		if input.TTLSeconds > 0 {
			existing.TTLSeconds = input.TTLSeconds
			existing.ExpiresAt = time.Now().Add(time.Duration(input.TTLSeconds) * time.Second)
		} else {
			ns, _ := s.store.GetNamespace(input.NamespaceID)
			if ns != nil && ns.DefaultTTLSeconds > 0 {
				existing.TTLSeconds = ns.DefaultTTLSeconds
				existing.ExpiresAt = time.Now().Add(time.Duration(ns.DefaultTTLSeconds) * time.Second)
			}
		}
		existing.ComputeSize()
		existing.UpdatedAt = time.Now()
		if err := s.store.UpdateCacheEntry(existing); err != nil {
			return nil, err
		}
		_ = s.store.CreateAuditLog(&model.AuditLog{
			ID:          idgen.Hex(),
			NamespaceID: input.NamespaceID,
			Operation:   model.AuditOperationSet,
			Key:         input.Key,
			Detail:      "update existing entry",
			At:          time.Now(),
		})
		return existing, nil
	}

	e := &model.CacheEntry{
		ID:          idgen.Hex(),
		NamespaceID: input.NamespaceID,
		Key:         input.Key,
		Value:       input.Value,
		HitCount:    0,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if input.TTLSeconds > 0 {
		e.TTLSeconds = input.TTLSeconds
		e.ExpiresAt = time.Now().Add(time.Duration(input.TTLSeconds) * time.Second)
	} else {
		ns, _ := s.store.GetNamespace(input.NamespaceID)
		if ns != nil && ns.DefaultTTLSeconds > 0 {
			e.TTLSeconds = ns.DefaultTTLSeconds
			e.ExpiresAt = time.Now().Add(time.Duration(ns.DefaultTTLSeconds) * time.Second)
		}
	}
	e.ComputeSize()

	if err := s.enforceEviction(input.NamespaceID); err != nil {
		return nil, err
	}

	if err := s.store.CreateCacheEntry(e); err != nil {
		return nil, err
	}
	_ = s.store.CreateAuditLog(&model.AuditLog{
		ID:          idgen.Hex(),
		NamespaceID: input.NamespaceID,
		Operation:   model.AuditOperationSet,
		Key:         input.Key,
		Detail:      "create new entry",
		At:          time.Now(),
	})
	return e, nil
}

func (s *Service) GetCacheEntry(namespaceID, key string) (*model.CacheEntry, error) {
	if namespaceID == "" {
		return nil, model.NewValidationError("namespace_id", "命名空间 ID 不能为空")
	}
	if key == "" {
		return nil, model.NewValidationError("key", "缓存键不能为空")
	}
	e, err := s.store.GetCacheEntryByKey(namespaceID, key)
	if err != nil {
		s.recordHitMiss(namespaceID, false)
		return nil, err
	}
	if e.IsExpired() {
		s.recordHitMiss(namespaceID, false)
		_ = s.store.DeleteCacheEntry(e.ID)
		_ = s.store.CreateInvalidationLog(&model.InvalidationLog{
			ID:          idgen.Hex(),
			EntryID:     e.ID,
			NamespaceID: namespaceID,
			Reason:      model.InvalidationReasonExpired,
			At:          time.Now(),
		})
		return nil, model.NewValidationError("key", "缓存条目已过期")
	}
	e.HitCount++
	e.UpdatedAt = time.Now()
	_ = s.store.UpdateCacheEntry(e)
	s.recordHitMiss(namespaceID, true)
	_ = s.store.CreateAuditLog(&model.AuditLog{
		ID:          idgen.Hex(),
		NamespaceID: namespaceID,
		Operation:   model.AuditOperationGet,
		Key:         key,
		Detail:      "cache hit",
		At:          time.Now(),
	})
	return e, nil
}

func (s *Service) DeleteCacheEntry(namespaceID, key string) error {
	if namespaceID == "" {
		return model.NewValidationError("namespace_id", "命名空间 ID 不能为空")
	}
	if key == "" {
		return model.NewValidationError("key", "缓存键不能为空")
	}
	e, err := s.store.GetCacheEntryByKey(namespaceID, key)
	if err != nil {
		return err
	}
	if err := s.store.DeleteCacheEntry(e.ID); err != nil {
		return err
	}
	_ = s.store.CreateInvalidationLog(&model.InvalidationLog{
		ID:          idgen.Hex(),
		EntryID:     e.ID,
		NamespaceID: namespaceID,
		Reason:      model.InvalidationReasonManual,
		At:          time.Now(),
	})
	_ = s.store.CreateAuditLog(&model.AuditLog{
		ID:          idgen.Hex(),
		NamespaceID: namespaceID,
		Operation:   model.AuditOperationDelete,
		Key:         key,
		Detail:      "manual delete",
		At:          time.Now(),
	})
	return nil
}

func (s *Service) ListCacheEntries(filter model.CacheEntryFilter, page, size int) ([]*model.CacheEntry, int, error) {
	all := s.store.ListCacheEntries()
	matched := make([]*model.CacheEntry, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.CacheEntry{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) enforceEviction(namespaceID string) error {
	ns, err := s.store.GetNamespace(namespaceID)
	if err != nil {
		return nil
	}
	policy, err := s.store.GetEvictionPolicyByNamespaceID(namespaceID)
	if err != nil {
		if ns.MaxEntries <= 0 {
			return nil
		}
		policy = &model.EvictionPolicy{
			NamespaceID: namespaceID,
			Strategy:    model.EvictionStrategyLRU,
			MaxEntries:  ns.MaxEntries,
		}
	}

	entries := s.store.ListCacheEntriesByNamespace(namespaceID)
	if len(entries) < policy.MaxEntries {
		return nil
	}

	var victim *model.CacheEntry
	switch policy.Strategy {
	case model.EvictionStrategyLRU:
		victim = s.pickLRU(entries)
	case model.EvictionStrategyLFU:
		victim = s.pickLFU(entries)
	case model.EvictionStrategyFIFO:
		victim = s.pickFIFO(entries)
	case model.EvictionStrategyTTL:
		victim = s.pickTTL(entries)
	}

	if victim != nil {
		_ = s.store.DeleteCacheEntry(victim.ID)
		_ = s.store.CreateInvalidationLog(&model.InvalidationLog{
			ID:          idgen.Hex(),
			EntryID:     victim.ID,
			NamespaceID: namespaceID,
			Reason:      model.InvalidationReasonEvicted,
			At:          time.Now(),
		})
		_ = s.store.CreateAuditLog(&model.AuditLog{
			ID:          idgen.Hex(),
			NamespaceID: namespaceID,
			Operation:   model.AuditOperationEvict,
			Key:         victim.Key,
			Detail:      "evicted by " + policy.Strategy,
			At:          time.Now(),
		})
	}
	return nil
}

func (s *Service) pickLRU(entries []*model.CacheEntry) *model.CacheEntry {
	if len(entries) == 0 {
		return nil
	}
	victim := entries[0]
	for _, e := range entries[1:] {
		if e.UpdatedAt.Before(victim.UpdatedAt) {
			victim = e
		}
	}
	return victim
}

func (s *Service) pickLFU(entries []*model.CacheEntry) *model.CacheEntry {
	if len(entries) == 0 {
		return nil
	}
	victim := entries[0]
	for _, e := range entries[1:] {
		if e.HitCount < victim.HitCount {
			victim = e
		}
	}
	return victim
}

func (s *Service) pickFIFO(entries []*model.CacheEntry) *model.CacheEntry {
	if len(entries) == 0 {
		return nil
	}
	victim := entries[0]
	for _, e := range entries[1:] {
		if e.CreatedAt.Before(victim.CreatedAt) {
			victim = e
		}
	}
	return victim
}

func (s *Service) pickTTL(entries []*model.CacheEntry) *model.CacheEntry {
	var victim *model.CacheEntry
	for _, e := range entries {
		if e.ExpiresAt.IsZero() {
			continue
		}
		if victim == nil || e.ExpiresAt.Before(victim.ExpiresAt) {
			victim = e
		}
	}
	if victim == nil {
		return s.pickLRU(entries)
	}
	return victim
}

func (s *Service) recordHitMiss(namespaceID string, hit bool) {
	now := time.Now()
	window := now.Truncate(time.Hour)
	stats := s.store.ListHitStats()
	var found *model.HitStat
	for _, st := range stats {
		if st.NamespaceID == namespaceID && st.WindowStart.Equal(window) {
			found = st
			break
		}
	}
	if found != nil {
		if hit {
			found.Hits++
		} else {
			found.Misses++
		}
		found.ComputeHitRate()
		_ = s.store.UpdateHitStat(found)
		return
	}
	st := &model.HitStat{
		ID:          idgen.Hex(),
		NamespaceID: namespaceID,
		WindowStart: window,
		Hits:        0,
		Misses:      0,
		CreatedAt:   now,
	}
	if hit {
		st.Hits = 1
	} else {
		st.Misses = 1
	}
	st.ComputeHitRate()
	_ = s.store.CreateHitStat(st)
}

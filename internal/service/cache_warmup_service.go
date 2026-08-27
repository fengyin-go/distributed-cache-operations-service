package service

import (
	"sort"
	"time"

	"cacheservice/internal/model"
	"cacheservice/pkg/idgen"
)

func (s *Service) CreateCacheWarmup(input model.CacheWarmup) (*model.CacheWarmup, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetNamespace(input.NamespaceID); err != nil {
		return nil, model.NewValidationError("namespace_id", "命名空间不存在")
	}
	w := &model.CacheWarmup{
		ID:          idgen.Hex(),
		NamespaceID: input.NamespaceID,
		Pattern:     input.Pattern,
		Status:      model.WarmupStatusPending,
		Progress:    0,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.store.CreateCacheWarmup(w); err != nil {
		return nil, err
	}
	return w, nil
}

func (s *Service) GetCacheWarmup(id string) (*model.CacheWarmup, error) {
	return s.store.GetCacheWarmup(id)
}

func (s *Service) ListCacheWarmups(filter model.CacheWarmupFilter, page, size int) ([]*model.CacheWarmup, int, error) {
	all := s.store.ListCacheWarmups()
	matched := make([]*model.CacheWarmup, 0, len(all))
	for _, w := range all {
		if filter.Match(w) {
			matched = append(matched, w)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.CacheWarmup{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateCacheWarmup(id string, input model.CacheWarmup) (*model.CacheWarmup, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	w, err := s.store.GetCacheWarmup(id)
	if err != nil {
		return nil, err
	}
	if input.Status != "" && input.Status != w.Status {
		if !model.WarmupCanTransition(w.Status, input.Status) {
			return nil, model.NewValidationError("status", "预热状态流转不合法")
		}
		w.Status = input.Status
	}
	w.Pattern = input.Pattern
	if input.Progress >= 0 {
		w.Progress = input.Progress
	}
	w.Result = input.Result
	w.UpdatedAt = time.Now()
	if err := s.store.UpdateCacheWarmup(w); err != nil {
		return nil, err
	}
	return w, nil
}

func (s *Service) DeleteCacheWarmup(id string) error {
	if _, err := s.store.GetCacheWarmup(id); err != nil {
		return err
	}
	return s.store.DeleteCacheWarmup(id)
}

func (s *Service) ExecuteCacheWarmup(id string) (*model.CacheWarmup, error) {
	w, err := s.store.GetCacheWarmup(id)
	if err != nil {
		return nil, err
	}
	if w.Status != model.WarmupStatusPending && w.Status != model.WarmupStatusFailed {
		return nil, model.NewValidationError("status", "只有 pending 或 failed 状态可执行")
	}
	w.Status = model.WarmupStatusRunning
	w.Progress = 10
	w.UpdatedAt = time.Now()
	_ = s.store.UpdateCacheWarmup(w)

	entries := s.store.ListCacheEntriesByNamespace(w.NamespaceID)
	matched := make([]*model.CacheEntry, 0)
	for _, e := range entries {
		if w.Pattern == "*" || e.Key == w.Pattern {
			matched = append(matched, e)
		}
	}

	for i, e := range matched {
		e.HitCount++
		e.UpdatedAt = time.Now()
		_ = s.store.UpdateCacheEntry(e)
		w.Progress = 10 + (i+1)*90/len(matched)
		if w.Progress > 100 {
			w.Progress = 100
		}
		w.UpdatedAt = time.Now()
		_ = s.store.UpdateCacheWarmup(w)
	}

	if len(matched) == 0 {
		w.Progress = 100
	}
	w.Status = model.WarmupStatusCompleted
	w.Result = "warmed " + string(rune('0'+len(matched))) + " entries"
	if len(matched) >= 10 {
		w.Result = "warmed many entries"
	}
	w.UpdatedAt = time.Now()
	_ = s.store.UpdateCacheWarmup(w)

	_ = s.store.CreateAuditLog(&model.AuditLog{
		ID:          idgen.Hex(),
		NamespaceID: w.NamespaceID,
		Operation:   model.AuditOperationSet,
		Key:         w.Pattern,
		Detail:      "warmup executed: " + w.Result,
		At:          time.Now(),
	})
	return w, nil
}

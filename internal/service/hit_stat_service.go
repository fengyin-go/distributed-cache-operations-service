package service

import (
	"sort"
	"time"

	"cacheservice/internal/model"
	"cacheservice/pkg/idgen"
)

func (s *Service) CreateHitStat(input model.HitStat) (*model.HitStat, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetNamespace(input.NamespaceID); err != nil {
		return nil, model.NewValidationError("namespace_id", "命名空间不存在")
	}
	h := &model.HitStat{
		ID:          idgen.Hex(),
		NamespaceID: input.NamespaceID,
		WindowStart: input.WindowStart,
		Hits:        input.Hits,
		Misses:      input.Misses,
		CreatedAt:   time.Now(),
	}
	h.ComputeHitRate()
	if err := s.store.CreateHitStat(h); err != nil {
		return nil, err
	}
	return h, nil
}

func (s *Service) GetHitStat(id string) (*model.HitStat, error) {
	return s.store.GetHitStat(id)
}

func (s *Service) ListHitStats(filter model.HitStatFilter, page, size int) ([]*model.HitStat, int, error) {
	all := s.store.ListHitStats()
	matched := make([]*model.HitStat, 0, len(all))
	for _, h := range all {
		if filter.Match(h) {
			matched = append(matched, h)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].WindowStart.After(matched[j].WindowStart)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.HitStat{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) GetHitStatSummary(namespaceID string) (*model.HitStatSummary, error) {
	if namespaceID == "" {
		return nil, model.NewValidationError("namespace_id", "命名空间 ID 不能为空")
	}
	all := s.store.ListHitStats()
	summary := &model.HitStatSummary{NamespaceID: namespaceID}
	for _, h := range all {
		if h.NamespaceID == namespaceID {
			summary.TotalHits += h.Hits
			summary.TotalMisses += h.Misses
		}
	}
	summary.ComputeAvg()
	return summary, nil
}

func (s *Service) DeleteHitStat(id string) error {
	if _, err := s.store.GetHitStat(id); err != nil {
		return err
	}
	return s.store.DeleteHitStat(id)
}

package service

import (
	"sort"
	"time"

	"cacheservice/internal/model"
	"cacheservice/pkg/idgen"
)

func (s *Service) CreateCacheAlert(input model.CacheAlert) (*model.CacheAlert, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetNamespace(input.NamespaceID); err != nil {
		return nil, model.NewValidationError("namespace_id", "命名空间不存在")
	}
	a := &model.CacheAlert{
		ID:           idgen.Hex(),
		NamespaceID:  input.NamespaceID,
		AlertType:    input.AlertType,
		Threshold:    input.Threshold,
		CurrentValue: input.CurrentValue,
		Status:       model.AlertStatusActive,
		Message:      input.Message,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := s.store.CreateCacheAlert(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) GetCacheAlert(id string) (*model.CacheAlert, error) {
	return s.store.GetCacheAlert(id)
}

func (s *Service) ListCacheAlerts(filter model.CacheAlertFilter, page, size int) ([]*model.CacheAlert, int, error) {
	all := s.store.ListCacheAlerts()
	matched := make([]*model.CacheAlert, 0, len(all))
	for _, a := range all {
		if filter.Match(a) {
			matched = append(matched, a)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.CacheAlert{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateCacheAlert(id string, input model.CacheAlert) (*model.CacheAlert, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	a, err := s.store.GetCacheAlert(id)
	if err != nil {
		return nil, err
	}
	a.AlertType = input.AlertType
	a.Threshold = input.Threshold
	a.CurrentValue = input.CurrentValue
	a.Message = input.Message
	if input.Status != "" {
		a.Status = input.Status
	}
	a.UpdatedAt = time.Now()
	if err := s.store.UpdateCacheAlert(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) ResolveCacheAlert(id string) (*model.CacheAlert, error) {
	a, err := s.store.GetCacheAlert(id)
	if err != nil {
		return nil, err
	}
	a.Status = model.AlertStatusResolved
	a.UpdatedAt = time.Now()
	if err := s.store.UpdateCacheAlert(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) DeleteCacheAlert(id string) error {
	if _, err := s.store.GetCacheAlert(id); err != nil {
		return err
	}
	return s.store.DeleteCacheAlert(id)
}

func (s *Service) CheckAndCreateAlerts(namespaceID string) ([]*model.CacheAlert, error) {
	if namespaceID == "" {
		return nil, model.NewValidationError("namespace_id", "命名空间 ID 不能为空")
	}
	var alerts []*model.CacheAlert

	summary, err := s.GetHitStatSummary(namespaceID)
	if err == nil && summary.AvgHitRate < 0.5 {
		a, _ := s.CreateCacheAlert(model.CacheAlert{
			NamespaceID:  namespaceID,
			AlertType:    model.AlertTypeHitRateLow,
			Threshold:    0.5,
			CurrentValue: summary.AvgHitRate,
			Message:      "命中率低于阈值",
		})
		if a != nil {
			alerts = append(alerts, a)
		}
	}

	entries := s.store.ListCacheEntriesByNamespace(namespaceID)
	var totalSize int
	for _, e := range entries {
		totalSize += e.SizeBytes
	}
	ns, err := s.store.GetNamespace(namespaceID)
	if err == nil && ns.MaxEntries > 0 && len(entries) > ns.MaxEntries*8/10 {
		a, _ := s.CreateCacheAlert(model.CacheAlert{
			NamespaceID:  namespaceID,
			AlertType:    model.AlertTypeMemoryHigh,
			Threshold:    float64(ns.MaxEntries * 8 / 10),
			CurrentValue: float64(len(entries)),
			Message:      "缓存条目接近上限",
		})
		if a != nil {
			alerts = append(alerts, a)
		}
	}

	nodes := s.store.ListCacheNodes()
	for _, n := range nodes {
		if n.Status == model.NodeStatusDown {
			a, _ := s.CreateCacheAlert(model.CacheAlert{
				NamespaceID: namespaceID,
				AlertType:   model.AlertTypeNodeDown,
				Threshold:   1,
				Message:     "节点下线: " + n.Name,
			})
			if a != nil {
				alerts = append(alerts, a)
			}
		}
	}

	return alerts, nil
}

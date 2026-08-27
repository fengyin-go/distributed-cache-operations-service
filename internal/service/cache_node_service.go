package service

import (
	"sort"
	"time"

	"cacheservice/internal/model"
	"cacheservice/pkg/idgen"
)

func (s *Service) CreateCacheNode(input model.CacheNode) (*model.CacheNode, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	n := &model.CacheNode{
		ID:            idgen.Hex(),
		Name:          input.Name,
		Addr:          input.Addr,
		Weight:        input.Weight,
		Status:        input.Status,
		LastHeartbeat: time.Now(),
		CreatedAt:     time.Now(),
	}
	if err := s.store.CreateCacheNode(n); err != nil {
		return nil, err
	}
	return n, nil
}

func (s *Service) GetCacheNode(id string) (*model.CacheNode, error) {
	return s.store.GetCacheNode(id)
}

func (s *Service) ListCacheNodes(filter model.CacheNodeFilter, page, size int) ([]*model.CacheNode, int, error) {
	all := s.store.ListCacheNodes()
	matched := make([]*model.CacheNode, 0, len(all))
	for _, n := range all {
		if filter.Match(n) {
			matched = append(matched, n)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.CacheNode{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateCacheNode(id string, input model.CacheNode) (*model.CacheNode, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	n, err := s.store.GetCacheNode(id)
	if err != nil {
		return nil, err
	}
	n.Name = input.Name
	n.Addr = input.Addr
	n.Weight = input.Weight
	if input.Status != "" && input.Status != n.Status {
		if !model.NodeCanTransition(n.Status, input.Status) {
			return nil, model.NewValidationError("status", "节点状态流转不合法")
		}
		n.Status = input.Status
	}
	n.UpdatedAt = time.Now()
	if err := s.store.UpdateCacheNode(n); err != nil {
		return nil, err
	}
	return n, nil
}

func (s *Service) DeleteCacheNode(id string) error {
	if _, err := s.store.GetCacheNode(id); err != nil {
		return err
	}
	return s.store.DeleteCacheNode(id)
}

func (s *Service) HeartbeatCacheNode(id string) (*model.CacheNode, error) {
	n, err := s.store.GetCacheNode(id)
	if err != nil {
		return nil, err
	}
	n.LastHeartbeat = time.Now()
	if n.Status == model.NodeStatusDown || n.Status == model.NodeStatusDraining {
		n.Status = model.NodeStatusUp
	}
	if err := s.store.UpdateCacheNode(n); err != nil {
		return nil, err
	}
	return n, nil
}

func (s *Service) HealthCheckNodes() ([]*model.CacheNode, error) {
	all := s.store.ListCacheNodes()
	now := time.Now()
	var unhealthy []*model.CacheNode
	for _, n := range all {
		if n.Status == model.NodeStatusUp && now.Sub(n.LastHeartbeat) > 30*time.Second {
			n.Status = model.NodeStatusDown
			n.UpdatedAt = now
			_ = s.store.UpdateCacheNode(n)
			unhealthy = append(unhealthy, n)
		}
	}
	return unhealthy, nil
}

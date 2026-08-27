package service

import (
	"sort"
	"time"

	"cacheservice/internal/model"
	"cacheservice/pkg/idgen"
)

func (s *Service) CreateEvictionPolicy(input model.EvictionPolicy) (*model.EvictionPolicy, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetNamespace(input.NamespaceID); err != nil {
		return nil, model.NewValidationError("namespace_id", "命名空间不存在")
	}
	e := &model.EvictionPolicy{
		ID:         idgen.Hex(),
		NamespaceID: input.NamespaceID,
		Strategy:   input.Strategy,
		MaxEntries: input.MaxEntries,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	if err := s.store.CreateEvictionPolicy(e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Service) GetEvictionPolicy(id string) (*model.EvictionPolicy, error) {
	return s.store.GetEvictionPolicy(id)
}

func (s *Service) ListEvictionPolicies(filter model.EvictionPolicyFilter, page, size int) ([]*model.EvictionPolicy, int, error) {
	all := s.store.ListEvictionPolicies()
	matched := make([]*model.EvictionPolicy, 0, len(all))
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
		return []*model.EvictionPolicy{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateEvictionPolicy(id string, input model.EvictionPolicy) (*model.EvictionPolicy, error) {
	e, err := s.store.GetEvictionPolicy(id)
	if err != nil {
		return nil, err
	}
	if input.NamespaceID == "" {
		input.NamespaceID = e.NamespaceID
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if input.NamespaceID != "" && input.NamespaceID != e.NamespaceID {
		if _, err := s.store.GetNamespace(input.NamespaceID); err != nil {
			return nil, model.NewValidationError("namespace_id", "命名空间不存在")
		}
	}
	e.Strategy = input.Strategy
	e.MaxEntries = input.MaxEntries
	e.UpdatedAt = time.Now()
	if err := s.store.UpdateEvictionPolicy(e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Service) DeleteEvictionPolicy(id string) error {
	if _, err := s.store.GetEvictionPolicy(id); err != nil {
		return err
	}
	return s.store.DeleteEvictionPolicy(id)
}

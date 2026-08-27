package service

import (
	"sort"
	"time"

	"cacheservice/internal/model"
	"cacheservice/pkg/idgen"
)

func (s *Service) CreateCacheConfig(input model.CacheConfig) (*model.CacheConfig, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if input.Scope == model.ConfigScopeNamespace {
		if _, err := s.store.GetNamespace(input.NamespaceID); err != nil {
			return nil, model.NewValidationError("namespace_id", "命名空间不存在")
		}
	}
	c := &model.CacheConfig{
		ID:          idgen.Hex(),
		Scope:       input.Scope,
		NamespaceID: input.NamespaceID,
		Key:         input.Key,
		Value:       input.Value,
		Description: input.Description,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.store.CreateCacheConfig(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetCacheConfig(id string) (*model.CacheConfig, error) {
	return s.store.GetCacheConfig(id)
}

func (s *Service) GetCacheConfigValue(scope, namespaceID, key string) (string, error) {
	c, err := s.store.GetCacheConfigByKey(scope, namespaceID, key)
	if err != nil {
		return "", err
	}
	return c.Value, nil
}

func (s *Service) ListCacheConfigs(filter model.CacheConfigFilter, page, size int) ([]*model.CacheConfig, int, error) {
	all := s.store.ListCacheConfigs()
	matched := make([]*model.CacheConfig, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.CacheConfig{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateCacheConfig(id string, input model.CacheConfig) (*model.CacheConfig, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	c, err := s.store.GetCacheConfig(id)
	if err != nil {
		return nil, err
	}
	c.Value = input.Value
	c.Description = input.Description
	c.UpdatedAt = time.Now()
	if err := s.store.UpdateCacheConfig(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) DeleteCacheConfig(id string) error {
	if _, err := s.store.GetCacheConfig(id); err != nil {
		return err
	}
	return s.store.DeleteCacheConfig(id)
}

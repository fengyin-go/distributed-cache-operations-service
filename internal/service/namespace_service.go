package service

import (
	"sort"
	"time"

	"cacheservice/internal/model"
	"cacheservice/pkg/idgen"
)

func (s *Service) CreateNamespace(input model.Namespace) (*model.Namespace, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	n := &model.Namespace{
		ID:                idgen.Hex(),
		Name:              input.Name,
		Description:       input.Description,
		DefaultTTLSeconds: input.DefaultTTLSeconds,
		MaxEntries:        input.MaxEntries,
		Status:            input.Status,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}
	if err := s.store.CreateNamespace(n); err != nil {
		return nil, err
	}
	return n, nil
}

func (s *Service) GetNamespace(id string) (*model.Namespace, error) {
	return s.store.GetNamespace(id)
}

func (s *Service) ListNamespaces(filter model.NamespaceFilter, page, size int) ([]*model.Namespace, int, error) {
	all := s.store.ListNamespaces()
	matched := make([]*model.Namespace, 0, len(all))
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
		return []*model.Namespace{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateNamespace(id string, input model.Namespace) (*model.Namespace, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	n, err := s.store.GetNamespace(id)
	if err != nil {
		return nil, err
	}
	n.Name = input.Name
	n.Description = input.Description
	n.DefaultTTLSeconds = input.DefaultTTLSeconds
	n.MaxEntries = input.MaxEntries
	n.UpdatedAt = time.Now()
	if input.Status != "" && input.Status != n.Status {
		if !model.NamespaceCanTransition(n.Status, input.Status) {
			return nil, model.NewValidationError("status", "状态流转不合法")
		}
		n.Status = input.Status
	}
	if err := s.store.UpdateNamespace(n); err != nil {
		return nil, err
	}
	return n, nil
}

func (s *Service) DeleteNamespace(id string) error {
	if _, err := s.store.GetNamespace(id); err != nil {
		return err
	}
	if err := s.store.DeleteCacheEntriesByNamespace(id); err != nil {
		return err
	}
	return s.store.DeleteNamespace(id)
}

func (s *Service) FlushNamespace(id string) error {
	ns, err := s.store.GetNamespace(id)
	if err != nil {
		return err
	}
	entries := s.store.ListCacheEntriesByNamespace(id)
	for _, e := range entries {
		_ = s.store.DeleteCacheEntry(e.ID)
		_ = s.store.CreateInvalidationLog(&model.InvalidationLog{
			ID:          idgen.Hex(),
			EntryID:     e.ID,
			NamespaceID: id,
			Reason:      model.InvalidationReasonManual,
			At:          time.Now(),
		})
	}
	_ = s.store.CreateAuditLog(&model.AuditLog{
		ID:          idgen.Hex(),
		NamespaceID: id,
		Operation:   model.AuditOperationFlush,
		Key:         "",
		Detail:      "flush namespace " + ns.Name,
		At:          time.Now(),
	})
	return nil
}

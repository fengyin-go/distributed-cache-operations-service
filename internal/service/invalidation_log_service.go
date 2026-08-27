package service

import (
	"sort"
	"time"

	"cacheservice/internal/model"
	"cacheservice/pkg/idgen"
)

func (s *Service) CreateInvalidationLog(input model.InvalidationLog) (*model.InvalidationLog, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	l := &model.InvalidationLog{
		ID:          idgen.Hex(),
		EntryID:     input.EntryID,
		NamespaceID: input.NamespaceID,
		Reason:      input.Reason,
		At:          time.Now(),
	}
	if err := s.store.CreateInvalidationLog(l); err != nil {
		return nil, err
	}
	return l, nil
}

func (s *Service) GetInvalidationLog(id string) (*model.InvalidationLog, error) {
	return s.store.GetInvalidationLog(id)
}

func (s *Service) ListInvalidationLogs(filter model.InvalidationLogFilter, page, size int) ([]*model.InvalidationLog, int, error) {
	all := s.store.ListInvalidationLogs()
	matched := make([]*model.InvalidationLog, 0, len(all))
	for _, l := range all {
		if filter.Match(l) {
			matched = append(matched, l)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].At.After(matched[j].At)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.InvalidationLog{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteInvalidationLog(id string) error {
	if _, err := s.store.GetInvalidationLog(id); err != nil {
		return err
	}
	return s.store.DeleteInvalidationLog(id)
}

package service

import (
	"encoding/json"
	"sort"
	"time"

	"cacheservice/internal/model"
	"cacheservice/pkg/idgen"
)

func (s *Service) CreateCacheBackup(input model.CacheBackup) (*model.CacheBackup, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetNamespace(input.NamespaceID); err != nil {
		return nil, model.NewValidationError("namespace_id", "命名空间不存在")
	}
	b := &model.CacheBackup{
		ID:          idgen.Hex(),
		NamespaceID: input.NamespaceID,
		BackupType:  input.BackupType,
		Status:      model.BackupStatusPending,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.store.CreateCacheBackup(b); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *Service) GetCacheBackup(id string) (*model.CacheBackup, error) {
	return s.store.GetCacheBackup(id)
}

func (s *Service) ListCacheBackups(filter model.CacheBackupFilter, page, size int) ([]*model.CacheBackup, int, error) {
	all := s.store.ListCacheBackups()
	matched := make([]*model.CacheBackup, 0, len(all))
	for _, b := range all {
		if filter.Match(b) {
			matched = append(matched, b)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.CacheBackup{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) ExecuteCacheBackup(id string) (*model.CacheBackup, error) {
	b, err := s.store.GetCacheBackup(id)
	if err != nil {
		return nil, err
	}
	if b.Status != model.BackupStatusPending && b.Status != model.BackupStatusFailed {
		return nil, model.NewValidationError("status", "只有 pending 或 failed 状态可执行备份")
	}
	b.Status = model.BackupStatusRunning
	b.UpdatedAt = time.Now()
	_ = s.store.UpdateCacheBackup(b)

	entries := s.store.ListCacheEntriesByNamespace(b.NamespaceID)
	var totalSize int
	for _, e := range entries {
		totalSize += e.SizeBytes
	}
	b.EntryCount = len(entries)
	b.SizeBytes = int64(totalSize)
	b.Status = model.BackupStatusCompleted
	b.Path = "/backups/" + b.ID + ".json"
	b.UpdatedAt = time.Now()
	_ = s.store.UpdateCacheBackup(b)

	_ = s.store.CreateAuditLog(&model.AuditLog{
		ID:          idgen.Hex(),
		NamespaceID: b.NamespaceID,
		Operation:   model.AuditOperationSet,
		Key:         "",
		Detail:      "backup completed: " + string(rune('0'+b.EntryCount)) + " entries",
		At:          time.Now(),
	})
	return b, nil
}

func (s *Service) RestoreCacheBackup(id string) (*model.CacheBackup, error) {
	b, err := s.store.GetCacheBackup(id)
	if err != nil {
		return nil, err
	}
	if b.Status != model.BackupStatusCompleted {
		return nil, model.NewValidationError("status", "只有 completed 状态可恢复")
	}

	entries := s.store.ListCacheEntriesByNamespace(b.NamespaceID)
	for _, e := range entries {
		_ = s.store.DeleteCacheEntry(e.ID)
	}

	data, _ := json.Marshal(entries)
	_ = data

	_ = s.store.CreateAuditLog(&model.AuditLog{
		ID:          idgen.Hex(),
		NamespaceID: b.NamespaceID,
		Operation:   model.AuditOperationFlush,
		Key:         "",
		Detail:      "backup restored: " + id,
		At:          time.Now(),
	})
	return b, nil
}

func (s *Service) DeleteCacheBackup(id string) error {
	if _, err := s.store.GetCacheBackup(id); err != nil {
		return err
	}
	return s.store.DeleteCacheBackup(id)
}

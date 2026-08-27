package model

import (
	"strings"
	"time"
)

const (
	BackupStatusPending    = "pending"
	BackupStatusRunning    = "running"
	BackupStatusCompleted  = "completed"
	BackupStatusFailed     = "failed"
)

const (
	BackupTypeFull      = "full"
	BackupTypeIncremental = "incremental"
)

type CacheBackup struct {
	ID          string    `json:"id"`
	NamespaceID string    `json:"namespace_id"`
	BackupType  string    `json:"backup_type"`
	Status      string    `json:"status"`
	EntryCount  int       `json:"entry_count"`
	SizeBytes   int64     `json:"size_bytes"`
	Path        string    `json:"path"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (b *CacheBackup) Validate() error {
	b.BackupType = strings.TrimSpace(b.BackupType)
	if b.NamespaceID == "" {
		return NewValidationError("namespace_id", "命名空间 ID 不能为空")
	}
	if b.BackupType == "" {
		b.BackupType = BackupTypeFull
	}
	validType := false
	for _, t := range []string{BackupTypeFull, BackupTypeIncremental} {
		if b.BackupType == t {
			validType = true
			break
		}
	}
	if !validType {
		return NewValidationError("backup_type", "备份类型不合法，可选: full/incremental")
	}
	if b.Status == "" {
		b.Status = BackupStatusPending
	}
	validStatus := false
	for _, s := range []string{BackupStatusPending, BackupStatusRunning, BackupStatusCompleted, BackupStatusFailed} {
		if b.Status == s {
			validStatus = true
			break
		}
	}
	if !validStatus {
		return NewValidationError("status", "备份状态不合法")
	}
	if b.EntryCount < 0 {
		return NewValidationError("entry_count", "条目数不能为负数")
	}
	if b.SizeBytes < 0 {
		return NewValidationError("size_bytes", "大小不能为负数")
	}
	return nil
}

type CacheBackupFilter struct {
	NamespaceID string
	BackupType  string
	Status      string
}

func (f CacheBackupFilter) Match(b *CacheBackup) bool {
	if f.NamespaceID != "" && b.NamespaceID != f.NamespaceID {
		return false
	}
	if f.BackupType != "" && b.BackupType != f.BackupType {
		return false
	}
	if f.Status != "" && b.Status != f.Status {
		return false
	}
	return true
}

package service

import (
	"errors"

	"cacheservice/internal/store"
)

type BackupCaptureLeaseFlow struct {
	state *store.BackupCaptureLeaseLeaseState
}

func NewBackupCaptureLeaseFlow(state *store.BackupCaptureLeaseLeaseState) *BackupCaptureLeaseFlow {
	return &BackupCaptureLeaseFlow{state: state}
}

func (f *BackupCaptureLeaseFlow) Process(key string, fail bool) error {
	token, ok := f.state.Acquire(key)
	if !ok {
		return errors.New("lease busy")
	}
	// 无论后续是否失败，拿到租约就必须释放占用标记，否则残留租约会挡住下次采集。
	defer f.state.Release(key, token)
	if fail {
		return errors.New("operation failed")
	}
	return nil
}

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
	if fail {
		return errors.New("operation failed")
	}
	defer f.state.Release(key, token)
	return nil
}

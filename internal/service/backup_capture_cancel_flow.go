package service

import (
	"context"

	"cacheservice/internal/store"
)

type BackupCaptureCancelFlow struct {
	state *store.BackupCaptureCancelState
}

func NewBackupCaptureCancelFlow(state *store.BackupCaptureCancelState) *BackupCaptureCancelFlow {
	return &BackupCaptureCancelFlow{state: state}
}

func (f *BackupCaptureCancelFlow) Dispatch(ctx context.Context, key string) error {
	return f.state.Commit(context.Background(), key)
}

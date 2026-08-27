package service

import "cacheservice/internal/store"

type BackupManifestRetryFlow struct {
	state *store.BackupManifestRetryRetryState
}

func NewBackupManifestRetryFlow(state *store.BackupManifestRetryRetryState) *BackupManifestRetryFlow {
	return &BackupManifestRetryFlow{state: state}
}

func (f *BackupManifestRetryFlow) Execute() error {
	var last error
	for attempt := 0; attempt < 2; attempt++ {
		last = f.state.Next()
		if last == nil {
			return nil
		}
	}
	return last
}

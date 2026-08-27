package service

import "cacheservice/internal/store"

type BackupChunkBatchFlow struct{ stream *store.BackupChunkBatchStream }

func NewBackupChunkBatchFlow(stream *store.BackupChunkBatchStream) *BackupChunkBatchFlow {
	return &BackupChunkBatchFlow{stream: stream}
}

func (f *BackupChunkBatchFlow) Collect(items []string, failAt int) ([]string, error) {
	out, errs := f.stream.Start(items, failAt)
	values := make([]string, 0)
	for value := range out {
		values = append(values, value)
	}
	return values, <-errs
}

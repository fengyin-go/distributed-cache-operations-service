package service

import "cacheservice/internal/store"

type EntryWriteRetryFlow struct {
	state *store.EntryWriteRetryRetryState
}

func NewEntryWriteRetryFlow(state *store.EntryWriteRetryRetryState) *EntryWriteRetryFlow {
	return &EntryWriteRetryFlow{state: state}
}

func (f *EntryWriteRetryFlow) Execute() error {
	var last error
	for attempt := 0; attempt < 2; attempt++ {
		last = f.state.Next()
		if last == nil {
			return nil
		}
	}
	return last
}

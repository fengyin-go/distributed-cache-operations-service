package service

import "cacheservice/internal/store"

type InvalidationLogRetryFlow struct {
	state *store.InvalidationLogRetryRetryState
}

func NewInvalidationLogRetryFlow(state *store.InvalidationLogRetryRetryState) *InvalidationLogRetryFlow {
	return &InvalidationLogRetryFlow{state: state}
}

func (f *InvalidationLogRetryFlow) Execute() error {
	var last error
	for attempt := 0; attempt < 2; attempt++ {
		last = f.state.Next()
		if last == nil {
			return nil
		}
	}
	return last
}

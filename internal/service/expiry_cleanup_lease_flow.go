package service

import (
	"errors"

	"cacheservice/internal/store"
)

type ExpiryCleanupLeaseFlow struct {
	state *store.ExpiryCleanupLeaseLeaseState
}

func NewExpiryCleanupLeaseFlow(state *store.ExpiryCleanupLeaseLeaseState) *ExpiryCleanupLeaseFlow {
	return &ExpiryCleanupLeaseFlow{state: state}
}

func (f *ExpiryCleanupLeaseFlow) Process(key string, fail bool) error {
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

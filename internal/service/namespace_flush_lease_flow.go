package service

import (
	"errors"

	"cacheservice/internal/store"
)

type NamespaceFlushLeaseFlow struct {
	state *store.NamespaceFlushLeaseLeaseState
}

func NewNamespaceFlushLeaseFlow(state *store.NamespaceFlushLeaseLeaseState) *NamespaceFlushLeaseFlow {
	return &NamespaceFlushLeaseFlow{state: state}
}

func (f *NamespaceFlushLeaseFlow) Process(key string, fail bool) error {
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

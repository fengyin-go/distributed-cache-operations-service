package service

import (
	"errors"

	"cacheservice/internal/store"
)

type WarmupRunLeaseFlow struct {
	state *store.WarmupRunLeaseLeaseState
}

func NewWarmupRunLeaseFlow(state *store.WarmupRunLeaseLeaseState) *WarmupRunLeaseFlow {
	return &WarmupRunLeaseFlow{state: state}
}

func (f *WarmupRunLeaseFlow) Process(key string, fail bool) error {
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

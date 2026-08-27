package service

import (
	"errors"

	"cacheservice/internal/store"
)

type ShardRebalanceLeaseFlow struct {
	state *store.ShardRebalanceLeaseLeaseState
}

func NewShardRebalanceLeaseFlow(state *store.ShardRebalanceLeaseLeaseState) *ShardRebalanceLeaseFlow {
	return &ShardRebalanceLeaseFlow{state: state}
}

func (f *ShardRebalanceLeaseFlow) Process(key string, fail bool) error {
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

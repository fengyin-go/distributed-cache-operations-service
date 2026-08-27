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
	// 无论本轮成功还是失败，都必须结束租约，否则旧状态会拒绝同一分片的再次均衡。
	defer f.state.Release(key, token)
	if fail {
		return errors.New("operation failed")
	}
	return nil
}

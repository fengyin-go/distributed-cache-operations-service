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
	// 错误返回前必须释放租约，因此 defer 在任何可能返回的分支之前注册，
	// 确保 fail 路径也会清理活动租约。
	defer f.state.Release(key, token)
	if fail {
		return errors.New("operation failed")
	}
	return nil
}

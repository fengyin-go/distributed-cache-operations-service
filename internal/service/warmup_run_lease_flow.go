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

// Process 以租约保护执行一次预热任务。
// 获取租约成功后，任何返回路径（含失败路径）都必须释放租约，
// 否则重试同一任务会因租约仍被占用而返回 "lease busy"。
func (f *WarmupRunLeaseFlow) Process(key string, fail bool) error {
	token, ok := f.state.Acquire(key)
	if !ok {
		return errors.New("lease busy")
	}
	// 获取成功后立即注册释放，确保失败路径也会释放租约，允许下一次执行。
	defer f.state.Release(key, token)
	if fail {
		return errors.New("operation failed")
	}
	return nil
}

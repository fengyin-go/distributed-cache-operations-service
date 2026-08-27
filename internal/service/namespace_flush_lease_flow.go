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
	// 释放必须在失败分支之前注册，否则操作失败时租约不会被归还，
	// 导致对同一命名空间重试时一直提示 "lease busy"。
	defer f.state.Release(key, token)
	if fail {
		return errors.New("operation failed")
	}
	return nil
}

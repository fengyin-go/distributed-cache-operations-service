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
		// 只重试临时错误；永久错误（如权限拒绝）保留类别并立即返回。
		if !store.IsTemporaryError(last) {
			return last
		}
	}
	return last
}

package service

import "cacheservice/internal/store"

type EntryWriteRetryFlow struct {
	state *store.EntryWriteRetryRetryState
}

func NewEntryWriteRetryFlow(state *store.EntryWriteRetryRetryState) *EntryWriteRetryFlow {
	return &EntryWriteRetryFlow{state: state}
}

// Execute 推进缓存条目写入。只有临时错误（*RetryFailure 且 Temporary=true）
// 才会重试；遇到永久拒绝或非临时错误立即停止并返回，绝不提交永久拒绝。
func (f *EntryWriteRetryFlow) Execute() error {
	var last error
	for attempt := 0; attempt < 2; attempt++ {
		last = f.state.Next()
		if last == nil {
			return nil
		}
		// 永久拒绝 / 不可重试错误：停止重试，避免重复写入。
		if !store.IsRetryTemporary(last) {
			return last
		}
	}
	return last
}

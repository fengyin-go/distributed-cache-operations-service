package service

import "cacheservice/internal/store"

type AlertStatusRetryFlow struct {
	state *store.AlertStatusRetryRetryState
}

func NewAlertStatusRetryFlow(state *store.AlertStatusRetryRetryState) *AlertStatusRetryFlow {
	return &AlertStatusRetryFlow{state: state}
}

// Execute 执行缓存告警状态写入。仅对临时占用（*RetryFailure{Temporary:true}）
// 进行重试；遇到不可恢复的永久拒绝时原样返回，不重试，避免错误提交。
func (f *AlertStatusRetryFlow) Execute() error {
	var last error
	for attempt := 0; attempt < 2; attempt++ {
		last = f.state.Next()
		if last == nil {
			return nil
		}
		// 不可恢复的永久拒绝：原样返回，不再重试。
		if !store.IsTemporaryRetry(last) {
			return last
		}
		// 临时占用：进入下一轮重试。
	}
	return last
}

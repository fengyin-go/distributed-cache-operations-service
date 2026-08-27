package service

import "cacheservice/internal/store"

type NodeHeartbeatRetryFlow struct {
	state *store.NodeHeartbeatRetryRetryState
}

func NewNodeHeartbeatRetryFlow(state *store.NodeHeartbeatRetryRetryState) *NodeHeartbeatRetryFlow {
	return &NodeHeartbeatRetryFlow{state: state}
}

// Execute 执行缓存节点心跳写入，最多重试 2 次。
// 遇到永久拒绝（不可重试的 RetryFailure）立即停止并返回该错误；
// 只有临时故障才会进入下一轮重试。
func (f *NodeHeartbeatRetryFlow) Execute() error {
	var last error
	for attempt := 0; attempt < 2; attempt++ {
		last = f.state.Next()
		if last == nil {
			return nil
		}
		// 永久拒绝：不可重试，立即停止，避免被当成临时故障重复执行。
		if !store.IsRetryable(last) {
			return last
		}
	}
	return last
}

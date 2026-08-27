package store

import "errors"

// RetryFailure 表示缓存节点心跳写入的一次失败。
// Temporary 为 true 时表示临时故障，可重试；为 false 时表示永久拒绝，必须停止重试。
type RetryFailure struct {
	Temporary bool
	Message   string
}

func (e *RetryFailure) Error() string { return e.Message }

// IsRetryable 报告 err 是否为可重试的临时故障。
// 永久拒绝（Temporary 为 false）或非 RetryFailure 错误均不可重试。
func IsRetryable(err error) bool {
	var f *RetryFailure
	if errors.As(err, &f) {
		return f.Temporary
	}
	return false
}

type NodeHeartbeatRetryRetryState struct {
	steps    []error
	attempts int
	commits  int
}

func NewNodeHeartbeatRetryRetryState(steps ...error) *NodeHeartbeatRetryRetryState {
	return &NodeHeartbeatRetryRetryState{steps: append([]error(nil), steps...)}
}

func (s *NodeHeartbeatRetryRetryState) Next() error {
	s.attempts++
	var err error
	if len(s.steps) > 0 {
		err = s.steps[0]
		s.steps = s.steps[1:]
	}
	if err != nil {
		// 原样返回，保留 RetryFailure 的 Temporary 标记，避免永久拒绝被误判为可重试。
		return err
	}
	s.commits++
	return nil
}

func (s *NodeHeartbeatRetryRetryState) Attempts() int { return s.attempts }
func (s *NodeHeartbeatRetryRetryState) Commits() int  { return s.commits }

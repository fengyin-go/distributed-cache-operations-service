package store

import "errors"

type RetryFailure struct {
	Temporary bool
	Message   string
}

func (e *RetryFailure) Error() string { return e.Message }

// AsRetryFailure 返回 err 中的 *RetryFailure，若 err 不是 RetryFailure 则返回 nil。
func AsRetryFailure(err error) *RetryFailure {
	if err == nil {
		return nil
	}
	var rf *RetryFailure
	if errors.As(err, &rf) {
		return rf
	}
	return nil
}

// IsTemporaryRetry 报告 err 是否为可重试的临时占用。
func IsTemporaryRetry(err error) bool {
	rf := AsRetryFailure(err)
	return rf != nil && rf.Temporary
}

type AlertStatusRetryRetryState struct {
	steps    []error
	attempts int
	commits  int
}

func NewAlertStatusRetryRetryState(steps ...error) *AlertStatusRetryRetryState {
	return &AlertStatusRetryRetryState{steps: append([]error(nil), steps...)}
}

// Next 取出下一个待处理步骤。返回值必须保留原始错误类型
// （尤其是 *RetryFailure），以便上层区分临时占用与永久拒绝，
// 因此不能用 errors.New 重新包装而抹掉类型信息。
func (s *AlertStatusRetryRetryState) Next() error {
	s.attempts++
	var err error
	if len(s.steps) > 0 {
		err = s.steps[0]
		s.steps = s.steps[1:]
	}
	if err != nil {
		return err
	}
	s.commits++
	return nil
}

func (s *AlertStatusRetryRetryState) Attempts() int { return s.attempts }
func (s *AlertStatusRetryRetryState) Commits() int  { return s.commits }

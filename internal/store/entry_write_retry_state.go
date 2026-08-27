package store

import "errors"

type RetryFailure struct {
	Temporary bool
	Message   string
}

func (e *RetryFailure) Error() string { return e.Message }

type EntryWriteRetryRetryState struct {
	steps    []error
	attempts int
	commits  int
}

func NewEntryWriteRetryRetryState(steps ...error) *EntryWriteRetryRetryState {
	return &EntryWriteRetryRetryState{steps: append([]error(nil), steps...)}
}

func (s *EntryWriteRetryRetryState) Next() error {
	s.attempts++
	var err error
	if len(s.steps) > 0 {
		err = s.steps[0]
		s.steps = s.steps[1:]
	}
	if err != nil {
		// 原样返回，保留 *RetryFailure 类型与 Temporary 标志，
		// 以便调用方区分临时错误与永久拒绝。
		return err
	}
	s.commits++
	return nil
}

// IsRetryTemporary 报告 err 是否为可重试的临时错误。
// 永久拒绝（*RetryFailure 且 Temporary=false）以及非 RetryFailure 错误
// 均视为不可重试，调用方应立即停止而非继续提交。
func IsRetryTemporary(err error) bool {
	var f *RetryFailure
	if errors.As(err, &f) {
		return f.Temporary
	}
	return false
}

func (s *EntryWriteRetryRetryState) Attempts() int { return s.attempts }
func (s *EntryWriteRetryRetryState) Commits() int  { return s.commits }

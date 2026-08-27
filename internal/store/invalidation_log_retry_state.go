package store

import "errors"

type RetryFailure struct {
	Temporary bool
	Message   string
}

func (e *RetryFailure) Error() string { return e.Message }

// IsTemporaryError 报告 err 是否为可重试的临时错误。
// 永久错误（Temporary=false）与非 RetryFailure 错误均返回 false。
func IsTemporaryError(err error) bool {
	var rf *RetryFailure
	return errors.As(err, &rf) && rf.Temporary
}

type InvalidationLogRetryRetryState struct {
	steps    []error
	attempts int
	commits  int
}

func NewInvalidationLogRetryRetryState(steps ...error) *InvalidationLogRetryRetryState {
	return &InvalidationLogRetryRetryState{steps: append([]error(nil), steps...)}
}

func (s *InvalidationLogRetryRetryState) Next() error {
	s.attempts++
	if len(s.steps) > 0 {
		err := s.steps[0]
		s.steps = s.steps[1:]
		if err != nil {
			return err
		}
	}
	s.commits++
	return nil
}

func (s *InvalidationLogRetryRetryState) Attempts() int { return s.attempts }
func (s *InvalidationLogRetryRetryState) Commits() int  { return s.commits }

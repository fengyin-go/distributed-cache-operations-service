package store

import "errors"

type RetryFailure struct {
	Temporary bool
	Message   string
}

func (e *RetryFailure) Error() string { return e.Message }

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
	var err error
	if len(s.steps) > 0 {
		err = s.steps[0]
		s.steps = s.steps[1:]
	}
	if err != nil {
		return errors.New(err.Error())
	}
	s.commits++
	return nil
}

func (s *InvalidationLogRetryRetryState) Attempts() int { return s.attempts }
func (s *InvalidationLogRetryRetryState) Commits() int  { return s.commits }

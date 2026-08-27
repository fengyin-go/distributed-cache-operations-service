package store

import "errors"

type RetryFailure struct {
	Temporary bool
	Message   string
}

func (e *RetryFailure) Error() string { return e.Message }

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
		return errors.New(err.Error())
	}
	s.commits++
	return nil
}

func (s *NodeHeartbeatRetryRetryState) Attempts() int { return s.attempts }
func (s *NodeHeartbeatRetryRetryState) Commits() int  { return s.commits }

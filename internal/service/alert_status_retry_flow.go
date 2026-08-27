package service

import "cacheservice/internal/store"

type AlertStatusRetryFlow struct {
	state *store.AlertStatusRetryRetryState
}

func NewAlertStatusRetryFlow(state *store.AlertStatusRetryRetryState) *AlertStatusRetryFlow {
	return &AlertStatusRetryFlow{state: state}
}

func (f *AlertStatusRetryFlow) Execute() error {
	var last error
	for attempt := 0; attempt < 2; attempt++ {
		last = f.state.Next()
		if last == nil {
			return nil
		}
	}
	return last
}

package service

import "cacheservice/internal/store"

type NodeHeartbeatRetryFlow struct {
	state *store.NodeHeartbeatRetryRetryState
}

func NewNodeHeartbeatRetryFlow(state *store.NodeHeartbeatRetryRetryState) *NodeHeartbeatRetryFlow {
	return &NodeHeartbeatRetryFlow{state: state}
}

func (f *NodeHeartbeatRetryFlow) Execute() error {
	var last error
	for attempt := 0; attempt < 2; attempt++ {
		last = f.state.Next()
		if last == nil {
			return nil
		}
	}
	return last
}

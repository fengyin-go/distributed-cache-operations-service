package service

import "cacheservice/internal/store"

type ShardMoveBatchFlow struct{ stream *store.ShardMoveBatchStream }

func NewShardMoveBatchFlow(stream *store.ShardMoveBatchStream) *ShardMoveBatchFlow {
	return &ShardMoveBatchFlow{stream: stream}
}

func (f *ShardMoveBatchFlow) Collect(items []string, failAt int) ([]string, error) {
	out, errs := f.stream.Start(items, failAt)
	values := make([]string, 0)
	for value := range out {
		values = append(values, value)
	}
	return values, <-errs
}

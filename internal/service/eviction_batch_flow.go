package service

import "cacheservice/internal/store"

type EvictionBatchFlow struct{ stream *store.EvictionBatchStream }

func NewEvictionBatchFlow(stream *store.EvictionBatchStream) *EvictionBatchFlow {
	return &EvictionBatchFlow{stream: stream}
}

func (f *EvictionBatchFlow) Collect(items []string, failAt int) ([]string, error) {
	out, errs := f.stream.Start(items, failAt)
	values := make([]string, 0)
	for value := range out {
		values = append(values, value)
	}
	return values, <-errs
}

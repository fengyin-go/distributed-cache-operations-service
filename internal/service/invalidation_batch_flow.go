package service

import "cacheservice/internal/store"

type InvalidationBatchFlow struct {
	stream *store.InvalidationBatchStream
}

func NewInvalidationBatchFlow(stream *store.InvalidationBatchStream) *InvalidationBatchFlow {
	return &InvalidationBatchFlow{stream: stream}
}

func (f *InvalidationBatchFlow) Collect(items []string, failAt int) ([]string, error) {
	out, errs := f.stream.Start(items, failAt)
	values := make([]string, 0)
	for value := range out {
		values = append(values, value)
	}
	return values, <-errs
}

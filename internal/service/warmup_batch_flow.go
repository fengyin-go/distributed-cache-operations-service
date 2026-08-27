package service

import "cacheservice/internal/store"

type WarmupBatchFlow struct{ stream *store.WarmupBatchStream }

func NewWarmupBatchFlow(stream *store.WarmupBatchStream) *WarmupBatchFlow {
	return &WarmupBatchFlow{stream: stream}
}

func (f *WarmupBatchFlow) Collect(items []string, failAt int) ([]string, error) {
	out, errs := f.stream.Start(items, failAt)
	values := make([]string, 0)
	for value := range out {
		values = append(values, value)
	}
	return values, <-errs
}

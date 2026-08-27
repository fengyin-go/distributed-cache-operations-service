package store

import "errors"

type WarmupBatchStream struct{}

func NewWarmupBatchStream() *WarmupBatchStream { return &WarmupBatchStream{} }

func (s *WarmupBatchStream) Start(items []string, failAt int) (<-chan string, <-chan error) {
	out := make(chan string)
	errs := make(chan error, 1)
	go func() {
		defer close(out)
		defer close(errs)
		for index, item := range items {
			if index == failAt {
				errs <- errors.New("stream interrupted")
				return
			}
			out <- item
		}
	}()
	return out, errs
}

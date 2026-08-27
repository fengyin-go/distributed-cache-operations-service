package store

import "errors"

type ShardMoveBatchStream struct{}

func NewShardMoveBatchStream() *ShardMoveBatchStream { return &ShardMoveBatchStream{} }

func (s *ShardMoveBatchStream) Start(items []string, failAt int) (<-chan string, <-chan error) {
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

package store

import "errors"

// ErrStreamInterrupted 表示缓存淘汰批次在中途失败（命中 failAt），
// 消费者应据此判断收到的为部分结果。
var ErrStreamInterrupted = errors.New("stream interrupted")

type EvictionBatchStream struct{}

func NewEvictionBatchStream() *EvictionBatchStream { return &EvictionBatchStream{} }

func (s *EvictionBatchStream) Start(items []string, failAt int) (<-chan string, <-chan error) {
	out := make(chan string)
	errs := make(chan error, 1)
	go func() {
		// 无论正常结束还是中途失败，都要关闭结果流，
		// 否则消费者会阻塞在 range out 上，无法返回部分结果。
		defer close(out)
		defer close(errs)
		for index, item := range items {
			if index == failAt {
				errs <- ErrStreamInterrupted
				return
			}
			out <- item
		}
	}()
	return out, errs
}

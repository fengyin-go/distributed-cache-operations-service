package store

import "errors"

type InvalidationBatchStream struct{}

func NewInvalidationBatchStream() *InvalidationBatchStream { return &InvalidationBatchStream{} }

func (s *InvalidationBatchStream) Start(items []string, failAt int) (<-chan string, <-chan error) {
	out := make(chan string)
	errs := make(chan error, 1)
	go func() {
		// 遇错或正常结束时都立即关闭 out，让消费方 range 能及时收尾，
		// 并返回本轮已收集到的部分结果，避免在首条结果后永久阻塞。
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

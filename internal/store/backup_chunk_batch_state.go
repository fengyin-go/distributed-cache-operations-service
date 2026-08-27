package store

import "errors"

type BackupChunkBatchStream struct{}

func NewBackupChunkBatchStream() *BackupChunkBatchStream { return &BackupChunkBatchStream{} }

func (s *BackupChunkBatchStream) Start(items []string, failAt int) (<-chan string, <-chan error) {
	out := make(chan string)
	errs := make(chan error, 1)
	go func() {
		// 关闭 out 让消费端 range 退出：失败时已收的分块结果随错误一并带回，
		// 正常结束时同样需要关闭以终止消费循环。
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

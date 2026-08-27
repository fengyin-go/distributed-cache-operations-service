package store

import "errors"

// RetryFailure 表示缓存备份清单写入中的一次失败。
// Temporary 区分临时错误（可重试，如短暂繁忙）与永久错误（不应重试，如永久拒绝）。
type RetryFailure struct {
	Temporary bool
	Message   string
}

func (e *RetryFailure) Error() string { return e.Message }

// IsTemporary 报告 err 是否为可重试的临时失败。非 RetryFailure 的错误视为永久错误，
// 因为对未知错误盲目重试可能把非幂等的失败掩盖成"成功"。
func IsTemporary(err error) bool {
	var f *RetryFailure
	if errors.As(err, &f) {
		return f.Temporary
	}
	return false
}

type BackupManifestRetryRetryState struct {
	steps    []error
	attempts int
	commits  int
}

func NewBackupManifestRetryRetryState(steps ...error) *BackupManifestRetryRetryState {
	return &BackupManifestRetryRetryState{steps: append([]error(nil), steps...)}
}

// Next 取出下一个预置错误并原样返回，保留 RetryFailure 的 Temporary 标志，
// 以便上层据此决定是否重试。返回 nil 表示该步写入成功并计入 commits。
func (s *BackupManifestRetryRetryState) Next() error {
	s.attempts++
	var err error
	if len(s.steps) > 0 {
		err = s.steps[0]
		s.steps = s.steps[1:]
	}
	if err != nil {
		return err
	}
	s.commits++
	return nil
}

func (s *BackupManifestRetryRetryState) Attempts() int { return s.attempts }
func (s *BackupManifestRetryRetryState) Commits() int  { return s.commits }

package service

import "cacheservice/internal/store"

type BackupManifestRetryFlow struct {
	state *store.BackupManifestRetryRetryState
}

func NewBackupManifestRetryFlow(state *store.BackupManifestRetryRetryState) *BackupManifestRetryFlow {
	return &BackupManifestRetryFlow{state: state}
}

// Execute 执行缓存备份清单写入，最多重试一次。
// 永久失败（如永久拒绝）立即返回，不再进入下一轮写入；
// 仅临时失败（如短暂繁忙）才重试。这样一次永久拒绝不会因为后续出现成功而留下提交结果。
func (f *BackupManifestRetryFlow) Execute() error {
	var last error
	for attempt := 0; attempt < 2; attempt++ {
		last = f.state.Next()
		if last == nil {
			return nil
		}
		// 永久错误：不再重试，避免永久拒绝进入第二次写入并留下结果。
		if !store.IsTemporary(last) {
			return last
		}
	}
	return last
}

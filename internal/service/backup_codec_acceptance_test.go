package service

import (
	"testing"

	"cacheservice/internal/store"
)

func TestR012BackupCodec(t *testing.T) {
	flow := NewBackupCodecFlow(store.NewBackupCodecResolver(false))
	panicked := false
	value := ""
	func() {
		defer func() { panicked = recover() != nil }()
		value = flow.Resolve("node-a")
	}()
	if panicked || value != "unavailable" {
		t.Fatalf("缓存备份编码组件 must use the disabled fallback without panic: panic=%v value=%q", panicked, value)
	}
}

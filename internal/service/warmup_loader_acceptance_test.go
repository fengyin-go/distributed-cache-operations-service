package service

import (
	"testing"

	"cacheservice/internal/store"
)

func TestR013WarmupLoader(t *testing.T) {
	flow := NewWarmupLoaderFlow(store.NewWarmupLoaderResolver(false))
	panicked := false
	value := ""
	func() {
		defer func() { panicked = recover() != nil }()
		value = flow.Resolve("node-a")
	}()
	if panicked || value != "unavailable" {
		t.Fatalf("缓存预热加载组件 must use the disabled fallback without panic: panic=%v value=%q", panicked, value)
	}
}

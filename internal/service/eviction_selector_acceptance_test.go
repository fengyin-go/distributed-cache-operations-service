package service

import (
	"testing"

	"cacheservice/internal/store"
)

func TestR011EvictionSelector(t *testing.T) {
	flow := NewEvictionSelectorFlow(store.NewEvictionSelectorResolver(false))
	panicked := false
	value := ""
	func() {
		defer func() { panicked = recover() != nil }()
		value = flow.Resolve("node-a")
	}()
	if panicked || value != "unavailable" {
		t.Fatalf("缓存淘汰选择组件 must use the disabled fallback without panic: panic=%v value=%q", panicked, value)
	}
}

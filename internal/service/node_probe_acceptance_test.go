package service

import (
	"testing"

	"cacheservice/internal/store"
)

func TestR015NodeProbe(t *testing.T) {
	flow := NewNodeProbeFlow(store.NewNodeProbeResolver(false))
	panicked := false
	value := ""
	func() {
		defer func() { panicked = recover() != nil }()
		value = flow.Resolve("node-a")
	}()
	if panicked || value != "unavailable" {
		t.Fatalf("缓存节点探测组件 must use the disabled fallback without panic: panic=%v value=%q", panicked, value)
	}
}

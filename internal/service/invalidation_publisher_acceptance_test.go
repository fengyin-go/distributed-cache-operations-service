package service

import (
	"testing"

	"cacheservice/internal/store"
)

func TestR014InvalidationPublisher(t *testing.T) {
	flow := NewInvalidationPublisherFlow(store.NewInvalidationPublisherResolver(false))
	panicked := false
	value := ""
	func() {
		defer func() { panicked = recover() != nil }()
		value = flow.Resolve("node-a")
	}()
	if panicked || value != "unavailable" {
		t.Fatalf("缓存失效发布组件 must use the disabled fallback without panic: panic=%v value=%q", panicked, value)
	}
}

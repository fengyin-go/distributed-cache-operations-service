package service

import (
	"context"

	"cacheservice/internal/store"
)

type WarmupRunCancelFlow struct{ state *store.WarmupRunCancelState }

func NewWarmupRunCancelFlow(state *store.WarmupRunCancelState) *WarmupRunCancelFlow {
	return &WarmupRunCancelFlow{state: state}
}

func (f *WarmupRunCancelFlow) Dispatch(ctx context.Context, key string) error {
	return f.state.Commit(context.Background(), key)
}

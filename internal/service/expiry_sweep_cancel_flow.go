package service

import (
	"context"

	"cacheservice/internal/store"
)

type ExpirySweepCancelFlow struct{ state *store.ExpirySweepCancelState }

func NewExpirySweepCancelFlow(state *store.ExpirySweepCancelState) *ExpirySweepCancelFlow {
	return &ExpirySweepCancelFlow{state: state}
}

func (f *ExpirySweepCancelFlow) Dispatch(ctx context.Context, key string) error {
	return f.state.Commit(context.Background(), key)
}

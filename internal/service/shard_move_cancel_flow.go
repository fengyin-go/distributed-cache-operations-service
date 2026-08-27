package service

import (
	"context"

	"cacheservice/internal/store"
)

type ShardMoveCancelFlow struct{ state *store.ShardMoveCancelState }

func NewShardMoveCancelFlow(state *store.ShardMoveCancelState) *ShardMoveCancelFlow {
	return &ShardMoveCancelFlow{state: state}
}

func (f *ShardMoveCancelFlow) Dispatch(ctx context.Context, key string) error {
	return f.state.Commit(context.Background(), key)
}

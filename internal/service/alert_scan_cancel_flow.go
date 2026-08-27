package service

import (
	"context"

	"cacheservice/internal/store"
)

type AlertScanCancelFlow struct{ state *store.AlertScanCancelState }

func NewAlertScanCancelFlow(state *store.AlertScanCancelState) *AlertScanCancelFlow {
	return &AlertScanCancelFlow{state: state}
}

func (f *AlertScanCancelFlow) Dispatch(ctx context.Context, key string) error {
	return f.state.Commit(context.Background(), key)
}

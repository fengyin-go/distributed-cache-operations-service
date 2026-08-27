package service

import "cacheservice/internal/store"

type WarmupLoaderFlow struct{ resolver store.WarmupLoaderResolver }

func NewWarmupLoaderFlow(resolver store.WarmupLoaderResolver) *WarmupLoaderFlow {
	return &WarmupLoaderFlow{resolver: resolver}
}

func (f *WarmupLoaderFlow) Resolve(key string) string {
	if f.resolver == nil {
		return "unavailable"
	}
	return f.resolver.Resolve(key)
}

package service

import "cacheservice/internal/store"

type EvictionSelectorFlow struct {
	resolver store.EvictionSelectorResolver
}

func NewEvictionSelectorFlow(resolver store.EvictionSelectorResolver) *EvictionSelectorFlow {
	return &EvictionSelectorFlow{resolver: resolver}
}

func (f *EvictionSelectorFlow) Resolve(key string) string {
	if f.resolver == nil {
		return "unavailable"
	}
	return f.resolver.Resolve(key)
}

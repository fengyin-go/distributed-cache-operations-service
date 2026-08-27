package service

import "cacheservice/internal/store"

type InvalidationPublisherFlow struct {
	resolver store.InvalidationPublisherResolver
}

func NewInvalidationPublisherFlow(resolver store.InvalidationPublisherResolver) *InvalidationPublisherFlow {
	return &InvalidationPublisherFlow{resolver: resolver}
}

func (f *InvalidationPublisherFlow) Resolve(key string) string {
	if f.resolver == nil {
		return "unavailable"
	}
	return f.resolver.Resolve(key)
}

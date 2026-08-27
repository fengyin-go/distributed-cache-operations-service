package store

type InvalidationPublisherResolver interface {
	Resolve(string) string
}

type invalidation_publisherResolver struct{ prefix string }

func (r *invalidation_publisherResolver) Resolve(key string) string {
	return r.prefix + key
}

func NewInvalidationPublisherResolver(enabled bool) InvalidationPublisherResolver {
	var resolver *invalidation_publisherResolver
	if enabled {
		resolver = &invalidation_publisherResolver{prefix: "ready:"}
	}
	return resolver
}

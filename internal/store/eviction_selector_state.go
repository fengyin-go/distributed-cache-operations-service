package store

type EvictionSelectorResolver interface {
	Resolve(string) string
}

type eviction_selectorResolver struct{ prefix string }

func (r *eviction_selectorResolver) Resolve(key string) string {
	return r.prefix + key
}

func NewEvictionSelectorResolver(enabled bool) EvictionSelectorResolver {
	var resolver *eviction_selectorResolver
	if enabled {
		resolver = &eviction_selectorResolver{prefix: "ready:"}
	}
	return resolver
}

package store

type WarmupLoaderResolver interface {
	Resolve(string) string
}

type warmup_loaderResolver struct{ prefix string }

func (r *warmup_loaderResolver) Resolve(key string) string {
	return r.prefix + key
}

func NewWarmupLoaderResolver(enabled bool) WarmupLoaderResolver {
	var resolver *warmup_loaderResolver
	if enabled {
		resolver = &warmup_loaderResolver{prefix: "ready:"}
	}
	return resolver
}

package store

type NodeProbeResolver interface {
	Resolve(string) string
}

type node_probeResolver struct{ prefix string }

func (r *node_probeResolver) Resolve(key string) string {
	return r.prefix + key
}

func NewNodeProbeResolver(enabled bool) NodeProbeResolver {
	var resolver *node_probeResolver
	if enabled {
		resolver = &node_probeResolver{prefix: "ready:"}
	}
	return resolver
}

package service

import "cacheservice/internal/store"

type NodeProbeFlow struct{ resolver store.NodeProbeResolver }

func NewNodeProbeFlow(resolver store.NodeProbeResolver) *NodeProbeFlow {
	return &NodeProbeFlow{resolver: resolver}
}

func (f *NodeProbeFlow) Resolve(key string) string {
	if f.resolver == nil {
		return "unavailable"
	}
	return f.resolver.Resolve(key)
}

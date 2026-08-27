package model

import (
	"strings"
	"time"
)

const (
	NodeStatusUp       = "up"
	NodeStatusDown     = "down"
	NodeStatusDraining = "draining"
)

type CacheNode struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Addr          string    `json:"addr"`
	Weight        int       `json:"weight"`
	Status        string    `json:"status"`
	LastHeartbeat time.Time `json:"last_heartbeat"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (n *CacheNode) Validate() error {
	n.Name = strings.TrimSpace(n.Name)
	n.Addr = strings.TrimSpace(n.Addr)
	if n.Name == "" {
		return NewValidationError("name", "节点名称不能为空")
	}
	if n.Addr == "" {
		return NewValidationError("addr", "节点地址不能为空")
	}
	if n.Weight < 0 {
		return NewValidationError("weight", "权重不能为负数")
	}
	if n.Status == "" {
		n.Status = NodeStatusUp
	}
	if n.Status != NodeStatusUp && n.Status != NodeStatusDown && n.Status != NodeStatusDraining {
		return NewValidationError("status", "节点状态不合法")
	}
	return nil
}

type CacheNodeFilter struct {
	Status  string
	Keyword string
}

func (f CacheNodeFilter) Match(n *CacheNode) bool {
	if f.Status != "" && n.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(n.Name), k) && !strings.Contains(strings.ToLower(n.Addr), k) {
			return false
		}
	}
	return true
}

var nodeTransitions = map[string]map[string]bool{
	NodeStatusUp:       {NodeStatusDown: true, NodeStatusDraining: true},
	NodeStatusDown:     {NodeStatusUp: true, NodeStatusDraining: true},
	NodeStatusDraining: {NodeStatusUp: true, NodeStatusDown: true},
}

func NodeCanTransition(from, to string) bool {
	if m, ok := nodeTransitions[from]; ok {
		return m[to]
	}
	return false
}

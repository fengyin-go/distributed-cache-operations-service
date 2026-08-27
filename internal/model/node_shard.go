package model

import (
	"time"
)

const (
	ShardStatusActive   = "active"
	ShardStatusInactive = "inactive"
)

type NodeShard struct {
	ID          string    `json:"id"`
	NodeID      string    `json:"node_id"`
	NamespaceID string    `json:"namespace_id"`
	SlotStart   int       `json:"slot_start"`
	SlotEnd     int       `json:"slot_end"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (s *NodeShard) Validate() error {
	if s.NodeID == "" {
		return NewValidationError("node_id", "节点 ID 不能为空")
	}
	if s.NamespaceID == "" {
		return NewValidationError("namespace_id", "命名空间 ID 不能为空")
	}
	if s.SlotStart < 0 || s.SlotStart > 16383 {
		return NewValidationError("slot_start", "slot 范围必须在 0-16383 之间")
	}
	if s.SlotEnd < 0 || s.SlotEnd > 16383 {
		return NewValidationError("slot_end", "slot 范围必须在 0-16383 之间")
	}
	if s.SlotStart > s.SlotEnd {
		return NewValidationError("slot_range", "slot_start 不能大于 slot_end")
	}
	if s.Status == "" {
		s.Status = ShardStatusActive
	}
	if s.Status != ShardStatusActive && s.Status != ShardStatusInactive {
		return NewValidationError("status", "分片状态不合法")
	}
	return nil
}

func (s *NodeShard) Contains(slot int) bool {
	return slot >= s.SlotStart && slot <= s.SlotEnd
}

type NodeShardFilter struct {
	NodeID      string
	NamespaceID string
	Status      string
}

func (f NodeShardFilter) Match(s *NodeShard) bool {
	if f.NodeID != "" && s.NodeID != f.NodeID {
		return false
	}
	if f.NamespaceID != "" && s.NamespaceID != f.NamespaceID {
		return false
	}
	if f.Status != "" && s.Status != f.Status {
		return false
	}
	return true
}

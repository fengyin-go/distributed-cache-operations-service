package service

import (
	"sort"
	"time"

	"cacheservice/internal/model"
	"cacheservice/pkg/idgen"
)

func (s *Service) CreateNodeShard(input model.NodeShard) (*model.NodeShard, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCacheNode(input.NodeID); err != nil {
		return nil, model.NewValidationError("node_id", "节点不存在")
	}
	if _, err := s.store.GetNamespace(input.NamespaceID); err != nil {
		return nil, model.NewValidationError("namespace_id", "命名空间不存在")
	}
	sh := &model.NodeShard{
		ID:          idgen.Hex(),
		NodeID:      input.NodeID,
		NamespaceID: input.NamespaceID,
		SlotStart:   input.SlotStart,
		SlotEnd:     input.SlotEnd,
		Status:      input.Status,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.store.CreateNodeShard(sh); err != nil {
		return nil, err
	}
	return sh, nil
}

func (s *Service) GetNodeShard(id string) (*model.NodeShard, error) {
	return s.store.GetNodeShard(id)
}

func (s *Service) ListNodeShards(filter model.NodeShardFilter, page, size int) ([]*model.NodeShard, int, error) {
	all := s.store.ListNodeShards()
	matched := make([]*model.NodeShard, 0, len(all))
	for _, sh := range all {
		if filter.Match(sh) {
			matched = append(matched, sh)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.NodeShard{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateNodeShard(id string, input model.NodeShard) (*model.NodeShard, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	sh, err := s.store.GetNodeShard(id)
	if err != nil {
		return nil, err
	}
	sh.SlotStart = input.SlotStart
	sh.SlotEnd = input.SlotEnd
	sh.Status = input.Status
	sh.UpdatedAt = time.Now()
	if err := s.store.UpdateNodeShard(sh); err != nil {
		return nil, err
	}
	return sh, nil
}

func (s *Service) DeleteNodeShard(id string) error {
	if _, err := s.store.GetNodeShard(id); err != nil {
		return err
	}
	return s.store.DeleteNodeShard(id)
}

func (s *Service) MigrateNodeShard(id string, targetNodeID string) (*model.NodeShard, error) {
	if targetNodeID == "" {
		return nil, model.NewValidationError("target_node_id", "目标节点 ID 不能为空")
	}
	if _, err := s.store.GetCacheNode(targetNodeID); err != nil {
		return nil, model.NewValidationError("target_node_id", "目标节点不存在")
	}
	sh, err := s.store.GetNodeShard(id)
	if err != nil {
		return nil, err
	}
	sh.NodeID = targetNodeID
	sh.UpdatedAt = time.Now()
	if err := s.store.UpdateNodeShard(sh); err != nil {
		return nil, err
	}
	_ = s.store.CreateAuditLog(&model.AuditLog{
		ID:          idgen.Hex(),
		NamespaceID: sh.NamespaceID,
		Operation:   model.AuditOperationEvict,
		Key:         "",
		Detail:      "shard migrated to " + targetNodeID,
		At:          time.Now(),
	})
	return sh, nil
}

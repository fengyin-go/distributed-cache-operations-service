package handler

import (
	"net/http"

	"cacheservice/internal/model"
	"cacheservice/pkg/httpx"
)

func (s *Server) registerNodeShardRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/node-shards", s.createNodeShard)
	mux.HandleFunc("GET /api/node-shards", s.listNodeShards)
	mux.HandleFunc("GET /api/node-shards/{id}", s.getNodeShard)
	mux.HandleFunc("PUT /api/node-shards/{id}", s.updateNodeShard)
	mux.HandleFunc("DELETE /api/node-shards/{id}", s.deleteNodeShard)
	mux.HandleFunc("POST /api/node-shards/{id}/migrate", s.migrateNodeShard)
}

type createNodeShardRequest struct {
	NodeID      string `json:"node_id"`
	NamespaceID string `json:"namespace_id"`
	SlotStart   int    `json:"slot_start"`
	SlotEnd     int    `json:"slot_end"`
	Status      string `json:"status"`
}

func (s *Server) createNodeShard(w http.ResponseWriter, r *http.Request) {
	var req createNodeShardRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	sh, err := s.svc.CreateNodeShard(model.NodeShard{
		NodeID:      req.NodeID,
		NamespaceID: req.NamespaceID,
		SlotStart:   req.SlotStart,
		SlotEnd:     req.SlotEnd,
		Status:      req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, sh)
}

func (s *Server) listNodeShards(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.NodeShardFilter{
		NodeID:      r.URL.Query().Get("node_id"),
		NamespaceID: r.URL.Query().Get("namespace_id"),
		Status:      r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListNodeShards(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getNodeShard(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	sh, err := s.svc.GetNodeShard(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sh)
}

type updateNodeShardRequest struct {
	SlotStart int    `json:"slot_start"`
	SlotEnd   int    `json:"slot_end"`
	Status    string `json:"status"`
}

func (s *Server) updateNodeShard(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateNodeShardRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	sh, err := s.svc.UpdateNodeShard(id, model.NodeShard{SlotStart: req.SlotStart, SlotEnd: req.SlotEnd, Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sh)
}

func (s *Server) deleteNodeShard(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteNodeShard(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type migrateNodeShardRequest struct {
	TargetNodeID string `json:"target_node_id"`
}

func (s *Server) migrateNodeShard(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req migrateNodeShardRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	sh, err := s.svc.MigrateNodeShard(id, req.TargetNodeID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sh)
}

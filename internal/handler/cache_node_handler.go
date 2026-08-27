package handler

import (
	"net/http"

	"cacheservice/internal/model"
	"cacheservice/pkg/httpx"
)

func (s *Server) registerCacheNodeRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/cache-nodes", s.createCacheNode)
	mux.HandleFunc("GET /api/cache-nodes", s.listCacheNodes)
	mux.HandleFunc("GET /api/cache-nodes/{id}", s.getCacheNode)
	mux.HandleFunc("PUT /api/cache-nodes/{id}", s.updateCacheNode)
	mux.HandleFunc("DELETE /api/cache-nodes/{id}", s.deleteCacheNode)
	mux.HandleFunc("POST /api/cache-nodes/{id}/heartbeat", s.heartbeatCacheNode)
	mux.HandleFunc("POST /api/cache-nodes/health-check", s.healthCheckNodes)
}

type createCacheNodeRequest struct {
	Name   string `json:"name"`
	Addr   string `json:"addr"`
	Weight int    `json:"weight"`
	Status string `json:"status"`
}

func (s *Server) createCacheNode(w http.ResponseWriter, r *http.Request) {
	var req createCacheNodeRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	n, err := s.svc.CreateCacheNode(model.CacheNode{
		Name:   req.Name,
		Addr:   req.Addr,
		Weight: req.Weight,
		Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, n)
}

func (s *Server) listCacheNodes(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CacheNodeFilter{
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListCacheNodes(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCacheNode(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	n, err := s.svc.GetCacheNode(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, n)
}

type updateCacheNodeRequest struct {
	Name   string `json:"name"`
	Addr   string `json:"addr"`
	Weight int    `json:"weight"`
	Status string `json:"status"`
}

func (s *Server) updateCacheNode(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateCacheNodeRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	n, err := s.svc.UpdateCacheNode(id, model.CacheNode{
		Name:   req.Name,
		Addr:   req.Addr,
		Weight: req.Weight,
		Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, n)
}

func (s *Server) deleteCacheNode(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteCacheNode(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) heartbeatCacheNode(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	n, err := s.svc.HeartbeatCacheNode(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, n)
}

func (s *Server) healthCheckNodes(w http.ResponseWriter, r *http.Request) {
	unhealthy, err := s.svc.HealthCheckNodes()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]interface{}{"unhealthy_nodes": unhealthy})
}

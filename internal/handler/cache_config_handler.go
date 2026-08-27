package handler

import (
	"net/http"

	"cacheservice/internal/model"
	"cacheservice/pkg/httpx"
)

func (s *Server) registerCacheConfigRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/cache-configs", s.createCacheConfig)
	mux.HandleFunc("GET /api/cache-configs", s.listCacheConfigs)
	mux.HandleFunc("GET /api/cache-configs/{id}", s.getCacheConfig)
	mux.HandleFunc("PUT /api/cache-configs/{id}", s.updateCacheConfig)
	mux.HandleFunc("DELETE /api/cache-configs/{id}", s.deleteCacheConfig)
}

type createCacheConfigRequest struct {
	Scope       string `json:"scope"`
	NamespaceID string `json:"namespace_id"`
	Key         string `json:"key"`
	Value       string `json:"value"`
	Description string `json:"description"`
}

func (s *Server) createCacheConfig(w http.ResponseWriter, r *http.Request) {
	var req createCacheConfigRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateCacheConfig(model.CacheConfig{
		Scope:       req.Scope,
		NamespaceID: req.NamespaceID,
		Key:         req.Key,
		Value:       req.Value,
		Description: req.Description,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listCacheConfigs(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CacheConfigFilter{
		Scope:       r.URL.Query().Get("scope"),
		NamespaceID: r.URL.Query().Get("namespace_id"),
		Key:         r.URL.Query().Get("key"),
	}
	items, total, err := s.svc.ListCacheConfigs(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCacheConfig(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.GetCacheConfig(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

type updateCacheConfigRequest struct {
	Value       string `json:"value"`
	Description string `json:"description"`
}

func (s *Server) updateCacheConfig(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateCacheConfigRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.UpdateCacheConfig(id, model.CacheConfig{Value: req.Value, Description: req.Description})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteCacheConfig(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteCacheConfig(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

package handler

import (
	"net/http"

	"cacheservice/internal/model"
	"cacheservice/pkg/httpx"
)

func (s *Server) registerCacheWarmupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/cache-warmups", s.createCacheWarmup)
	mux.HandleFunc("GET /api/cache-warmups", s.listCacheWarmups)
	mux.HandleFunc("GET /api/cache-warmups/{id}", s.getCacheWarmup)
	mux.HandleFunc("PUT /api/cache-warmups/{id}", s.updateCacheWarmup)
	mux.HandleFunc("DELETE /api/cache-warmups/{id}", s.deleteCacheWarmup)
	mux.HandleFunc("POST /api/cache-warmups/{id}/execute", s.executeCacheWarmup)
}

type createCacheWarmupRequest struct {
	NamespaceID string `json:"namespace_id"`
	Pattern     string `json:"pattern"`
}

func (s *Server) createCacheWarmup(w http.ResponseWriter, r *http.Request) {
	var req createCacheWarmupRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	wup, err := s.svc.CreateCacheWarmup(model.CacheWarmup{NamespaceID: req.NamespaceID, Pattern: req.Pattern})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, wup)
}

func (s *Server) listCacheWarmups(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CacheWarmupFilter{
		NamespaceID: r.URL.Query().Get("namespace_id"),
		Status:      r.URL.Query().Get("status"),
		Keyword:     r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListCacheWarmups(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCacheWarmup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	wup, err := s.svc.GetCacheWarmup(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, wup)
}

type updateCacheWarmupRequest struct {
	Pattern  string `json:"pattern"`
	Status   string `json:"status"`
	Progress int    `json:"progress"`
	Result   string `json:"result"`
}

func (s *Server) updateCacheWarmup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateCacheWarmupRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	wup, err := s.svc.UpdateCacheWarmup(id, model.CacheWarmup{Pattern: req.Pattern, Status: req.Status, Progress: req.Progress, Result: req.Result})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, wup)
}

func (s *Server) deleteCacheWarmup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteCacheWarmup(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) executeCacheWarmup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	wup, err := s.svc.ExecuteCacheWarmup(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, wup)
}

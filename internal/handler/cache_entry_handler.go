package handler

import (
	"net/http"

	"cacheservice/internal/model"
	"cacheservice/pkg/httpx"
)

func (s *Server) registerCacheEntryRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/cache-entries", s.setCacheEntry)
	mux.HandleFunc("GET /api/cache-entries", s.listCacheEntries)
	mux.HandleFunc("GET /api/cache-entries/lookup", s.getCacheEntry)
	mux.HandleFunc("DELETE /api/cache-entries/lookup", s.deleteCacheEntry)
}

type setCacheEntryRequest struct {
	NamespaceID string `json:"namespace_id"`
	Key         string `json:"key"`
	Value       string `json:"value"`
	TTLSeconds  int    `json:"ttl_seconds"`
}

func (s *Server) setCacheEntry(w http.ResponseWriter, r *http.Request) {
	var req setCacheEntryRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.SetCacheEntry(model.CacheEntry{
		NamespaceID: req.NamespaceID,
		Key:         req.Key,
		Value:       req.Value,
		TTLSeconds:  req.TTLSeconds,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listCacheEntries(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CacheEntryFilter{
		NamespaceID: r.URL.Query().Get("namespace_id"),
		Keyword:     r.URL.Query().Get("keyword"),
	}
	if r.URL.Query().Get("expired_only") == "true" {
		filter.ExpiredOnly = true
	}
	items, total, err := s.svc.ListCacheEntries(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCacheEntry(w http.ResponseWriter, r *http.Request) {
	namespaceID := r.URL.Query().Get("namespace_id")
	key := r.URL.Query().Get("key")
	e, err := s.svc.GetCacheEntry(namespaceID, key)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteCacheEntry(w http.ResponseWriter, r *http.Request) {
	namespaceID := r.URL.Query().Get("namespace_id")
	key := r.URL.Query().Get("key")
	if err := s.svc.DeleteCacheEntry(namespaceID, key); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

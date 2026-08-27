package handler

import (
	"net/http"

	"cacheservice/internal/model"
	"cacheservice/pkg/httpx"
)

func (s *Server) registerEvictionPolicyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/eviction-policies", s.createEvictionPolicy)
	mux.HandleFunc("GET /api/eviction-policies", s.listEvictionPolicies)
	mux.HandleFunc("GET /api/eviction-policies/{id}", s.getEvictionPolicy)
	mux.HandleFunc("PUT /api/eviction-policies/{id}", s.updateEvictionPolicy)
	mux.HandleFunc("DELETE /api/eviction-policies/{id}", s.deleteEvictionPolicy)
}

type createEvictionPolicyRequest struct {
	NamespaceID string `json:"namespace_id"`
	Strategy    string `json:"strategy"`
	MaxEntries  int    `json:"max_entries"`
}

func (s *Server) createEvictionPolicy(w http.ResponseWriter, r *http.Request) {
	var req createEvictionPolicyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateEvictionPolicy(model.EvictionPolicy{
		NamespaceID: req.NamespaceID,
		Strategy:    req.Strategy,
		MaxEntries:  req.MaxEntries,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listEvictionPolicies(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.EvictionPolicyFilter{
		NamespaceID: r.URL.Query().Get("namespace_id"),
		Strategy:    r.URL.Query().Get("strategy"),
	}
	items, total, err := s.svc.ListEvictionPolicies(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getEvictionPolicy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	e, err := s.svc.GetEvictionPolicy(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateEvictionPolicyRequest struct {
	Strategy   string `json:"strategy"`
	MaxEntries int    `json:"max_entries"`
}

func (s *Server) updateEvictionPolicy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateEvictionPolicyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateEvictionPolicy(id, model.EvictionPolicy{
		Strategy:   req.Strategy,
		MaxEntries: req.MaxEntries,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteEvictionPolicy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteEvictionPolicy(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

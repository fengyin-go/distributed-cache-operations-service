package handler

import (
	"net/http"

	"cacheservice/internal/model"
	"cacheservice/pkg/httpx"
)

func (s *Server) registerInvalidationLogRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/invalidation-logs", s.createInvalidationLog)
	mux.HandleFunc("GET /api/invalidation-logs", s.listInvalidationLogs)
	mux.HandleFunc("GET /api/invalidation-logs/{id}", s.getInvalidationLog)
	mux.HandleFunc("DELETE /api/invalidation-logs/{id}", s.deleteInvalidationLog)
}

type createInvalidationLogRequest struct {
	EntryID     string `json:"entry_id"`
	NamespaceID string `json:"namespace_id"`
	Reason      string `json:"reason"`
}

func (s *Server) createInvalidationLog(w http.ResponseWriter, r *http.Request) {
	var req createInvalidationLogRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	l, err := s.svc.CreateInvalidationLog(model.InvalidationLog{
		EntryID:     req.EntryID,
		NamespaceID: req.NamespaceID,
		Reason:      req.Reason,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, l)
}

func (s *Server) listInvalidationLogs(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.InvalidationLogFilter{
		NamespaceID: r.URL.Query().Get("namespace_id"),
		Reason:      r.URL.Query().Get("reason"),
	}
	items, total, err := s.svc.ListInvalidationLogs(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getInvalidationLog(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	l, err := s.svc.GetInvalidationLog(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, l)
}

func (s *Server) deleteInvalidationLog(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteInvalidationLog(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

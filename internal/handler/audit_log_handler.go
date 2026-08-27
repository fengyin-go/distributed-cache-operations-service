package handler

import (
	"net/http"

	"cacheservice/internal/model"
	"cacheservice/pkg/httpx"
)

func (s *Server) registerAuditLogRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/audit-logs", s.createAuditLog)
	mux.HandleFunc("GET /api/audit-logs", s.listAuditLogs)
	mux.HandleFunc("GET /api/audit-logs/{id}", s.getAuditLog)
	mux.HandleFunc("DELETE /api/audit-logs/{id}", s.deleteAuditLog)
}

type createAuditLogRequest struct {
	NamespaceID string `json:"namespace_id"`
	Operation   string `json:"operation"`
	Key         string `json:"key"`
	Detail      string `json:"detail"`
}

func (s *Server) createAuditLog(w http.ResponseWriter, r *http.Request) {
	var req createAuditLogRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	a, err := s.svc.CreateAuditLog(model.AuditLog{
		NamespaceID: req.NamespaceID,
		Operation:   req.Operation,
		Key:         req.Key,
		Detail:      req.Detail,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, a)
}

func (s *Server) listAuditLogs(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.AuditLogFilter{
		NamespaceID: r.URL.Query().Get("namespace_id"),
		Operation:   r.URL.Query().Get("operation"),
		Keyword:     r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListAuditLogs(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getAuditLog(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := s.svc.GetAuditLog(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

func (s *Server) deleteAuditLog(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteAuditLog(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

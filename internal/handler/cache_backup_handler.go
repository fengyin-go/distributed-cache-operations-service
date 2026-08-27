package handler

import (
	"net/http"

	"cacheservice/internal/model"
	"cacheservice/pkg/httpx"
)

func (s *Server) registerCacheBackupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/cache-backups", s.createCacheBackup)
	mux.HandleFunc("GET /api/cache-backups", s.listCacheBackups)
	mux.HandleFunc("GET /api/cache-backups/{id}", s.getCacheBackup)
	mux.HandleFunc("POST /api/cache-backups/{id}/execute", s.executeCacheBackup)
	mux.HandleFunc("POST /api/cache-backups/{id}/restore", s.restoreCacheBackup)
	mux.HandleFunc("DELETE /api/cache-backups/{id}", s.deleteCacheBackup)
}

type createCacheBackupRequest struct {
	NamespaceID string `json:"namespace_id"`
	BackupType  string `json:"backup_type"`
}

func (s *Server) createCacheBackup(w http.ResponseWriter, r *http.Request) {
	var req createCacheBackupRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	b, err := s.svc.CreateCacheBackup(model.CacheBackup{NamespaceID: req.NamespaceID, BackupType: req.BackupType})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, b)
}

func (s *Server) listCacheBackups(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CacheBackupFilter{
		NamespaceID: r.URL.Query().Get("namespace_id"),
		BackupType:  r.URL.Query().Get("backup_type"),
		Status:      r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListCacheBackups(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCacheBackup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	b, err := s.svc.GetCacheBackup(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, b)
}

func (s *Server) executeCacheBackup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	b, err := s.svc.ExecuteCacheBackup(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, b)
}

func (s *Server) restoreCacheBackup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	b, err := s.svc.RestoreCacheBackup(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, b)
}

func (s *Server) deleteCacheBackup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteCacheBackup(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

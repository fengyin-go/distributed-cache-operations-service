package handler

import (
	"net/http"
	"time"

	"cacheservice/internal/model"
	"cacheservice/pkg/httpx"
)

func (s *Server) registerHitStatRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/hit-stats", s.createHitStat)
	mux.HandleFunc("GET /api/hit-stats", s.listHitStats)
	mux.HandleFunc("GET /api/hit-stats/{id}", s.getHitStat)
	mux.HandleFunc("GET /api/hit-stats/summary", s.getHitStatSummary)
	mux.HandleFunc("DELETE /api/hit-stats/{id}", s.deleteHitStat)
}

type createHitStatRequest struct {
	NamespaceID string    `json:"namespace_id"`
	WindowStart time.Time `json:"window_start"`
	Hits        int       `json:"hits"`
	Misses      int       `json:"misses"`
}

func (s *Server) createHitStat(w http.ResponseWriter, r *http.Request) {
	var req createHitStatRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	h, err := s.svc.CreateHitStat(model.HitStat{
		NamespaceID: req.NamespaceID,
		WindowStart: req.WindowStart,
		Hits:        req.Hits,
		Misses:      req.Misses,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, h)
}

func (s *Server) listHitStats(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.HitStatFilter{
		NamespaceID: r.URL.Query().Get("namespace_id"),
	}
	if v := r.URL.Query().Get("window_from"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			filter.WindowFrom = t
		}
	}
	if v := r.URL.Query().Get("window_to"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			filter.WindowTo = t
		}
	}
	items, total, err := s.svc.ListHitStats(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getHitStat(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	h, err := s.svc.GetHitStat(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, h)
}

func (s *Server) getHitStatSummary(w http.ResponseWriter, r *http.Request) {
	namespaceID := r.URL.Query().Get("namespace_id")
	summary, err := s.svc.GetHitStatSummary(namespaceID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, summary)
}

func (s *Server) deleteHitStat(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteHitStat(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

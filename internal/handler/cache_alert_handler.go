package handler

import (
	"net/http"

	"cacheservice/internal/model"
	"cacheservice/pkg/httpx"
)

func (s *Server) registerCacheAlertRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/cache-alerts", s.createCacheAlert)
	mux.HandleFunc("GET /api/cache-alerts", s.listCacheAlerts)
	mux.HandleFunc("GET /api/cache-alerts/{id}", s.getCacheAlert)
	mux.HandleFunc("PUT /api/cache-alerts/{id}", s.updateCacheAlert)
	mux.HandleFunc("POST /api/cache-alerts/{id}/resolve", s.resolveCacheAlert)
	mux.HandleFunc("DELETE /api/cache-alerts/{id}", s.deleteCacheAlert)
	mux.HandleFunc("POST /api/cache-alerts/check", s.checkCacheAlerts)
}

type createCacheAlertRequest struct {
	NamespaceID  string  `json:"namespace_id"`
	AlertType    string  `json:"alert_type"`
	Threshold    float64 `json:"threshold"`
	CurrentValue float64 `json:"current_value"`
	Message      string  `json:"message"`
}

func (s *Server) createCacheAlert(w http.ResponseWriter, r *http.Request) {
	var req createCacheAlertRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	a, err := s.svc.CreateCacheAlert(model.CacheAlert{
		NamespaceID:  req.NamespaceID,
		AlertType:    req.AlertType,
		Threshold:    req.Threshold,
		CurrentValue: req.CurrentValue,
		Message:      req.Message,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, a)
}

func (s *Server) listCacheAlerts(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CacheAlertFilter{
		NamespaceID: r.URL.Query().Get("namespace_id"),
		AlertType:   r.URL.Query().Get("alert_type"),
		Status:      r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListCacheAlerts(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCacheAlert(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := s.svc.GetCacheAlert(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

type updateCacheAlertRequest struct {
	AlertType    string  `json:"alert_type"`
	Threshold    float64 `json:"threshold"`
	CurrentValue float64 `json:"current_value"`
	Status       string  `json:"status"`
	Message      string  `json:"message"`
}

func (s *Server) updateCacheAlert(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateCacheAlertRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	a, err := s.svc.UpdateCacheAlert(id, model.CacheAlert{
		AlertType:    req.AlertType,
		Threshold:    req.Threshold,
		CurrentValue: req.CurrentValue,
		Status:       req.Status,
		Message:      req.Message,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

func (s *Server) resolveCacheAlert(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := s.svc.ResolveCacheAlert(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

func (s *Server) deleteCacheAlert(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteCacheAlert(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) checkCacheAlerts(w http.ResponseWriter, r *http.Request) {
	namespaceID := r.URL.Query().Get("namespace_id")
	alerts, err := s.svc.CheckAndCreateAlerts(namespaceID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]interface{}{"alerts": alerts})
}

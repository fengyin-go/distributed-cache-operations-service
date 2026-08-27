package handler

import (
	"net/http"

	"cacheservice/pkg/httpx"
)

func (s *Server) registerExportRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/export/summary", s.exportSummary)
}

func (s *Server) exportSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := s.svc.ExportSummary()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, summary)
}

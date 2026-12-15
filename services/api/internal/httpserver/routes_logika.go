package httpserver

import (
	"errors"
	"net/http"

	"lesson/api/internal/curriculumsvc"
)

// registerLogikaRoutes: materi belajar Latihan Logika di apps/web
// (/logika/materi). Nyawa & kunci gak dicek di sini -- dicek pas challenge
// dimulai (POST /app/challenges/{id}/start).
func registerLogikaRoutes(mux *http.ServeMux, s *Server) {
	mux.HandleFunc("GET /app/logika/materials", s.handleLogikaMaterials)
	mux.HandleFunc("GET /app/logika/materials/{code}", s.handleLogikaMaterial)
}

func (s *Server) handleLogikaMaterials(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.authenticate(r); !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	items, err := s.curriculum.ListLogikaMaterials(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleLogikaMaterial(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.authenticate(r); !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	detail, err := s.curriculum.GetLogikaMaterial(r.Context(), r.PathValue("code"))
	if errors.Is(err, curriculumsvc.ErrMaterialNotFound) {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error")
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

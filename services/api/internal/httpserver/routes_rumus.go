package httpserver

import (
	"errors"
	"net/http"

	"lesson/api/internal/rumussvc"
)

// registerRumusRoutes: game Logika "Rumus" di apps/web (/logika/rumus) --
// soal di-generate & dicek server, tanpa nyawa.
func registerRumusRoutes(mux *http.ServeMux, s *Server) {
	mux.HandleFunc("GET /app/rumus/modes", s.handleRumusModes)
	mux.HandleFunc("POST /app/rumus/sessions", s.handleRumusStart)
	mux.HandleFunc("POST /app/rumus/sessions/{sessionId}/check", s.handleRumusCheck)
}

func writeRumusError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, rumussvc.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found")
	case errors.Is(err, rumussvc.ErrInvalidAnswer):
		writeError(w, http.StatusBadRequest, "invalid_answer")
	case errors.Is(err, rumussvc.ErrWrongRound):
		writeError(w, http.StatusConflict, "wrong_round")
	case errors.Is(err, rumussvc.ErrFinished):
		writeError(w, http.StatusConflict, "session_finished")
	default:
		writeError(w, http.StatusInternalServerError, "internal_error")
	}
}

func (s *Server) handleRumusModes(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.authenticate(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	modes, err := s.rumus.ListModes(r.Context(), claims.Subject)
	if err != nil {
		writeRumusError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, modes)
}

type rumusStartRequest struct {
	Mode  rumussvc.Mode `json:"mode"`
	Level string        `json:"level"`
}

func (s *Server) handleRumusStart(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.authenticate(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req rumusStartRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	result, err := s.rumus.Start(r.Context(), claims.Subject, req.Mode, req.Level)
	if err != nil {
		writeRumusError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleRumusCheck(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.authenticate(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req rumussvc.Answer
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	result, err := s.rumus.Check(r.Context(), claims.Subject, r.PathValue("sessionId"), req)
	if err != nil {
		writeRumusError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

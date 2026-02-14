package httpapi

import (
	"encoding/json"
	"net/http"
	"sync"

	"colosseum/internal/arena"
)

type Server struct {
	sessions map[string]*arena.Session
	mutex    sync.Mutex
}

type createSessionRequest struct {
	ID     string        `json:"id"`
	Agents []arena.Agent `json:"agents"`
}

type temperatureRequest struct {
	Temperature float64 `json:"temperature"`
}

type injectRequest struct {
	AgentID string `json:"agent_id"`
	Content string `json:"content"`
}

func NewServer() *Server {
	return &Server{
		sessions: make(map[string]*arena.Session),
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/sessions", s.handleSessions)
	mux.HandleFunc("/sessions/", s.handleSession)
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleSessions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var req createSessionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid payload")
			return
		}
		if req.ID == "" {
			writeError(w, http.StatusBadRequest, "id required")
			return
		}
		s.mutex.Lock()
		defer s.mutex.Unlock()
		if _, ok := s.sessions[req.ID]; ok {
			writeError(w, http.StatusConflict, "session exists")
			return
		}
		s.sessions[req.ID] = arena.NewSession(req.ID, req.Agents)
		writeJSON(w, http.StatusCreated, s.sessions[req.ID].Snapshot())
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	parts := splitPath(path)
	if len(parts) < 2 {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	sessionID := parts[1]
	session, ok := s.getSession(sessionID)
	if !ok {
		writeError(w, http.StatusNotFound, "session not found")
		return
	}

	if len(parts) == 2 && r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, session.Snapshot())
		return
	}

	if len(parts) < 3 {
		writeError(w, http.StatusNotFound, "not found")
		return
	}

	switch parts[2] {
	case "turn":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		messages, err := session.NextTurn()
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"messages": messages,
			"heat":     session.Snapshot().Heat,
		})
	case "temperature":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req temperatureRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid payload")
			return
		}
		session.SetTemperature(req.Temperature)
		writeJSON(w, http.StatusOK, session.Snapshot())
	case "inject":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req injectRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid payload")
			return
		}
		msg := session.Inject(req.AgentID, req.Content)
		writeJSON(w, http.StatusOK, msg)
	default:
		writeError(w, http.StatusNotFound, "not found")
	}
}

func (s *Server) getSession(id string) (*arena.Session, bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	val, ok := s.sessions[id]
	return val, ok
}

func splitPath(path string) []string {
	parts := []string{}
	start := 0
	for start < len(path) {
		for start < len(path) && path[start] == '/' {
			start++
		}
		if start >= len(path) {
			break
		}
		end := start
		for end < len(path) && path[end] != '/' {
			end++
		}
		parts = append(parts, path[start:end])
		start = end
	}
	return parts
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

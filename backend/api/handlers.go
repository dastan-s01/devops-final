package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/dastan-s01/devops-final/backend/config"
)

type Server struct {
	store *Store
	cfg   config.Config
}

func NewServer(store *Store, cfg config.Config) *Server {
	return &Server{store: store, cfg: cfg}
}

func (s *Server) Routes() {
	http.HandleFunc("/health", s.health)
	http.HandleFunc("/todos", s.todosHandler)
	http.HandleFunc("/todos/", s.todoAction) // e.g., PATCH /todos/1/done
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func (s *Server) todosHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := s.store.ListTodos()
		if err != nil {
			http.Error(w, "cannot list todos", http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(list)
	case http.MethodPost:
		var body struct{ Title string `json:"title"` }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad body", http.StatusBadRequest)
			return
		}
		if body.Title == "" {
			http.Error(w, "title is required", http.StatusBadRequest)
			return
		}
		id, err := s.store.CreateTodo(body.Title)
		if err != nil {
			http.Error(w, "cannot create", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]int64{"id": id})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) todoAction(w http.ResponseWriter, r *http.Request) {
	// path: /todos/{id}/done
	parts := strings.Split(r.URL.Path, "/")
	// parts: ["", "todos", "{id}", "done"]
	if len(parts) < 4 {
		http.NotFound(w, r)
		return
	}
	idStr := parts[2]
	action := parts[3]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	if action == "done" && r.Method == http.MethodPatch {
		if err := s.store.MarkDone(id); err != nil {
			http.Error(w, "cannot mark done", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.NotFound(w, r)
}
package main

import (
	"encoding/json"
	"log"
	"net/http"
	
	"github.com/jcar787/consistent-hashing/internal/ring"
)

// Server wraps our ring and HTTP handlers
type Server struct {
	r *ring.HashRing
}

func main() {
	// Start with 100 virtual nodes per physical node, replication = 1
	s := &Server{r: ring.New(100, 1)}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/nodes", s.nodes)
	mux.HandleFunc("/nodes/", s.deleteNode)
	mux.HandleFunc("/lookup", s.lookup)
	mux.HandleFunc("/replication", s.replication)
	
	addr := ":8080"
	log.Printf("listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

// /nodes supports
// GET /nodes -> list nodes
// POST /nodes { "id" : "node-a" } -> add node

func (s *Server) nodes(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		nodes := s.r.Nodes()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"nodes": nodes})
	
	case http.MethodPost:
		var req struct {
			ID string `json:"id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" {
			http.Error(w, "bad request", http.StatusBadRequest)
		}
		s.r.AddNode(ring.NodeID(req.ID))
		w.WriteHeader(http.StatusCreated)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) deleteNode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	const prefix = "/nodes/"
	if len(r.URL.Path) <= len(prefix) {
		http.Error(w, "missind id", http.StatusBadRequest)
		return
	}
	id := r.URL.Path[len(prefix):]
	if id == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}
	s.r.RemoveNode(ring.NodeID(id))
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) lookup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	key := r.URL.Query().Get("key")
	if key == "" {
		http.Error(w, "missing key", http.StatusBadRequest)
		return
	}
	
	owners, err := s.r.Lookup(key)
	if err != nil {
		// occurs if the ring has no nodes
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"key":    key,
		"owners": owners,
	})
}

func (s *Server) replication(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]int{
			"replication": s.r.Replication(),
		})
	case http.MethodPost:
		var req struct {
			Replication int `json: "replication"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		// We let the ring coerce <= 0 to 1, but we can also guard here
		if req.Replication <= 0 {
			http.Error(w, "replication must be > 0", http.StatusBadRequest)
			return
		}
		s.r.SetReplication(req.Replication)
		
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]int{
			"replication": s.r.Replication(),
		})
	
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

package main

import (
	"log"
	"net/http"
	
	"github.com/jcar787/consistent-hashing/internal/ring"
)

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

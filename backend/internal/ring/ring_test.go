package ring

import (
	"testing"
)

func TestHashRing_Lookup_EmptyRing(t *testing.T) {
	r := New(100, 1)
	if _, err := r.Lookup("any"); err == nil {
		t.Fatalf("expected error on empty ring, got nil")
	}
}

func TestHashRing_Lookup_SingleNodeStable(t *testing.T) {
	r := New(100, 1)
	r.AddNode("node-a")
	
	keys := []string{"user:1", "user:2", "session:abc", "order#999"}
	
	for _, k := range keys {
		owners1, err := r.Lookup(k)
		if err != nil {
			t.Fatalf("lookup (%q) unexpected error: %v", k, err)
		}
		if len(owners1) != 1 {
			t.Fatalf("expected 1 owner with R=1, got %d", len(owners1))
		}
		if owners1[0] != "node-a" {
			t.Fatalf("expected node-a got %v", owners1)
		}
		
		owners2, err := r.Lookup(k)
		if err != nil {
			t.Fatalf("lookup(%q) second call error: %v", k, err)
		}
		
		if owners2[0] != owners1[0] {
			t.Fatalf("non-deterministic mapping for %q: %v vs %v", k, owners1, owners2)
		}
	}
}

func TestHashRing_Lookup_ReplicationDistinctAndCapped(t *testing.T) {
	t.Run("R=2, returns two distinct owners", func(t *testing.T) {
		r := New(100, 1)
		r.AddNode("node-a")
		r.AddNode("node-b")
		r.AddNode("node-c")
		r.SetReplication(2)
		
		keys := []string{"k1", "k2", "user:42", "session:abc", "order#999"}
		for _, k := range keys {
			owners, err := r.Lookup(k)
			if err != nil {
				t.Fatalf("lookup(%q): %v", k, err)
			}
			if len(owners) != 2 {
				t.Fatalf("expected 2 owners got %d", len(owners))
			}
			
			if owners[0] == owners[1] {
				t.Fatalf("owners not distinct for %q: %v", k, owners)
			}
		}
	})
	
	// subtest B
	t.Run("R greater than nodes is capped", func(t *testing.T) {
		r := New(100, 1)
		r.AddNode("node-a")
		r.AddNode("node-b")
		r.SetReplication(5)
		
		owners, err := r.Lookup("any-key")
		if err != nil {
			t.Fatalf("lookup error: %v", err)
		}
		
		if len(owners) != 2 {
			t.Fatalf("expected 2 owners (capped), got %d", len(owners))
		}
		
		if owners[0] == owners[1] {
			t.Fatalf("owners should be distinct got %v", owners)
		}
	})
}

func TestHashRing_RemoveNode_BasicBehavior(t *testing.T) {
	r := New(100, 1)
	r.AddNode("node-a")
	r.AddNode("node-b")
	r.AddNode("node-c")
	
	keys := []string{"k1", "k2", "k3", "k4", "k5", "k6", "k7", "k8"}
	
	before := make(map[string]NodeID, len(keys))
	for _, k := range keys {
		owners, err := r.Lookup(k)
		if err != nil {
			t.Fatalf("lookup(%q) before removal: %v", k, err)
		}
		before[k] = owners[0]
	}
	
	r.RemoveNode("node-b")
	
	change := 0
	for _, k := range keys {
		owners, err := r.Lookup(k)
		
		if err != nil {
			t.Fatalf("lookup(%q) after removal %v", k, err)
		}
		
		if owners[0] == "node-b" {
			t.Fatalf("removed node-b still returned for key %q", k)
		}
		
		if owners[0] != before[k] {
			change++
		}
	}
	
	if change == 0 {
		t.Fatalf("expected at least one key to remap after removing a node; none changed")
	}
	
	r.RemoveNode("node-b")
	nodes := r.Nodes()
	if len(nodes) != 2 {
		t.Fatalf("expected 2 nodes remaining after removing node-b got %d", len(nodes))
	}
	
	r.RemoveNode("node-a")
	r.RemoveNode("node-c")
	if _, err := r.Lookup("any"); err == nil {
		t.Fatalf("expected error on empty ring after removing all nodes")
	}
}

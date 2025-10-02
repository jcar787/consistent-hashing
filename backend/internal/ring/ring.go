package ring

import (
	"errors"
	"hash/fnv"
	"sort"
	"strconv"
	"sync"
)

// NodeID names a physical node
type NodeID string

// HashRing holds the in-memory consistent-hashing ring.
// No methods yet - we're just defining the shape

type HashRing struct {
	mu           sync.RWMutex        // guards all fields below
	vnodesPer    int                 // virtual nodes per physical node
	replication  int                 // how many distinct owners to return per key
	keys         []uint32            // sorted ring positions (virtual node hashes)
	vnodeToNode  map[uint32]NodeID   // ring position -> physical node
	nodeToVNodes map[NodeID][]uint32 // physical node -> its virtual positions
}

// New returns a pointer to a ready-to-use HashRing.
// If vnodesPer <= 0, it defaults to 100
// If replication <= 0, it defaults to 1
func New(vnodesPer, replication int) *HashRing {
	if vnodesPer <= 0 {
		vnodesPer = 100
	}
	if replication <= 0 {
		replication = 1
	}
	
	return &HashRing{
		vnodesPer:   vnodesPer,
		replication: replication,
		// key starts empty; we'll append as nodes are added.
		vnodeToNode:  make(map[uint32]NodeID),
		nodeToVNodes: make(map[NodeID][]uint32),
	}
}

// hashKey turns an arbitrary string into a 32-bit position on the ring
func hashKey(s string) uint32 {
	h := fnv.New32a() // FNV-1a 32-bit
	_, _ = h.Write([]byte(s))
	return h.Sum32()
}

// AddNode inserts a physical node and all of its virtual nodes.
// Adding the same node twice is a no-op (idempotent)
func (r *HashRing) AddNode(id NodeID) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	// if already present, nothing to do
	if _, exists := r.nodeToVNodes[id]; exists {
		return
	}
	
	vns := make([]uint32, 0, r.vnodesPer)
	for i := 0; i < r.vnodesPer; i++ {
		// each virtual node has a stable label: "<id>#<i>"
		h := hashKey(string(id) + "#" + strconv.Itoa(i))
		
		// extremely rare: if a hash collides with an existing vnode, linearly probe forward
		for {
			if _, taken := r.vnodeToNode[h]; !taken {
				break
			}
			h++
		}
		
		// place this virtual node on the ring
		r.vnodeToNode[h] = id
		vns = append(vns, h)
		r.keys = append(r.keys, h)
	}
	
	// keep the ring positions sorted so we can do O(log N) lookups
	sort.Slice(r.keys, func(i, j int) bool { return r.keys[i] < r.keys[j] })
	
	// remember which positions belong to this physical node (for fast removal)
	r.nodeToVNodes[id] = vns
}

// Nodes returns the current physical node IDs in sorted order
func (r *HashRing) Nodes() []NodeID {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	out := make([]NodeID, 0, len(r.nodeToVNodes))
	for id := range r.nodeToVNodes {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// Lookup finds up to R distinct owners for a key by walking clockwise from the key's hash
// Returns an error if the ring has no nodes
func (r *HashRing) Lookup(key string) ([]NodeID, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	if len(r.keys) == 0 {
		return nil, errors.New("ring is empty")
	}
	
	// cap the desired replication by the number of distinct physical nodes
	want := r.replication
	if want > len(r.nodeToVNodes) {
		want = len(r.nodeToVNodes)
	}
	
	h := hashKey(key)
	
	// binary search: first index with keys[i] >= h
	idx := sort.Search(len(r.keys), func(i int) bool { return r.keys[i] >= h })
	if idx == len(r.keys) {
		idx = 0 // wrap to the start of the ring
	}
	res := make([]NodeID, 0, want)
	seen := make(map[NodeID]struct{}, want)
	
	// walk clockwise around the ring, skipping duplicates, until we have 'want' owners
	for i := 0; len(res) < want && i < len(r.keys); i++ {
		pos := r.keys[(idx+i)%len(r.keys)]
		n := r.vnodeToNode[pos]
		
		if _, dup := seen[n]; dup {
			continue
		}
		seen[n] = struct{}{}
		res = append(res, n)
	}
	return res, nil
}

// SetReplication changes the replication factor (R). Values <=0 are coerced to 1.
func (r *HashRing) SetReplication(rep int) {
	if rep <= 0 {
		rep = 1
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	
	r.replication = rep
}

// Replication returns the current replication factor (R).
func (r *HashRing) Replication() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.replication
}

// RemoveNode deletes a physical node and all of its virtual nodes.
// Removing a non-existent node is a no-op (idempotent)
func (r *HashRing) RemoveNode(id NodeID) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	vns, ok := r.nodeToVNodes[id]
	if !ok {
		return
	}
	
	// delete each of its virtual positions from the map
	for _, h := range vns {
		delete(r.vnodeToNode, h)
	}
	
	// rebuild the sorted keys slice from what's left
	r.keys = r.keys[:0]
	for h := range r.vnodeToNode {
		r.keys = append(r.keys, h)
	}
	sort.Slice(r.keys, func(i, j int) bool { return r.keys[i] < r.keys[j] })
	
	// forget the node
	delete(r.nodeToVNodes, id)
	
}

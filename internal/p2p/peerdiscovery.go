package p2p

import (
	"math/rand"
	"sync"
	"time"
)

// PeerDiscovery manages known peers and peer discovery.
type PeerDiscovery struct {
	knownPeers map[string]struct{} // IP:port strings
	mtx        sync.Mutex
}

// NewPeerDiscovery creates a new PeerDiscovery instance.
func NewPeerDiscovery() *PeerDiscovery {
	return &PeerDiscovery{
		knownPeers: make(map[string]struct{}),
	}
}

// AddPeer adds a peer address to the known peers list safely.
func (pd *PeerDiscovery) AddPeer(addr string) {
	pd.mtx.Lock()
	defer pd.mtx.Unlock()
	pd.knownPeers[addr] = struct{}{}
}

// RemovePeer removes a peer address.
func (pd *PeerDiscovery) RemovePeer(addr string) {
	pd.mtx.Lock()
	defer pd.mtx.Unlock()
	delete(pd.knownPeers, addr)
}

// GetRandomPeers returns up to n random peer addresses.
func (pd *PeerDiscovery) GetRandomPeers(n int) []string {
	pd.mtx.Lock()
	defer pd.mtx.Unlock()

	var peers []string
	for addr := range pd.knownPeers {
		peers = append(peers, addr)
	}

	// Shuffle peers slice - Fisher–Yates algorithm
	rand.Seed(time.Now().UnixNano())
	for i := len(peers) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		peers[i], peers[j] = peers[j], peers[i]
	}

	if n > len(peers) {
		n = len(peers)
	}
	return peers[:n]
}

// PeerCount returns the number of known peers.
func (pd *PeerDiscovery) PeerCount() int {
	pd.mtx.Lock()
	defer pd.mtx.Unlock()
	return len(pd.knownPeers)
}

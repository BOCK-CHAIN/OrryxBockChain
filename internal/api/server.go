package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/iPlatinuum/Orryx/internal/consensus"
	"github.com/iPlatinuum/Orryx/internal/p2p"
	"github.com/iPlatinuum/Orryx/internal/types"
	"github.com/sirupsen/logrus"
)

type APIServer struct {
	Mempool       *consensus.Mempool
	Chain         *consensus.Chain
	P2PManager    *p2p.P2PManager
	PeerDiscovery *p2p.PeerDiscovery
	startTime     time.Time
}

func NewAPIServer(mempool *consensus.Mempool, chain *consensus.Chain, p2pMgr *p2p.P2PManager, pd *p2p.PeerDiscovery) *APIServer {
	return &APIServer{
		Mempool:       mempool,
		Chain:         chain,
		P2PManager:    p2pMgr,
		PeerDiscovery: pd,
		startTime:     time.Now(),
	}
}

// Accept TX via POST /sendtx
func (api *APIServer) handleSendTx(w http.ResponseWriter, r *http.Request) {
	var tx types.Tx
	err := json.NewDecoder(r.Body).Decode(&tx)
	if err != nil {
		logrus.Info("Failed to decode tx: %v", err)
		http.Error(w, "bad tx", http.StatusBadRequest)
		return
	}
	logrus.Info("Received tx: %+v", tx)
	api.Mempool.AddTx(&tx)
	w.Write([]byte("ok"))
}

// Query block by height: GET /block?height=#
func (api *APIServer) handleBlock(w http.ResponseWriter, r *http.Request) {
	//heightParam := r.URL.Query().Get("height")
	// You will need code to convert heightParam to int and fetch from api.Chain
	// Example:
	// block := api.Chain.GetBlockByHeight(height)
	// json.NewEncoder(w).Encode(block)
}

// Network status HTTP handler
func (api *APIServer) handleNetStatus(w http.ResponseWriter, r *http.Request) {
	status := map[string]interface{}{
		"peer_count": api.PeerDiscovery.PeerCount(),
		"uptime":     time.Since(api.startTime).String(),
		// Add more stats if needed
	}
	json.NewEncoder(w).Encode(status)
}

// Main HTTP serve method
func (api *APIServer) Start(addr string) error {
	http.HandleFunc("/sendtx", api.handleSendTx)
	http.HandleFunc("/block", api.handleBlock)
	http.HandleFunc("/netstatus", api.handleNetStatus)
	// Add more endpoints as needed
	return http.ListenAndServe(addr, nil)
}

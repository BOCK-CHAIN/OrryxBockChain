package p2p

import (
	"context"
	"encoding/json"
	"net"
	"sync"

	"github.com/iPlatinuum/Orryx/internal/consensus"
	"github.com/iPlatinuum/Orryx/internal/state"
	"github.com/iPlatinuum/Orryx/internal/types"
	log "github.com/sirupsen/logrus"
)

// MessageType enumeration
type MessageType string

const (
	MsgTx    MessageType = "tx"
	MsgBlock MessageType = "block"
	MsgPing  MessageType = "ping"
	MsgPong  MessageType = "pong"
)

// Message carries a generic network message
type Message struct {
	Type MessageType
	Data json.RawMessage
}

// Peer represents a connection to a single peer node
type Peer struct {
	conn     net.Conn
	addr     string
	incoming chan Message
	outgoing chan Message
	quit     chan struct{}
}

// P2PManager manages connected peers and messaging
type P2PManager struct {
	peers    map[string]*Peer
	mtx      sync.Mutex
	mempool  *consensus.Mempool
	engine   *consensus.Engine
	incoming chan Message
	vset     *consensus.ValidatorSet
	stateMgr *state.State
}

// NewP2PManager creates manager with mempool and consensus engine
func NewP2PManager(mp *consensus.Mempool, eng *consensus.Engine, vset *consensus.ValidatorSet, stateMgr *state.State) *P2PManager {
	return &P2PManager{
		peers:    make(map[string]*Peer),
		mempool:  mp,
		engine:   eng,
		incoming: make(chan Message, 100),
		vset:     vset,
		stateMgr: stateMgr,
	}
}

// AddPeer connects and starts handling a peer
func (mgr *P2PManager) AddPeer(ctx context.Context, address string) error {
	conn, err := net.Dial("tcp", address)
	if err != nil {
		return err
	}
	p := &Peer{
		conn:     conn,
		addr:     address,
		incoming: make(chan Message),
		outgoing: make(chan Message),
		quit:     make(chan struct{}),
	}
	mgr.mtx.Lock()
	mgr.peers[address] = p
	mgr.mtx.Unlock()

	go p.readLoop(ctx, mgr)
	go p.writeLoop(ctx)

	return nil
}

// BroadcastMessage sends a message to all connected peers
func (mgr *P2PManager) BroadcastMessage(msg Message) {
	mgr.mtx.Lock()
	defer mgr.mtx.Unlock()
	for _, peer := range mgr.peers {
		peer.outgoing <- msg
	}
}

// Handle incoming messages (assumes JSON-encoded)
func (mgr *P2PManager) HandleIncoming() {
	for msg := range mgr.incoming {
		switch msg.Type {
		case MsgTx:
			var tx types.Tx
			if err := json.Unmarshal(msg.Data, &tx); err != nil {
				log.WithError(err).Warn("Failed to decode transaction")
				break
			}
			err := mgr.mempool.AddTx(&tx, mgr.vset, mgr.stateMgr)
			if err != nil {
				log.WithError(err).Warn("Rejected transaction")
				// Optionally: broadcast error reason to peer or client
				break
			}
			log.Info("Transaction added to mempool")
		case MsgBlock:
			var block types.Block
			if err := json.Unmarshal(msg.Data, &block); err != nil {
				log.WithError(err).Warn("Failed to decode block")
				break
			}
			prevBlock := ... // Get previous block from state or storage
			if err := consensus.ValidateBlock(&block, prevBlock, mgr.vset, mgr.stateMgr); err != nil {
				log.WithError(err).Warn("Rejected block")
				break
			}
			// Apply block to state/storage
			err := mgr.engine.CommitBlock(&block)
			if err != nil {
				log.WithError(err).Error("Failed to commit block")
				break
			}
			log.WithField("height", block.Header.Height).Info("Block committed")
		case MsgPing:
			// Respond with Pong (implementation as needed)
		}
	}
}

func (p *Peer) readLoop(ctx context.Context, mgr *P2PManager) {
	dec := json.NewDecoder(p.conn)
	for {
		select {
		case <-ctx.Done():
			log.WithField("peer", p.addr).Info("Peer read loop shutting down")
			return
		default:
			var msg Message
			if err := dec.Decode(&msg); err != nil {
				log.WithError(err).WithField("peer", p.addr).Warn("Peer read error")
				close(p.quit)
				return
			}
			mgr.incoming <- msg
		}
	}
}

func (p *Peer) writeLoop(ctx context.Context) {
	enc := json.NewEncoder(p.conn)
	for {
		select {
		case msg := <-p.outgoing:
			if err := enc.Encode(msg); err != nil {
				log.WithError(err).WithField("peer", p.addr).Warn("Peer write error")
				return
			}
		case <-ctx.Done():
			log.WithField("peer", p.addr).Info("Peer write loop shutting down")
			return
		}
	}
}

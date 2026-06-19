package raft

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	bolt "go.etcd.io/bbolt"
)

type Role string

const (
	Follower  Role = "follower"
	Candidate Role = "candidate"
	Leader    Role = "leader"
)

type RaftNode struct {
	id    int
	peers []string // gRPC addresses e.g. ["node2:7002", ...]

	// Persistent state
	currentTerm int
	votedFor    int
	log         []LogEntry

	// Volatile state
	role        Role
	leaderId    int
	commitIndex int
	lastApplied int

	// Leader-only volatile state
	nextIndex  []int
	matchIndex []int

	mu            sync.RWMutex
	electionTimer *time.Timer
	db            *bolt.DB
	applyCh       chan LogEntry
	pool          *grpcPool

	kvStore map[string]string
	kvMu    sync.RWMutex

	// Metrics
	electionCount  prometheus.Counter
	heartbeatsSent prometheus.Counter
	logLengthGauge prometheus.Gauge
	commitGauge    prometheus.Gauge
	termGauge      prometheus.Gauge
	roleGauge      prometheus.Gauge

	stopCh chan struct{}
}

func NewRaftNode(id int, peers []string, db *bolt.DB, reg prometheus.Registerer) *RaftNode {
	electionCount := prometheus.NewCounter(prometheus.CounterOpts{
		Name:        "raft_elections_total",
		Help:        "Total elections started",
		ConstLabels: prometheus.Labels{"node": fmt.Sprintf("%d", id)},
	})
	heartbeatsSent := prometheus.NewCounter(prometheus.CounterOpts{
		Name:        "raft_heartbeats_sent_total",
		Help:        "Heartbeats sent (leader only)",
		ConstLabels: prometheus.Labels{"node": fmt.Sprintf("%d", id)},
	})
	logLengthGauge := prometheus.NewGauge(prometheus.GaugeOpts{
		Name:        "raft_log_length",
		Help:        "Number of entries in the log",
		ConstLabels: prometheus.Labels{"node": fmt.Sprintf("%d", id)},
	})
	commitGauge := prometheus.NewGauge(prometheus.GaugeOpts{
		Name:        "raft_commit_index",
		Help:        "Highest committed log index",
		ConstLabels: prometheus.Labels{"node": fmt.Sprintf("%d", id)},
	})
	termGauge := prometheus.NewGauge(prometheus.GaugeOpts{
		Name:        "raft_current_term",
		Help:        "Current term number",
		ConstLabels: prometheus.Labels{"node": fmt.Sprintf("%d", id)},
	})
	roleGauge := prometheus.NewGauge(prometheus.GaugeOpts{
		Name:        "raft_role",
		Help:        "0=follower 1=candidate 2=leader",
		ConstLabels: prometheus.Labels{"node": fmt.Sprintf("%d", id)},
	})

	reg.MustRegister(electionCount, heartbeatsSent, logLengthGauge, commitGauge, termGauge, roleGauge)

	n := &RaftNode{
		id:             id,
		peers:          peers,
		votedFor:       -1,
		role:           Follower,
		leaderId:       -1,
		db:             db,
		applyCh:        make(chan LogEntry, 256),
		kvStore:        make(map[string]string),
		pool:           newGRPCPool(),
		electionCount:  electionCount,
		heartbeatsSent: heartbeatsSent,
		logLengthGauge: logLengthGauge,
		commitGauge:    commitGauge,
		termGauge:      termGauge,
		roleGauge:      roleGauge,
		stopCh:         make(chan struct{}),
	}

	n.loadState()
	return n
}

func (n *RaftNode) Start() {
	// Sync gauges with loaded state
	n.termGauge.Set(float64(n.currentTerm))
	n.logLengthGauge.Set(float64(len(n.log)))
	n.commitGauge.Set(float64(n.commitIndex))
	n.roleGauge.Set(0) // start as follower

	go n.applyLoop()
	n.resetElectionTimer()
	log.Printf("[node%d] started, term=%d, log=%d entries", n.id, n.currentTerm, len(n.log))
}

func (n *RaftNode) Stop() {
	close(n.stopCh)
	if n.electionTimer != nil {
		n.electionTimer.Stop()
	}
}

func (n *RaftNode) applyLoop() {
	for {
		select {
		case entry := <-n.applyCh:
			n.applyEntry(entry)
		case <-n.stopCh:
			return
		}
	}
}

func (n *RaftNode) applyEntry(entry LogEntry) {
	var key string
	if _, err := fmt.Sscanf(entry.Command, "SET %s", &key); err == nil {
		for i, ch := range key {
			if ch == '=' {
				value := key[i+1:]
				key = key[:i]
				n.kvMu.Lock()
				n.kvStore[key] = value
				n.kvMu.Unlock()
				log.Printf("[node%d] applied SET %s=%s idx=%d", n.id, key, value, entry.Index)
				return
			}
		}
	}
}

func (n *RaftNode) becomeFollower(term int) {
	n.role = Follower
	n.currentTerm = term
	n.votedFor = -1
	n.leaderId = -1
	n.roleGauge.Set(0)
	n.termGauge.Set(float64(term))
	n.persistState()
	n.resetElectionTimer()
}

func (n *RaftNode) becomeLeader() {
	if n.role != Candidate {
		return
	}
	n.role = Leader
	n.leaderId = n.id
	n.roleGauge.Set(2)

	// Initialize nextIndex and matchIndex
	n.nextIndex = make([]int, len(n.peers))
	n.matchIndex = make([]int, len(n.peers))
	for i := range n.peers {
		n.nextIndex[i] = len(n.log)
		n.matchIndex[i] = -1
	}

	log.Printf("[node%d] became LEADER for term %d", n.id, n.currentTerm)

	// Stop election timer — leader sends heartbeats instead
	if n.electionTimer != nil {
		n.electionTimer.Stop()
	}

	go n.heartbeatLoop()
}

func (n *RaftNode) heartbeatLoop() {
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			n.mu.RLock()
			isLeader := n.role == Leader
			n.mu.RUnlock()
			if !isLeader {
				return
			}
			n.broadcastAppendEntries()
			n.heartbeatsSent.Inc()
		case <-n.stopCh:
			return
		}
	}
}

func (n *RaftNode) applyCommitted() {
	for n.lastApplied < n.commitIndex {
		n.lastApplied++
		if n.lastApplied < len(n.log) {
			entry := n.log[n.lastApplied]
			select {
			case n.applyCh <- entry:
			default:
			}
		}
	}
	n.commitGauge.Set(float64(n.commitIndex))
}

// GetState returns a snapshot of the node state (safe to call without lock — acquires internally)
func (n *RaftNode) GetState() map[string]interface{} {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return map[string]interface{}{
		"id":          n.id,
		"role":        string(n.role),
		"term":        n.currentTerm,
		"votedFor":    n.votedFor,
		"logLength":   len(n.log),
		"commitIndex": n.commitIndex,
		"leaderId":    n.leaderId,
		"peers":       n.peers,
	}
}

func (n *RaftNode) GetKV(key string) (string, bool) {
	n.kvMu.RLock()
	defer n.kvMu.RUnlock()
	v, ok := n.kvStore[key]
	return v, ok
}

func (n *RaftNode) IsLeader() bool {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.role == Leader
}

func (n *RaftNode) Propose(command string) error {
	n.mu.Lock()
	if n.role != Leader {
		n.mu.Unlock()
		return fmt.Errorf("not leader")
	}
	entry := LogEntry{
		Index:   len(n.log),
		Term:    n.currentTerm,
		Command: command,
	}
	n.log = append(n.log, entry)
	n.logLengthGauge.Set(float64(len(n.log)))
	n.persistState()
	n.mu.Unlock()

	// Immediately replicate
	n.broadcastAppendEntries()

	// Wait for commit with timeout
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		n.mu.RLock()
		committed := n.commitIndex >= entry.Index
		n.mu.RUnlock()
		if committed {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}
	return fmt.Errorf("timeout waiting for commit")
}

// WriteHandler handles POST /write
func (n *RaftNode) WriteHandler(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	if body.Key == "" {
		http.Error(w, "key required", http.StatusBadRequest)
		return
	}
	cmd := fmt.Sprintf("SET %s=%s", body.Key, body.Value)
	if err := n.Propose(cmd); err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "committed"})
}

// ReadHandler handles GET /read?key=x
func (n *RaftNode) ReadHandler(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	if key == "" {
		http.Error(w, "key required", http.StatusBadRequest)
		return
	}
	val, ok := n.GetKV(key)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"key":    key,
		"value":  val,
		"found":  ok,
		"source": fmt.Sprintf("node%d", n.id),
	})
}

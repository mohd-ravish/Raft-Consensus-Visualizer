package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

var nodeAddrs []string

func init() {
	nodesEnv := os.Getenv("NODES")
	if nodesEnv != "" {
		nodeAddrs = strings.Split(nodesEnv, ",")
	}
}

type NodeState struct {
	ID          int      `json:"id"`
	Role        string   `json:"role"`
	Term        int      `json:"term"`
	VotedFor    int      `json:"votedFor"`
	LogLength   int      `json:"logLength"`
	CommitIndex int      `json:"commitIndex"`
	LeaderID    int      `json:"leaderId"`
	Peers       []string `json:"peers"`
	Alive       bool     `json:"alive"`
	Partitioned bool     `json:"partitioned"`
}

type ClusterState struct {
	Term      int         `json:"term"`
	Leader    int         `json:"leader"`
	Nodes     []NodeState `json:"nodes"`
	LogLength int         `json:"logLength"`
	Faults    []string    `json:"faults"`
}

var (
	crashedMu   sync.RWMutex
	crashed     = make(map[string]bool)
	partitioned = make(map[string]bool)
)

func MarkCrashed(containerName string, c bool) {
	crashedMu.Lock()
	defer crashedMu.Unlock()
	crashed[containerName] = c
}

func MarkPartitioned(containerName string, p bool) {
	crashedMu.Lock()
	defer crashedMu.Unlock()
	partitioned[containerName] = p
}

func ClearAllFaults() {
	crashedMu.Lock()
	defer crashedMu.Unlock()
	for k := range crashed {
		delete(crashed, k)
	}
	for k := range partitioned {
		delete(partitioned, k)
	}
}

func ClusterStateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	var wg sync.WaitGroup
	states := make([]NodeState, len(nodeAddrs))
	var faults []string

	for i, addr := range nodeAddrs {
		wg.Add(1)
		go func(i int, addr string) {
			defer wg.Done()
			parts := strings.Split(addr, ":")
			hostName := parts[0] // e.g. "node1"
			port := parts[1]

			url := fmt.Sprintf("http://%s:%s/state", hostName, port)
			client := &http.Client{Timeout: 500 * time.Millisecond}
			resp, err := client.Get(url)

			crashedMu.RLock()
			isCrashed := crashed[hostName]
			isPart := partitioned[hostName]
			crashedMu.RUnlock()

			if err != nil || resp == nil {
				states[i] = NodeState{
					ID:          i + 1,
					Alive:       false,
					Partitioned: isPart,
				}
				faults = append(faults, fmt.Sprintf("node%d:unreachable", i+1))
				return
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)

			var raw map[string]interface{}
			if err := json.Unmarshal(body, &raw); err != nil {
				states[i] = NodeState{ID: i + 1, Alive: false}
				return
			}

			ns := NodeState{
				ID:          getInt(raw, "id"),
				Role:        getString(raw, "role"),
				Term:        getInt(raw, "term"),
				VotedFor:    getInt(raw, "votedFor"),
				LogLength:   getInt(raw, "logLength"),
				CommitIndex: getInt(raw, "commitIndex"),
				LeaderID:    getInt(raw, "leaderId"),
				Alive:       !isCrashed,
				Partitioned: isPart,
			}
			if ns.ID == 0 {
				ns.ID = i + 1
			}
			if isCrashed {
				faults = append(faults, fmt.Sprintf("node%d:crashed", i+1))
			}
			if isPart {
				faults = append(faults, fmt.Sprintf("node%d:partitioned", i+1))
			}
			states[i] = ns
		}(i, addr)
	}
	wg.Wait()

	// Find leader and max term
	leaderID := -1
	maxTerm := 0
	maxLog := 0
	for _, s := range states {
		if s.Term > maxTerm {
			maxTerm = s.Term
		}
		if s.Role == "leader" {
			leaderID = s.ID
		}
		if s.LogLength > maxLog {
			maxLog = s.LogLength
		}
	}

	cs := ClusterState{
		Term:      maxTerm,
		Leader:    leaderID,
		Nodes:     states,
		LogLength: maxLog,
		Faults:    faults,
	}
	json.NewEncoder(w).Encode(cs)
}

func WriteProxyHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		return
	}

	// Find leader from cluster state
	leaderAddr := findLeader()
	if leaderAddr == "" {
		http.Error(w, "no leader available", http.StatusServiceUnavailable)
		return
	}

	// Forward the request
	url := fmt.Sprintf("http://%s/write", leaderAddr)
	req, err := http.NewRequest(http.MethodPost, url, r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

func ReadProxyHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	key := r.URL.Query().Get("key")
	if key == "" {
		http.Error(w, "key required", http.StatusBadRequest)
		return
	}

	// Try each node
	for _, addr := range nodeAddrs {
		parts := strings.Split(addr, ":")
		url := fmt.Sprintf("http://%s:%s/read?key=%s", parts[0], parts[1], key)
		client := &http.Client{Timeout: 500 * time.Millisecond}
		resp, err := client.Get(url)
		if err != nil {
			continue
		}
		defer resp.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		io.Copy(w, resp.Body)
		return
	}
	http.Error(w, "no nodes available", http.StatusServiceUnavailable)
}

func findLeader() string {
	type nodeResp struct {
		Role     string `json:"role"`
		LeaderID int    `json:"leaderId"`
	}
	for _, addr := range nodeAddrs {
		parts := strings.Split(addr, ":")
		url := fmt.Sprintf("http://%s:%s/state", parts[0], parts[1])
		client := &http.Client{Timeout: 300 * time.Millisecond}
		resp, err := client.Get(url)
		if err != nil {
			continue
		}
		defer resp.Body.Close()
		var nr nodeResp
		json.NewDecoder(resp.Body).Decode(&nr)
		if nr.Role == "leader" {
			return fmt.Sprintf("%s:%s", parts[0], parts[1])
		}
	}
	return ""
}

func getInt(m map[string]interface{}, key string) int {
	if v, ok := m[key]; ok {
		switch x := v.(type) {
		case float64:
			return int(x)
		case int:
			return x
		}
	}
	return 0
}

func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"

	"github.com/gorilla/mux"
)

func LatencyHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	vars := mux.Vars(r)
	id := vars["id"]

	var body struct {
		MS int `json:"ms"`
	}
	json.NewDecoder(r.Body).Decode(&body)

	containerName := resolveNode(id)
	if containerName == "" {
		http.Error(w, "unknown node id", http.StatusBadRequest)
		return
	}

	// Clear existing qdisc
	exec.Command("docker", "exec", containerName, "tc", "qdisc", "del", "dev", "eth0", "root").Run()

	if body.MS > 0 {
		exec.Command("docker", "exec", containerName,
			"tc", "qdisc", "add", "dev", "eth0", "root", "netem", "delay", fmt.Sprintf("%dms", body.MS),
		).Run()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"container": containerName,
		"latencyMs": body.MS,
	})
}

func PacketLossHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	vars := mux.Vars(r)
	id := vars["id"]

	var body struct {
		Pct int `json:"pct"`
	}
	json.NewDecoder(r.Body).Decode(&body)

	containerName := resolveNode(id)
	if containerName == "" {
		http.Error(w, "unknown node id", http.StatusBadRequest)
		return
	}

	exec.Command("docker", "exec", containerName, "tc", "qdisc", "del", "dev", "eth0", "root").Run()

	if body.Pct > 0 {
		exec.Command("docker", "exec", containerName,
			"tc", "qdisc", "add", "dev", "eth0", "root", "netem", "loss", fmt.Sprintf("%d%%", body.Pct),
		).Run()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"container":  containerName,
		"packetLoss": body.Pct,
	})
}

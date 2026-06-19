package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"strings"

	"github.com/gorilla/mux"
)

func CrashHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	vars := mux.Vars(r)
	id := vars["id"]

	containerName := resolveNode(id)
	if containerName == "" {
		http.Error(w, "unknown node id", http.StatusBadRequest)
		return
	}

	out, err := exec.Command("docker", "stop", containerName).CombinedOutput()
	if err != nil {
		http.Error(w, fmt.Sprintf("stop failed: %v — %s", err, out), http.StatusInternalServerError)
		return
	}

	MarkCrashed(containerName, true)
	log.Printf("FAULT: crashed %s", containerName)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":    "crashed",
		"container": containerName,
	})
}

func ReviveHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	vars := mux.Vars(r)
	id := vars["id"]

	containerName := resolveNode(id)
	if containerName == "" {
		http.Error(w, "unknown node id", http.StatusBadRequest)
		return
	}

	out, err := exec.Command("docker", "start", containerName).CombinedOutput()
	if err != nil {
		http.Error(w, fmt.Sprintf("start failed: %v — %s", err, out), http.StatusInternalServerError)
		return
	}

	MarkCrashed(containerName, false)
	log.Printf("REVIVE: revived %s", containerName)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":    "revived",
		"container": containerName,
	})
}

func ReviveAllHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")

	revived := []string{}
	for i := 1; i <= 5; i++ {
		name := fmt.Sprintf("node%d", i)
		exec.Command("docker", "start", name).Run()
		removePartitionFromContainer(name)
		revived = append(revived, name)
	}
	ClearAllFaults()
	log.Println("REVIVE: all nodes revived")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "revived",
		"nodes":  revived,
	})
}

// resolveNode converts "leader", "1", "node1" → "node1"
func resolveNode(id string) string {
	if id == "leader" {
		return findLeaderContainer()
	}
	id = strings.TrimPrefix(id, "node")
	switch id {
	case "1", "2", "3", "4", "5":
		return "node" + id
	}
	return ""
}

func findLeaderContainer() string {
	addr := findLeader()
	if addr == "" {
		return "node1"
	}
	parts := strings.Split(addr, ":")
	return parts[0]
}

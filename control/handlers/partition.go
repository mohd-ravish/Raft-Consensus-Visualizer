package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os/exec"

	"github.com/gorilla/mux"
)

func PartitionHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	vars := mux.Vars(r)
	id := vars["id"]

	containerName := resolveNode(id)
	if containerName == "" {
		http.Error(w, "unknown node id", http.StatusBadRequest)
		return
	}

	// Insert DROP rules for all traffic, allow loopback and established connections
	cmds := [][]string{
		{"iptables", "-I", "INPUT", "-j", "DROP"},
		{"iptables", "-I", "OUTPUT", "-j", "DROP"},
		{"iptables", "-I", "INPUT", "-i", "lo", "-j", "ACCEPT"},
		{"iptables", "-I", "OUTPUT", "-o", "lo", "-j", "ACCEPT"},
		{"iptables", "-I", "INPUT", "-m", "state", "--state", "ESTABLISHED,RELATED", "-j", "ACCEPT"},
	}

	for _, cmd := range cmds {
		args := append([]string{"exec", containerName}, cmd...)
		exec.Command("docker", args...).Run()
	}

	MarkPartitioned(containerName, true)
	log.Printf("FAULT: partitioned %s", containerName)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":    "partitioned",
		"container": containerName,
	})
}

func HealHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")

	for i := 1; i <= 5; i++ {
		name := fmt.Sprintf("node%d", i)
		removePartitionFromContainer(name)
		MarkPartitioned(name, false)
	}
	log.Printf("HEAL: removed all partitions")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "healed"})
}

func removePartitionFromContainer(containerName string) {
	cmds := [][]string{
		{"iptables", "-F", "INPUT"},
		{"iptables", "-F", "OUTPUT"},
		{"iptables", "-P", "INPUT", "ACCEPT"},
		{"iptables", "-P", "OUTPUT", "ACCEPT"},
	}
	for _, cmd := range cmds {
		args := append([]string{"exec", containerName}, cmd...)
		exec.Command("docker", args...).Run()
	}
}

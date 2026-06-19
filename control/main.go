package main

import (
	"log"
	"net/http"

	"raft-control/handlers"

	"github.com/gorilla/mux"
)

func main() {
	r := mux.NewRouter()

	// CORS middleware
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			if req.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, req)
		})
	})

	// Cluster state
	r.HandleFunc("/cluster-state", handlers.ClusterStateHandler).Methods("GET", "OPTIONS")

	// KV proxy
	r.HandleFunc("/write", handlers.WriteProxyHandler).Methods("POST", "OPTIONS")
	r.HandleFunc("/read", handlers.ReadProxyHandler).Methods("GET")

	// Fault injection
	r.HandleFunc("/crash/{id}", handlers.CrashHandler).Methods("POST", "OPTIONS")
	r.HandleFunc("/revive/{id}", handlers.ReviveHandler).Methods("POST", "OPTIONS")
	r.HandleFunc("/revive-all", handlers.ReviveAllHandler).Methods("POST", "OPTIONS")
	r.HandleFunc("/partition/{id}", handlers.PartitionHandler).Methods("POST", "OPTIONS")
	r.HandleFunc("/heal", handlers.HealHandler).Methods("POST", "OPTIONS")
	r.HandleFunc("/latency/{id}", handlers.LatencyHandler).Methods("POST", "OPTIONS")
	r.HandleFunc("/packet-loss/{id}", handlers.PacketLossHandler).Methods("POST", "OPTIONS")

	log.Println("Control API listening on :9000")
	if err := http.ListenAndServe(":9000", r); err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"

	"raft-node/internal/api"
	"raft-node/internal/metrics"
	"raft-node/internal/raft"
	raftgrpc "raft-node/internal/rpc"
	pb "raft-node/internal/rpc/proto"

	"google.golang.org/grpc"

	bolt "go.etcd.io/bbolt"
)

func main() {
	nodeID, err := strconv.Atoi(getEnv("NODE_ID", "1"))
	if err != nil {
		log.Fatalf("invalid NODE_ID: %v", err)
	}

	httpPort := getEnv("HTTP_PORT", "8001")
	grpcPort := getEnv("GRPC_PORT", "7001")
	dataDir := getEnv("DATA_DIR", "/data")
	peersEnv := getEnv("PEERS", "")

	var peers []string
	if peersEnv != "" {
		peers = strings.Split(peersEnv, ",")
	}

	// Open BoltDB
	dbPath := fmt.Sprintf("%s/raft-%d.db", dataDir, nodeID)
	os.MkdirAll(dataDir, 0755)
	db, err := bolt.Open(dbPath, 0600, nil)
	if err != nil {
		log.Fatalf("failed to open boltdb: %v", err)
	}
	defer db.Close()

	// Prometheus registry
	reg := metrics.NewRegistry()

	// Create Raft node
	node := raft.NewRaftNode(nodeID, peers, db, reg)
	node.Start()

	// Start gRPC server
	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatalf("failed to listen on grpc port %s: %v", grpcPort, err)
	}
	grpcServer := grpc.NewServer()
	pb.RegisterRaftServiceServer(grpcServer, raftgrpc.NewRaftServer(node))
	go func() {
		log.Printf("[node%d] gRPC listening on :%s", nodeID, grpcPort)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("gRPC serve error: %v", err)
		}
	}()

	// HTTP API
	mux := http.NewServeMux()
	mux.HandleFunc("/state", api.StateHandler(node))
	mux.HandleFunc("/health", api.HealthHandler)
	mux.HandleFunc("/write", api.WriteHandler(node))
	mux.HandleFunc("/read", api.ReadHandler(node))
	mux.Handle("/metrics", metrics.Handler(reg))

	log.Printf("[node%d] HTTP listening on :%s", nodeID, httpPort)
	if err := http.ListenAndServe(":"+httpPort, mux); err != nil {
		log.Fatalf("HTTP serve error: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

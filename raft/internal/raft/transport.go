package raft

import (
	"context"
	"sync"
	"time"

	pb "raft-node/internal/rpc/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type grpcPool struct {
	mu      sync.Mutex
	clients map[string]pb.RaftServiceClient
	conns   map[string]*grpc.ClientConn
}

func newGRPCPool() *grpcPool {
	return &grpcPool{
		clients: make(map[string]pb.RaftServiceClient),
		conns:   make(map[string]*grpc.ClientConn),
	}
}

func (p *grpcPool) get(addr string) (pb.RaftServiceClient, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if c, ok := p.clients[addr]; ok {
		return c, nil
	}
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}
	p.conns[addr] = conn
	c := pb.NewRaftServiceClient(conn)
	p.clients[addr] = c
	return c, nil
}

func (n *RaftNode) sendRequestVote(peer string, args *pb.RequestVoteArgs) (*pb.RequestVoteReply, error) {
	c, err := n.pool.get(peer)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	return c.RequestVote(ctx, args)
}

func (n *RaftNode) sendAppendEntries(peer string, args *pb.AppendEntriesArgs) (*pb.AppendEntriesReply, error) {
	c, err := n.pool.get(peer)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	return c.AppendEntries(ctx, args)
}

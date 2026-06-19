package rpc

import (
	"context"

	"raft-node/internal/raft"
	pb "raft-node/internal/rpc/proto"
)

type RaftServer struct {
	pb.UnimplementedRaftServiceServer
	node *raft.RaftNode
}

func NewRaftServer(node *raft.RaftNode) *RaftServer {
	return &RaftServer{node: node}
}

func (s *RaftServer) RequestVote(ctx context.Context, args *pb.RequestVoteArgs) (*pb.RequestVoteReply, error) {
	return s.node.HandleRequestVote(args), nil
}

func (s *RaftServer) AppendEntries(ctx context.Context, args *pb.AppendEntriesArgs) (*pb.AppendEntriesReply, error) {
	return s.node.HandleAppendEntries(args), nil
}

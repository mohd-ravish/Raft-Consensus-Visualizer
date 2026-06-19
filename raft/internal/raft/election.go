package raft

import (
	"log"
	"math/rand"
	"sync"
	"time"

	pb "raft-node/internal/rpc/proto"
)

func (n *RaftNode) resetElectionTimer() {
	timeout := time.Duration(150+rand.Intn(150)) * time.Millisecond
	if n.electionTimer != nil {
		n.electionTimer.Stop()
	}
	n.electionTimer = time.AfterFunc(timeout, n.startElection)
}

func (n *RaftNode) startElection() {
	n.mu.Lock()

	// If already leader, don't start election
	if n.role == Leader {
		n.mu.Unlock()
		return
	}

	n.currentTerm++
	n.role = Candidate
	n.votedFor = n.id
	n.leaderId = -1
	n.roleGauge.Set(1)
	n.termGauge.Set(float64(n.currentTerm))
	n.persistState()
	n.electionCount.Inc()

	term := n.currentTerm
	lastLogIndex := len(n.log) - 1
	lastLogTerm := 0
	if lastLogIndex >= 0 {
		lastLogTerm = n.log[lastLogIndex].Term
	}
	peers := n.peers

	log.Printf("[node%d] started election for term %d", n.id, term)
	n.mu.Unlock()

	// Reset election timer for next round if this one fails
	n.resetElectionTimer()

	votes := 1 // vote for self
	var mu sync.Mutex
	var once sync.Once

	for _, peer := range peers {
		go func(peer string) {
			reply, err := n.sendRequestVote(peer, &pb.RequestVoteArgs{
				Term:         int32(term),
				CandidateId:  int32(n.id),
				LastLogIndex: int32(lastLogIndex),
				LastLogTerm:  int32(lastLogTerm),
			})
			if err != nil {
				return
			}

			n.mu.Lock()
			defer n.mu.Unlock()

			// Step down if we see a higher term
			if int(reply.Term) > n.currentTerm {
				n.becomeFollower(int(reply.Term))
				return
			}

			// Ignore stale replies
			if n.role != Candidate || n.currentTerm != term {
				return
			}

			if reply.VoteGranted {
				mu.Lock()
				votes++
				v := votes
				mu.Unlock()

				// Majority check: need more than half of total nodes
				// total = len(peers) + 1 (self)
				if v > (len(peers)+1)/2 {
					once.Do(func() {
						n.becomeLeader()
					})
				}
			}
		}(peer)
	}
}

// HandleRequestVote processes an incoming RequestVote RPC
func (n *RaftNode) HandleRequestVote(args *pb.RequestVoteArgs) *pb.RequestVoteReply {
	n.mu.Lock()
	defer n.mu.Unlock()

	reply := &pb.RequestVoteReply{Term: int32(n.currentTerm)}

	// Step down if we see a higher term
	if int(args.Term) > n.currentTerm {
		n.becomeFollower(int(args.Term))
	}

	// Deny if candidate's term is behind
	if int(args.Term) < n.currentTerm {
		return reply
	}

	// Check if we already voted for someone else
	if n.votedFor != -1 && n.votedFor != int(args.CandidateId) {
		return reply
	}

	// Check log up-to-date
	myLastIndex := len(n.log) - 1
	myLastTerm := 0
	if myLastIndex >= 0 {
		myLastTerm = n.log[myLastIndex].Term
	}

	candidateUpToDate := int(args.LastLogTerm) > myLastTerm ||
		(int(args.LastLogTerm) == myLastTerm && int(args.LastLogIndex) >= myLastIndex)

	if !candidateUpToDate {
		return reply
	}

	// Grant vote
	n.votedFor = int(args.CandidateId)
	n.persistState()
	n.resetElectionTimer()

	reply.VoteGranted = true
	log.Printf("[node%d] voted for node%d in term %d", n.id, args.CandidateId, args.Term)
	return reply
}

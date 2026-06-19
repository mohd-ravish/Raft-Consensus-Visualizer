package raft

import (
	"log"

	pb "raft-node/internal/rpc/proto"
)

func (n *RaftNode) broadcastAppendEntries() {
	n.mu.RLock()
	if n.role != Leader {
		n.mu.RUnlock()
		return
	}
	peers := n.peers
	term := n.currentTerm
	leaderId := n.id
	commitIndex := n.commitIndex
	n.mu.RUnlock()

	for i, peer := range peers {
		go func(peer string, peerIdx int) {
			n.mu.RLock()
			if n.role != Leader || n.currentTerm != term {
				n.mu.RUnlock()
				return
			}
			ni := n.nextIndex[peerIdx]
			prevIndex := ni - 1
			prevTerm := 0
			if prevIndex >= 0 && prevIndex < len(n.log) {
				prevTerm = n.log[prevIndex].Term
			}
			var entries []*pb.Entry
			for j := ni; j < len(n.log); j++ {
				e := n.log[j]
				entries = append(entries, &pb.Entry{
					Index:   int32(e.Index),
					Term:    int32(e.Term),
					Command: e.Command,
				})
			}
			n.mu.RUnlock()

			reply, err := n.sendAppendEntries(peer, &pb.AppendEntriesArgs{
				Term:         int32(term),
				LeaderId:     int32(leaderId),
				PrevLogIndex: int32(prevIndex),
				PrevLogTerm:  int32(prevTerm),
				Entries:      entries,
				LeaderCommit: int32(commitIndex),
			})
			if err != nil {
				return
			}

			n.mu.Lock()
			defer n.mu.Unlock()

			if int(reply.Term) > n.currentTerm {
				n.becomeFollower(int(reply.Term))
				return
			}

			if n.role != Leader || n.currentTerm != term {
				return
			}

			if reply.Success {
				newMatch := prevIndex + len(entries)
				if newMatch > n.matchIndex[peerIdx] {
					n.matchIndex[peerIdx] = newMatch
				}
				n.nextIndex[peerIdx] = n.matchIndex[peerIdx] + 1
				n.maybeCommit()
			} else {
				// Decrement nextIndex and retry
				if n.nextIndex[peerIdx] > 0 {
					n.nextIndex[peerIdx]--
				}
			}
		}(peer, i)
	}
}

func (n *RaftNode) maybeCommit() {
	for idx := len(n.log) - 1; idx > n.commitIndex; idx-- {
		if n.log[idx].Term != n.currentTerm {
			continue
		}
		count := 1 // leader itself
		for _, match := range n.matchIndex {
			if match >= idx {
				count++
			}
		}
		// Majority of total nodes (len(peers)+1)
		if count > (len(n.peers)+1)/2 {
			n.commitIndex = idx
			log.Printf("[node%d] committed up to index %d", n.id, idx)
			n.applyCommitted()
			break
		}
	}
}

// HandleAppendEntries processes an incoming AppendEntries RPC
func (n *RaftNode) HandleAppendEntries(args *pb.AppendEntriesArgs) *pb.AppendEntriesReply {
	n.mu.Lock()
	defer n.mu.Unlock()

	reply := &pb.AppendEntriesReply{Term: int32(n.currentTerm)}

	if int(args.Term) > n.currentTerm {
		n.becomeFollower(int(args.Term))
	}

	// Reject if term is stale
	if int(args.Term) < n.currentTerm {
		return reply
	}

	// Valid leader heartbeat — reset election timer
	n.leaderId = int(args.LeaderId)
	if n.role != Follower {
		n.role = Follower
		n.roleGauge.Set(0)
	}
	n.resetElectionTimer()

	// Check prevLog consistency
	prevIndex := int(args.PrevLogIndex)
	if prevIndex >= 0 {
		if prevIndex >= len(n.log) {
			// We don't have prevIndex
			return reply
		}
		if n.log[prevIndex].Term != int(args.PrevLogTerm) {
			// Conflict — delete from prevIndex onward
			n.log = n.log[:prevIndex]
			n.persistState()
			return reply
		}
	}

	// Append new entries (overwrite conflicts)
	insertIdx := prevIndex + 1
	for _, e := range args.Entries {
		entry := LogEntry{
			Index:   int(e.Index),
			Term:    int(e.Term),
			Command: e.Command,
		}
		if insertIdx < len(n.log) {
			if n.log[insertIdx].Term != entry.Term {
				n.log = n.log[:insertIdx]
				n.log = append(n.log, entry)
			}
			// else already have this entry, skip
		} else {
			n.log = append(n.log, entry)
		}
		insertIdx++
	}

	if len(args.Entries) > 0 {
		n.logLengthGauge.Set(float64(len(n.log)))
		n.persistState()
	}

	// Update commitIndex
	leaderCommit := int(args.LeaderCommit)
	if leaderCommit > n.commitIndex {
		newCommit := leaderCommit
		if len(n.log)-1 < newCommit {
			newCommit = len(n.log) - 1
		}
		if newCommit > n.commitIndex {
			n.commitIndex = newCommit
			n.applyCommitted()
		}
	}

	reply.Success = true
	return reply
}

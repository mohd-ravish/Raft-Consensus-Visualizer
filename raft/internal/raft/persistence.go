package raft

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log"

	bolt "go.etcd.io/bbolt"
)

var bucketName = []byte("raft-state")

func (n *RaftNode) loadState() {
	err := n.db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists(bucketName)
		return err
	})
	if err != nil {
		log.Fatalf("[node%d] failed to create bucket: %v", n.id, err)
	}

	n.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketName)
		if b == nil {
			return nil
		}
		if v := b.Get([]byte("term")); v != nil {
			n.currentTerm = int(btoi(v))
		}
		if v := b.Get([]byte("voted-for")); v != nil {
			n.votedFor = int(btoi(v))
		} else {
			n.votedFor = -1
		}
		if v := b.Get([]byte("log")); v != nil {
			json.Unmarshal(v, &n.log)
		}
		return nil
	})

	// Rebuild KV store directly from log (bypass applyCh since applyLoop isn't started yet)
	for _, entry := range n.log {
		n.applyEntryDirect(entry)
	}
	if len(n.log) > 0 {
		n.commitIndex = len(n.log) - 1
		n.lastApplied = n.commitIndex
	}

	log.Printf("[node%d] loaded state: term=%d votedFor=%d log=%d", n.id, n.currentTerm, n.votedFor, len(n.log))
}

func (n *RaftNode) persistState() {
	n.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketName)
		if b == nil {
			return nil
		}
		b.Put([]byte("term"), itob(int64(n.currentTerm)))
		b.Put([]byte("voted-for"), itob(int64(n.votedFor)))
		logBytes, _ := json.Marshal(n.log)
		b.Put([]byte("log"), logBytes)
		return nil
	})
}

func (n *RaftNode) applyEntryDirect(entry LogEntry) {
	var key string
	if _, err := fmt.Sscanf(entry.Command, "SET %s", &key); err == nil {
		for i, ch := range key {
			if ch == '=' {
				value := key[i+1:]
				key = key[:i]
				n.kvStore[key] = value
				return
			}
		}
	}
}

func itob(v int64) []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, uint64(v))
	return b
}

func btoi(b []byte) int64 {
	if len(b) < 8 {
		return 0
	}
	return int64(binary.BigEndian.Uint64(b))
}

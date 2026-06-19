# Raft Consensus Visualizer with Fault Injector

A 5-node distributed key-value store running the Raft consensus algorithm — with a live visualizer and fault injection tool. Watch leader elections, log replication, and network partitions happen in real time.

Built with Go + gRPC (Raft nodes), React + D3.js (visualizer), and Docker Compose.

---

## What You Will See

![Cluster with 5 nodes, one green leader, four blue followers, animated heartbeat particles flowing between them]

- **Green node** — current leader
- **Blue nodes** — followers
- **Orange node** — candidate (mid-election)
- **Gray node** — crashed
- **Red node** — network partitioned
- **Animated dots** — heartbeats and log replication flowing in real time

---

## Prerequisites

You only need **one thing** installed on your machine:

| Tool | Version | Download |
|---|---|---|
| Docker Desktop | Latest | https://www.docker.com/products/docker-desktop/ |

Go, Node.js, protoc, and all other dependencies run **inside Docker containers**. Nothing else needs to be installed locally.

---

## Step 1 — Install Docker Desktop

1. Go to https://www.docker.com/products/docker-desktop/
2. Click **"Download for Windows"**
3. Run the installer
4. **Restart your PC** when prompted
5. After restart, open Docker Desktop and wait for the **green "Engine running"** status in the bottom-left corner (takes 30–60 seconds)

---

## Step 2 — Clone or Download the Project

If you have Git:
```powershell
git clone https://github.com/mohd-ravish/Raft-Consensus-Visualizer
cd Raft-Consensus-Visualizer

---

## Step 3 — Start the Cluster

Run this single command:

```powershell
docker-compose up --build
```

Docker will now:
1. Download Go 1.22 and compile the Raft nodes
2. Generate gRPC code from the proto definition
3. Build the React + D3 frontend
4. Pull Prometheus and Grafana images
5. Start all 8 services on a private Docker network

**First build: 5–10 minutes** (downloading dependencies). Every run after that: under 30 seconds.

You know it's ready when you see lines like:
```
node1  | [node1] started, term=0, log=0 entries
node2  | [node2] started, term=0, log=0 entries
node3  | [node3] became LEADER for term 1
```

---

## Step 4 — Open the Visualizer

Once the cluster is running, open your browser:

| Service | URL | Description |
|---|---|---|
| **Live Visualizer** | http://localhost:3000 | React + D3 UI — main interface |
| **Control API** | http://localhost:9000 | REST API for fault injection |
| **Prometheus** | http://localhost:9090 | Raw metrics from all 5 nodes |
| **Grafana** | http://localhost:3001 | Dashboards (user: `admin`, pass: `admin`) |
| **Node 1 state** | http://localhost:8001/state | Direct JSON from Node 1 |
| **Node 2 state** | http://localhost:8002/state | Direct JSON from Node 2 |

---

## What to Do in the Visualizer

### Normal Operation
1. Watch the cluster auto-elect a leader (green node appears within 1–2 seconds)
2. Click **"Append Log Entry"** — watch animated dots fan out from leader to all followers
3. Click any node card — see it has the same log length as the leader
4. This is consensus: every node has identical data

### Crash the Leader
1. Click **"Append Log Entry"** to write some data
2. Click **"Crash Leader"** — the leader turns gray
3. Wait 300ms — watch the remaining nodes detect a missed heartbeat, start an election, and elect a new leader
4. Click **"Append Log Entry"** again — the new leader handles it
5. Click **"Revive All"** — the old leader comes back as a follower, discovers the new term, and steps down
6. This proves fault tolerance: the cluster never stopped working

### Network Partition
1. Click **"Partition a Node"** twice to isolate two nodes (e.g. Node 4 and Node 5)
2. Watch the isolated nodes try to start elections — they cannot get majority (only 2 votes out of 5)
3. The majority partition (Nodes 1, 2, 3) keeps working normally
4. Click **"Append Log Entry"** — it commits only on the majority side
5. Click **"Heal Partition"** — isolated nodes rejoin, discover they are behind, and catch up
6. Two leaders never committed simultaneously — this is Raft's safety guarantee

---

## Fault Injection Controls

| Button | What it does |
|---|---|
| Crash Leader | Stops the current leader container |
| Crash Random Node | Stops a random follower |
| Partition a Node | Drops all network packets to/from a follower via iptables |
| Heal Partition | Removes all iptables rules, restores connectivity |
| Revive All | Restarts all stopped containers and clears all faults |
| Append Log Entry | Sends a random key-value write to the leader |
| Latency slider | Adds network delay (0–500ms) to a specific node via `tc` |
| Packet Loss slider | Randomly drops packets (0–100%) on a specific node |

---

## Useful Commands

Run these from the project folder in PowerShell:

```powershell
# Start in background (no log output in terminal)
docker-compose up --build -d

# View live logs from all containers
docker-compose logs -f

# View logs from one node only
docker-compose logs -f node1

# Check cluster state from terminal
curl http://localhost:9000/cluster-state

# Write a key-value pair
curl -X POST http://localhost:9000/write `
  -H "Content-Type: application/json" `
  -d '{"key":"name","value":"ravish"}'

# Read a key
curl "http://localhost:9000/read?key=name"

# Crash Node 3 manually
curl -X POST http://localhost:9000/crash/3

# Revive all nodes
curl -X POST http://localhost:9000/revive-all

# See one node's Raft state directly
curl http://localhost:8001/state

# Stop everything (keeps saved data)
docker-compose down

# Stop everything AND delete all saved data (fresh start)
docker-compose down -v
```

---

## Ports Used

| Port | Service |
|---|---|
| 3000 | React visualizer |
| 3001 | Grafana |
| 8001–8005 | Raft node HTTP APIs (one per node) |
| 9000 | Control / fault injection API |
| 9090 | Prometheus |

Make sure none of these ports are in use before starting. If a port is taken, `docker-compose up` will print an error telling you which one.

---

## Architecture

```
┌─────────────────────────────────────────────────────┐
│                  Docker Network (raft-net)            │
│                                                      │
│  ┌────────┐  ┌────────┐  ┌────────┐  ┌────┐ ┌────┐ │
│  │ Node 1 │  │ Node 2 │  │ Node 3 │  │ N4 │ │ N5 │ │
│  │ :8001  │◄─┤ :8002  │◄─┤ :8003  │  │    │ │    │ │
│  │ Go+gRPC│  │ Go+gRPC│  │ Go+gRPC│  │    │ │    │ │
│  └────────┘  └────────┘  └────────┘  └────┘ └────┘ │
│       │             │            │                    │
│  ┌────┴─────────────┴────────────┴──────────────┐   │
│  │          Control API  :9000                   │   │
│  │  POST /crash/:id    POST /partition/:id        │   │
│  │  POST /write        GET  /cluster-state        │   │
│  └───────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────┘
                        │
           ┌────────────┴────────────┐
           │  React + D3  :3000      │
           │  Live Visualizer        │
           └─────────────────────────┘
```

- Nodes talk to each other over **gRPC** (RequestVote + AppendEntries RPCs)
- Each node persists `currentTerm`, `votedFor`, and the log to **BoltDB** on disk
- The visualizer polls `/cluster-state` every **200ms** for live updates
- Fault injection uses **iptables** (real packet drops, not simulated) and **Docker SDK** (real process kills)

---

## Troubleshooting

**"Port is already allocated"**
A port (3000, 9000, etc.) is in use by another app. Stop that app or change the port in `docker-compose.yml`.

**"Cannot connect to the Docker daemon"**
Docker Desktop is not running. Open it and wait for the green "Engine running" status.

**Build fails with a Go error**
Try forcing a clean rebuild:
```powershell
docker-compose build --no-cache
docker-compose up
```

**Nodes keep restarting / no leader elected**
Give it 5–10 seconds on first start — all 5 nodes need to come up before elections can succeed. Check logs:
```powershell
docker-compose logs node1 node2 node3
```

**Crash/Partition buttons return errors locally (without Docker)**
These buttons require Docker to be running since they use `docker stop` and `docker exec` under the hood. When running with `docker-compose up`, they work automatically.

---

## Project Structure

```
raft-visualizer/
├── docker-compose.yml        — starts all 8 services
├── Makefile                  — convenience commands
├── prometheus.yml            — scrape config for all 5 nodes
│
├── raft/                     — Go module: Raft implementation
│   ├── cmd/node/main.go      — entry point; reads NODE_ID, PEERS from env
│   └── internal/
│       ├── raft/             — core algorithm (election, replication, persistence)
│       ├── rpc/              — gRPC server + generated proto code
│       ├── api/              — HTTP handlers (/state, /read, /write)
│       └── metrics/          — Prometheus metrics endpoint
│
├── control/                  — Go module: fault injection API
│   ├── main.go               — HTTP server on :9000
│   └── handlers/             — crash, partition, heal, latency, cluster-state
│
└── frontend/                 — React app
    └── src/
        ├── App.jsx           — root layout
        ├── components/       — ClusterGraph, NodeCard, FaultControls, LogPanel
        ├── hooks/            — useClusterState (polls /cluster-state every 200ms)
        └── utils/            — D3 layout helpers
```

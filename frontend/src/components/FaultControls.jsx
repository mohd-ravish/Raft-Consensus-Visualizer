import React, { useState } from 'react'
import { API_BASE } from '../hooks/useClusterState.js'

export default function FaultControls({ clusterState, onEvent }) {
  const [latencyNode, setLatencyNode] = useState('1')
  const [latencyMs, setLatencyMs] = useState(0)
  const [lossNode, setLossNode] = useState('1')
  const [lossPct, setLossPct] = useState(0)
  const [loading, setLoading] = useState({})

  const post = async (path, body, eventMsg, eventType = 'fault') => {
    setLoading(l => ({ ...l, [path]: true }))
    try {
      const opts = {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
      }
      if (body) opts.body = JSON.stringify(body)
      const res = await fetch(`${API_BASE}${path}`, opts)
      const data = await res.json().catch(() => ({}))
      onEvent?.(eventMsg || JSON.stringify(data), eventType)
    } catch (e) {
      onEvent?.(`Error: ${e.message}`, 'fault')
    } finally {
      setLoading(l => ({ ...l, [path]: false }))
    }
  }

  const leader = clusterState?.nodes?.find(n => n.role === 'leader' && n.alive)
  const randomFollower = clusterState?.nodes?.find(n => n.role === 'follower' && n.alive)

  const crashLeader = () => {
    if (!leader) { onEvent?.('No leader to crash', 'info'); return }
    post(`/crash/${leader.id}`, null, `FAULT: Crashed Node ${leader.id} (leader)`, 'fault')
  }

  const crashRandom = () => {
    const node = randomFollower || leader
    if (!node) { onEvent?.('No nodes to crash', 'info'); return }
    post(`/crash/${node.id}`, null, `FAULT: Crashed Node ${node.id}`, 'fault')
  }

  const reviveAll = () => {
    post('/revive-all', null, 'REVIVE: All nodes revived', 'heal')
  }

  const partitionNode = () => {
    const node = randomFollower
    if (!node) { onEvent?.('No follower to partition', 'info'); return }
    post(`/partition/${node.id}`, null, `FAULT: Partitioned Node ${node.id}`, 'fault')
  }

  const heal = () => {
    post('/heal', null, 'HEAL: Partitions cleared', 'heal')
  }

  const writeEntry = async () => {
    const key = `key${Math.floor(Math.random() * 1000)}`
    const value = `val${Math.floor(Math.random() * 9999)}`
    post('/write', { key, value }, `WRITE: SET ${key}=${value}`, 'commit')
  }

  const applyLatency = () => {
    post(`/latency/${latencyNode}`, { ms: latencyMs },
      `LATENCY: Node ${latencyNode} → ${latencyMs}ms`, 'info')
  }

  const applyLoss = () => {
    post(`/packet-loss/${lossNode}`, { pct: lossPct },
      `PACKET LOSS: Node ${lossNode} → ${lossPct}%`, 'info')
  }

  return (
    <div style={styles.panel}>
      <div style={styles.header}>Fault Controls</div>
      <div style={styles.grid}>
        <Btn label="Crash Leader" color="#e53e3e" onClick={crashLeader} disabled={!leader} />
        <Btn label="Crash Random Node" color="#e53e3e" onClick={crashRandom} />
        <Btn label="Partition a Node" color="#dd6b20" onClick={partitionNode} />
        <Btn label="Heal Partition" color="#9f7aea" onClick={heal} />
        <Btn label="Revive All" color="#48bb78" onClick={reviveAll} />
        <Btn label="Append Log Entry" color="#4299e1" onClick={writeEntry} />
      </div>

      {/* Latency slider */}
      <div style={styles.sliderRow}>
        <label style={styles.sliderLabel}>
          Latency: Node
          <select
            value={latencyNode}
            onChange={e => setLatencyNode(e.target.value)}
            style={styles.select}
          >
            {[1,2,3,4,5].map(i => <option key={i} value={i}>{i}</option>)}
          </select>
          → {latencyMs}ms
        </label>
        <input
          type="range" min="0" max="500" step="10"
          value={latencyMs}
          onChange={e => setLatencyMs(Number(e.target.value))}
          style={styles.slider}
        />
        <button onClick={applyLatency} style={styles.applyBtn}>Apply</button>
      </div>

      {/* Packet loss slider */}
      <div style={styles.sliderRow}>
        <label style={styles.sliderLabel}>
          Packet Loss: Node
          <select
            value={lossNode}
            onChange={e => setLossNode(e.target.value)}
            style={styles.select}
          >
            {[1,2,3,4,5].map(i => <option key={i} value={i}>{i}</option>)}
          </select>
          → {lossPct}%
        </label>
        <input
          type="range" min="0" max="100" step="5"
          value={lossPct}
          onChange={e => setLossPct(Number(e.target.value))}
          style={styles.slider}
        />
        <button onClick={applyLoss} style={styles.applyBtn}>Apply</button>
      </div>
    </div>
  )
}

function Btn({ label, color, onClick, disabled }) {
  return (
    <button
      onClick={onClick}
      disabled={disabled}
      style={{
        ...styles.btn,
        borderColor: color,
        color,
        opacity: disabled ? 0.4 : 1,
      }}
    >
      {label}
    </button>
  )
}

const styles = {
  panel: {
    background: '#1a202c',
    borderRadius: 10,
    border: '1.5px solid #2d3748',
    padding: 16,
  },
  header: {
    fontSize: 12,
    fontWeight: 600,
    color: '#718096',
    textTransform: 'uppercase',
    letterSpacing: '0.1em',
    marginBottom: 12,
  },
  grid: {
    display: 'grid',
    gridTemplateColumns: '1fr 1fr 1fr',
    gap: 8,
    marginBottom: 14,
  },
  btn: {
    background: 'transparent',
    border: '1.5px solid',
    borderRadius: 6,
    padding: '7px 10px',
    fontSize: 12,
    fontWeight: 600,
    cursor: 'pointer',
    transition: 'opacity 0.15s',
  },
  sliderRow: {
    display: 'flex',
    alignItems: 'center',
    gap: 10,
    marginBottom: 8,
    flexWrap: 'wrap',
  },
  sliderLabel: {
    fontSize: 12,
    color: '#a0aec0',
    display: 'flex',
    alignItems: 'center',
    gap: 6,
    minWidth: 200,
  },
  select: {
    background: '#2d3748',
    color: '#e2e8f0',
    border: '1px solid #4a5568',
    borderRadius: 4,
    padding: '2px 4px',
    fontSize: 12,
  },
  slider: {
    flex: 1,
    minWidth: 100,
    accentColor: '#4299e1',
  },
  applyBtn: {
    background: '#2d3748',
    color: '#e2e8f0',
    border: '1px solid #4a5568',
    borderRadius: 6,
    padding: '5px 12px',
    fontSize: 12,
    cursor: 'pointer',
  },
}

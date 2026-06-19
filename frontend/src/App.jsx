import React, { useState, useEffect, useRef } from 'react'
import { useClusterState } from './hooks/useClusterState.js'
import ClusterGraph from './components/ClusterGraph.jsx'
import NodeCard from './components/NodeCard.jsx'
import LogPanel from './components/LogPanel.jsx'
import FaultControls from './components/FaultControls.jsx'
import MetricsPanel from './components/MetricsPanel.jsx'

export default function App() {
  const { state, error } = useClusterState(200)
  const prevStateRef = useRef(null)
  const [selectedNode, setSelectedNode] = useState(null)
  const [events, setEvents] = useState([])

  const addEvent = (message, type = 'info') => {
    const time = new Date().toLocaleTimeString('en', { hour12: false })
    setEvents(prev => [...prev.slice(-199), { time, message, type }])
  }

  // Detect state changes and log events
  useEffect(() => {
    if (!state) return
    const prev = prevStateRef.current

    if (!prev) {
      addEvent(`Cluster connected — term ${state.term}, leader: ${state.leader > 0 ? `Node ${state.leader}` : 'none'}`, 'info')
      prevStateRef.current = state
      return
    }

    // Leader change
    if (state.leader !== prev.leader) {
      if (state.leader > 0) {
        addEvent(`[term ${state.term}] Node ${state.leader} elected LEADER`, 'election')
      } else {
        addEvent(`[term ${state.term}] No leader — election in progress`, 'candidate')
      }
    }

    // Term change
    if (state.term > prev.term && state.leader === prev.leader) {
      addEvent(`[term ${state.term}] Term incremented (election started)`, 'candidate')
    }

    // Log growth
    if (state.logLength > (prev.logLength || 0)) {
      addEvent(`[term ${state.term}] Log entry committed (length: ${state.logLength})`, 'commit')
    }

    // Node faults
    state.nodes?.forEach(node => {
      const prevNode = prev.nodes?.find(n => n.id === node.id)
      if (!prevNode) return
      if (prevNode.alive && !node.alive) {
        addEvent(`FAULT: Node ${node.id} crashed`, 'fault')
      }
      if (!prevNode.alive && node.alive) {
        addEvent(`HEAL: Node ${node.id} revived`, 'heal')
      }
      if (!prevNode.partitioned && node.partitioned) {
        addEvent(`FAULT: Node ${node.id} partitioned`, 'fault')
      }
      if (prevNode.partitioned && !node.partitioned) {
        addEvent(`HEAL: Node ${node.id} partition healed`, 'heal')
      }
    })

    prevStateRef.current = state
  }, [state])

  const nodes = state?.nodes || Array.from({ length: 5 }, (_, i) => ({ id: i + 1, alive: false, role: 'unknown', term: 0 }))

  return (
    <div style={styles.app}>
      {/* Header */}
      <div style={styles.header}>
        <div>
          <h1 style={styles.title}>Raft Consensus Visualizer</h1>
          <p style={styles.subtitle}>5-node distributed key-value store with fault injection</p>
        </div>
        <div style={styles.status}>
          {error ? (
            <span style={{ color: '#e53e3e', fontSize: 13 }}>Control API offline</span>
          ) : (
            <span style={{ color: '#48bb78', fontSize: 13 }}>
              Live · T{state?.term ?? '—'} · {state?.leader > 0 ? `Leader: N${state.leader}` : 'No leader'}
            </span>
          )}
        </div>
      </div>

      {/* Main layout */}
      <div style={styles.main}>
        {/* Left: graph + node cards */}
        <div style={styles.leftCol}>
          <ClusterGraph
            clusterState={state}
            onNodeClick={node => setSelectedNode(node.id === selectedNode ? null : node.id)}
          />
          <div style={styles.nodeCards}>
            {nodes.map(node => (
              <NodeCard
                key={node.id}
                node={node}
                selected={selectedNode === node.id}
                onClick={() => setSelectedNode(node.id === selectedNode ? null : node.id)}
              />
            ))}
          </div>
        </div>

        {/* Right: controls + log + metrics */}
        <div style={styles.rightCol}>
          <MetricsPanel clusterState={state} />
          <FaultControls clusterState={state} onEvent={addEvent} />
          <LogPanel events={events} />
        </div>
      </div>
    </div>
  )
}

const styles = {
  app: {
    minHeight: '100vh',
    background: '#0f1117',
    color: '#e2e8f0',
    display: 'flex',
    flexDirection: 'column',
    padding: 20,
    gap: 16,
  },
  header: {
    display: 'flex',
    alignItems: 'flex-start',
    justifyContent: 'space-between',
    borderBottom: '1px solid #2d3748',
    paddingBottom: 16,
  },
  title: {
    fontSize: 22,
    fontWeight: 700,
    color: '#e2e8f0',
    letterSpacing: '-0.02em',
  },
  subtitle: {
    fontSize: 13,
    color: '#718096',
    marginTop: 2,
  },
  status: {
    display: 'flex',
    alignItems: 'center',
    gap: 8,
    padding: '8px 14px',
    background: '#1a202c',
    borderRadius: 8,
    border: '1px solid #2d3748',
  },
  main: {
    display: 'flex',
    gap: 20,
    flex: 1,
    minHeight: 0,
  },
  leftCol: {
    display: 'flex',
    flexDirection: 'column',
    gap: 12,
    flexShrink: 0,
  },
  nodeCards: {
    display: 'flex',
    gap: 8,
    flexWrap: 'wrap',
  },
  rightCol: {
    display: 'flex',
    flexDirection: 'column',
    gap: 12,
    flex: 1,
    minWidth: 0,
  },
}

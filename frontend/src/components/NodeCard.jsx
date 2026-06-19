import React from 'react'
import { nodeColor, roleLabel } from '../utils/d3helpers.js'

export default function NodeCard({ node, selected, onClick }) {
  if (!node) return null

  const color = nodeColor(node)
  const isDown = !node.alive

  return (
    <div
      onClick={onClick}
      style={{
        ...styles.card,
        borderColor: selected ? '#63b3ed' : (node.partitioned ? '#e53e3e' : '#2d3748'),
        opacity: isDown ? 0.6 : 1,
        cursor: 'pointer',
      }}
    >
      <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 8 }}>
        <div style={{ ...styles.dot, background: color }} />
        <span style={styles.title}>Node {node.id}</span>
        <span style={{ ...styles.badge, background: color + '33', color }}>
          {roleLabel(node)}
        </span>
      </div>

      <div style={styles.grid}>
        <Stat label="Term" value={node.term ?? '—'} />
        <Stat label="Log" value={node.logLength ?? '—'} />
        <Stat label="Commit" value={node.commitIndex ?? '—'} />
        <Stat label="Voted" value={node.votedFor === -1 ? 'none' : `N${node.votedFor}`} />
      </div>

      {node.leaderId > 0 && !isDown && (
        <div style={styles.leader}>Leader: N{node.leaderId}</div>
      )}
    </div>
  )
}

function Stat({ label, value }) {
  return (
    <div style={styles.stat}>
      <div style={styles.statLabel}>{label}</div>
      <div style={styles.statValue}>{value}</div>
    </div>
  )
}

const styles = {
  card: {
    background: '#1a202c',
    border: '1.5px solid',
    borderRadius: 10,
    padding: '12px 14px',
    minWidth: 130,
    transition: 'border-color 0.2s',
  },
  dot: {
    width: 10,
    height: 10,
    borderRadius: '50%',
    flexShrink: 0,
  },
  title: {
    fontSize: 14,
    fontWeight: 600,
    color: '#e2e8f0',
  },
  badge: {
    fontSize: 10,
    fontWeight: 700,
    padding: '2px 6px',
    borderRadius: 4,
    letterSpacing: '0.05em',
    marginLeft: 'auto',
  },
  grid: {
    display: 'grid',
    gridTemplateColumns: '1fr 1fr',
    gap: '4px 8px',
    marginTop: 4,
  },
  stat: {
    display: 'flex',
    flexDirection: 'column',
  },
  statLabel: {
    fontSize: 10,
    color: '#718096',
    textTransform: 'uppercase',
    letterSpacing: '0.05em',
  },
  statValue: {
    fontSize: 13,
    color: '#e2e8f0',
    fontWeight: 600,
    fontFamily: 'monospace',
  },
  leader: {
    marginTop: 6,
    fontSize: 11,
    color: '#718096',
  },
}

import React from 'react'

export default function MetricsPanel({ clusterState }) {
  if (!clusterState) return null

  const nodes = clusterState.nodes || []
  const leader = nodes.find(n => n.role === 'leader' && n.alive)

  return (
    <div style={styles.panel}>
      <div style={styles.header}>Cluster Metrics</div>
      <div style={styles.stats}>
        <Metric label="Cluster Term" value={clusterState.term ?? '—'} />
        <Metric label="Leader" value={leader ? `Node ${leader.id}` : 'None'} highlight={!!leader} />
        <Metric label="Log Length" value={clusterState.logLength ?? 0} />
        <Metric
          label="Healthy Nodes"
          value={`${nodes.filter(n => n.alive && !n.partitioned).length} / 5`}
        />
        <Metric
          label="Faults Active"
          value={clusterState.faults?.length ?? 0}
          danger={(clusterState.faults?.length ?? 0) > 0}
        />
        <Metric
          label="Majority Alive"
          value={nodes.filter(n => n.alive && !n.partitioned).length >= 3 ? 'YES' : 'NO'}
          highlight={nodes.filter(n => n.alive && !n.partitioned).length >= 3}
          danger={nodes.filter(n => n.alive && !n.partitioned).length < 3}
        />
      </div>
      {clusterState.faults?.length > 0 && (
        <div style={styles.faults}>
          {clusterState.faults.map((f, i) => (
            <span key={i} style={styles.faultTag}>{f}</span>
          ))}
        </div>
      )}
      <a
        href="http://localhost:3001"
        target="_blank"
        rel="noopener noreferrer"
        style={styles.grafanaLink}
      >
        Open Grafana Dashboard →
      </a>
    </div>
  )
}

function Metric({ label, value, highlight, danger }) {
  return (
    <div style={styles.metric}>
      <div style={styles.metricLabel}>{label}</div>
      <div style={{
        ...styles.metricValue,
        color: danger ? '#e53e3e' : (highlight ? '#48bb78' : '#e2e8f0'),
      }}>
        {String(value)}
      </div>
    </div>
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
  stats: {
    display: 'grid',
    gridTemplateColumns: '1fr 1fr 1fr',
    gap: 12,
  },
  metric: {
    display: 'flex',
    flexDirection: 'column',
    gap: 2,
  },
  metricLabel: {
    fontSize: 10,
    color: '#718096',
    textTransform: 'uppercase',
    letterSpacing: '0.05em',
  },
  metricValue: {
    fontSize: 18,
    fontWeight: 700,
    fontFamily: 'monospace',
  },
  faults: {
    marginTop: 10,
    display: 'flex',
    gap: 6,
    flexWrap: 'wrap',
  },
  faultTag: {
    background: '#e53e3e22',
    color: '#e53e3e',
    border: '1px solid #e53e3e44',
    borderRadius: 4,
    padding: '2px 8px',
    fontSize: 11,
    fontFamily: 'monospace',
  },
  grafanaLink: {
    display: 'block',
    marginTop: 12,
    color: '#4299e1',
    fontSize: 12,
    textDecoration: 'none',
  },
}

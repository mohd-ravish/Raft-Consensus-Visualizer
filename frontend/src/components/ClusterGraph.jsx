import React, { useEffect, useRef, useState } from 'react'
import { nodePositions, nodeColor, roleLabel } from '../utils/d3helpers.js'

const W = 560
const H = 480
const NODE_R = 36
const CX = W / 2
const CY = H / 2
const ORBIT_R = 170

export default function ClusterGraph({ clusterState, onNodeClick }) {
  const svgRef = useRef(null)
  const [animations, setAnimations] = useState([])
  const animId = useRef(0)

  const positions = nodePositions(CX, CY, ORBIT_R)

  // Spawn edge animations when leader sends heartbeats
  useEffect(() => {
    if (!clusterState) return
    const leader = clusterState.nodes?.find(n => n.role === 'leader' && n.alive)
    if (!leader) return

    const leaderIdx = leader.id - 1
    const followers = clusterState.nodes?.filter(n => n.id !== leader.id && n.alive) || []

    const newAnims = followers.map(f => ({
      id: animId.current++,
      from: leaderIdx,
      to: f.id - 1,
      type: 'heartbeat',
      startTime: Date.now(),
    }))

    setAnimations(prev => [...prev.slice(-30), ...newAnims])
  }, [clusterState?.term, clusterState?.leader])

  if (!clusterState) {
    return (
      <div style={styles.container}>
        <div style={styles.loading}>Connecting to cluster...</div>
      </div>
    )
  }

  const nodes = clusterState.nodes || []

  return (
    <div style={styles.container}>
      <svg ref={svgRef} width={W} height={H} style={styles.svg}>
        <defs>
          <marker id="arrow-hb" markerWidth="6" markerHeight="6" refX="3" refY="3" orient="auto">
            <path d="M0,0 L0,6 L6,3 z" fill="#48bb78" opacity="0.7" />
          </marker>
          <marker id="arrow-vote" markerWidth="6" markerHeight="6" refX="3" refY="3" orient="auto">
            <path d="M0,0 L0,6 L6,3 z" fill="#ed8936" opacity="0.7" />
          </marker>
          <filter id="glow">
            <feGaussianBlur stdDeviation="3" result="coloredBlur" />
            <feMerge>
              <feMergeNode in="coloredBlur" />
              <feMergeNode in="SourceGraphic" />
            </feMerge>
          </filter>
        </defs>

        {/* Edge lines (static) */}
        {nodes.map((a, i) =>
          nodes.slice(i + 1).map((b, j) => {
            const pi = positions[a.id - 1]
            const pj = positions[b.id - 1]
            return (
              <line
                key={`edge-${i}-${j}`}
                x1={pi.x} y1={pi.y} x2={pj.x} y2={pj.y}
                stroke="#2d3748" strokeWidth="1.5"
              />
            )
          })
        )}

        {/* Animated heartbeat particles */}
        {animations.map(anim => (
          <AnimatedParticle
            key={anim.id}
            from={positions[anim.from]}
            to={positions[anim.to]}
            type={anim.type}
            onDone={() => setAnimations(prev => prev.filter(a => a.id !== anim.id))}
          />
        ))}

        {/* Nodes */}
        {nodes.map((node) => {
          const pos = positions[node.id - 1]
          const color = nodeColor(node)
          const isLeader = node.role === 'leader' && node.alive

          return (
            <g key={node.id} onClick={() => onNodeClick?.(node)} style={{ cursor: 'pointer' }}>
              {/* Pulse ring for leader */}
              {isLeader && (
                <circle
                  cx={pos.x} cy={pos.y} r={NODE_R + 10}
                  fill="none" stroke="#48bb78" strokeWidth="2" opacity="0.4"
                >
                  <animate attributeName="r" values={`${NODE_R + 8};${NODE_R + 20};${NODE_R + 8}`} dur="2s" repeatCount="indefinite" />
                  <animate attributeName="opacity" values="0.5;0;0.5" dur="2s" repeatCount="indefinite" />
                </circle>
              )}

              <circle
                cx={pos.x} cy={pos.y} r={NODE_R}
                fill={color}
                stroke={isLeader ? '#fff' : '#1a202c'}
                strokeWidth={isLeader ? 2.5 : 1.5}
                filter={isLeader ? 'url(#glow)' : ''}
                opacity={node.alive ? 1 : 0.4}
              />

              <text
                x={pos.x} y={pos.y - 6}
                textAnchor="middle" dominantBaseline="middle"
                fill="white" fontSize="13" fontWeight="bold"
              >
                N{node.id}
              </text>
              <text
                x={pos.x} y={pos.y + 10}
                textAnchor="middle" dominantBaseline="middle"
                fill="white" fontSize="9" opacity="0.85"
              >
                {roleLabel(node)}
              </text>

              {/* Term badge */}
              <text
                x={pos.x} y={pos.y + NODE_R + 14}
                textAnchor="middle"
                fill="#a0aec0" fontSize="11"
              >
                T{node.term}
              </text>
            </g>
          )
        })}
      </svg>
    </div>
  )
}

function AnimatedParticle({ from, to, type, onDone }) {
  const ref = useRef(null)

  useEffect(() => {
    const duration = 600
    const start = Date.now()

    const frame = () => {
      const el = ref.current
      if (!el) return
      const t = Math.min((Date.now() - start) / duration, 1)
      const x = from.x + (to.x - from.x) * t
      const y = from.y + (to.y - from.y) * t
      el.setAttribute('cx', x)
      el.setAttribute('cy', y)
      el.setAttribute('opacity', 1 - t)

      if (t < 1) {
        requestAnimationFrame(frame)
      } else {
        onDone()
      }
    }
    requestAnimationFrame(frame)
  }, [])

  const color = type === 'heartbeat' ? '#48bb78' : '#ed8936'

  return (
    <circle ref={ref} cx={from.x} cy={from.y} r={5}
      fill={color} opacity={1} pointerEvents="none" />
  )
}

const styles = {
  container: {
    background: '#1a202c',
    borderRadius: 12,
    padding: 8,
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
  },
  svg: { display: 'block' },
  loading: {
    color: '#718096',
    padding: 40,
    fontSize: 14,
  },
}

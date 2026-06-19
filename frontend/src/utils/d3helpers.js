// Returns fixed positions for 5 nodes arranged in a pentagon
export function nodePositions(cx, cy, r) {
  return Array.from({ length: 5 }, (_, i) => {
    const angle = (i * 2 * Math.PI) / 5 - Math.PI / 2
    return {
      x: cx + r * Math.cos(angle),
      y: cy + r * Math.sin(angle),
    }
  })
}

export function nodeColor(node) {
  if (!node.alive) return '#4a5568'
  if (node.partitioned) return '#e53e3e'
  switch (node.role) {
    case 'leader':    return '#48bb78'
    case 'candidate': return '#ed8936'
    case 'follower':  return '#4299e1'
    default:          return '#718096'
  }
}

export function roleLabel(node) {
  if (!node.alive) return 'CRASHED'
  if (node.partitioned) return 'PARTITIONED'
  return node.role?.toUpperCase() || 'UNKNOWN'
}

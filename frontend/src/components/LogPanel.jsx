import React, { useEffect, useRef } from 'react'

const TYPE_COLORS = {
  election: '#48bb78',
  candidate: '#ed8936',
  fault: '#e53e3e',
  commit: '#4299e1',
  info: '#718096',
  heal: '#9f7aea',
}

export default function LogPanel({ events }) {
  const bottomRef = useRef(null)

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [events?.length])

  return (
    <div style={styles.panel}>
      <div style={styles.header}>Event Log</div>
      <div style={styles.scroll}>
        {(!events || events.length === 0) && (
          <div style={{ color: '#4a5568', padding: 8, fontSize: 12 }}>
            Waiting for cluster events...
          </div>
        )}
        {events?.map((ev, i) => (
          <div key={i} style={styles.entry}>
            <span style={{ color: '#4a5568', fontSize: 11, flexShrink: 0 }}>
              {ev.time}
            </span>
            <span style={{ ...styles.dot, background: TYPE_COLORS[ev.type] || '#718096' }} />
            <span style={{ color: TYPE_COLORS[ev.type] || '#a0aec0', fontSize: 12 }}>
              {ev.message}
            </span>
          </div>
        ))}
        <div ref={bottomRef} />
      </div>
    </div>
  )
}

const styles = {
  panel: {
    background: '#1a202c',
    borderRadius: 10,
    border: '1.5px solid #2d3748',
    display: 'flex',
    flexDirection: 'column',
    height: 260,
  },
  header: {
    padding: '10px 14px',
    borderBottom: '1px solid #2d3748',
    fontSize: 12,
    fontWeight: 600,
    color: '#718096',
    textTransform: 'uppercase',
    letterSpacing: '0.1em',
    flexShrink: 0,
  },
  scroll: {
    overflowY: 'auto',
    flex: 1,
    padding: '6px 14px',
    display: 'flex',
    flexDirection: 'column',
    gap: 4,
  },
  entry: {
    display: 'flex',
    alignItems: 'center',
    gap: 8,
  },
  dot: {
    width: 6,
    height: 6,
    borderRadius: '50%',
    flexShrink: 0,
  },
}

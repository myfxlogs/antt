import React from 'react';

const ConsoleDock: React.FC = () => (
  <div style={{
    background: '#0d1117', borderTop: '1px solid #21262d',
    padding: '4px 12px', fontSize: 11, fontFamily: 'monospace',
    color: '#8b949e', height: 24, overflow: 'hidden',
  }}>
    Console — Ready
  </div>
);

export default ConsoleDock;

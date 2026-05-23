import React from 'react';

interface InspectorProps { item?: { kind: string; name: string; summary?: string } }

const Inspector: React.FC<InspectorProps> = ({ item }) => (
  <div style={{ padding: 16, fontSize: 13 }}>
    <h4 style={{ fontSize: 11, color: '#8c8c8c', textTransform: 'uppercase', letterSpacing: 1, marginBottom: 12 }}>Inspector</h4>
    {item ? (
      <div>
        <div style={{ fontWeight: 600 }}>{item.kind}</div>
        <div style={{ color: '#5A6B75' }}>{item.name}</div>
        {item.summary && <div style={{ marginTop: 8, color: '#8c8c8c', fontSize: 12 }}>{item.summary}</div>}
      </div>
    ) : (
      <div style={{ color: '#bfbfbf', fontSize: 12 }}>Select an item to inspect</div>
    )}
  </div>
);

export default Inspector;

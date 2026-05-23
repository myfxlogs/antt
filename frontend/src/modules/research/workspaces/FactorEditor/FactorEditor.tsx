import React from 'react';
import { EquityCurve, ICTimeSeries, HeatMap } from '../charts';

const sampleData = Array.from({ length: 100 }, (_, i) => Math.sin(i / 8));
const sampleIC = Array.from({ length: 100 }, (_, i) => Math.cos(i / 10) * 0.04 + 0.02);

const FactorEditor: React.FC = () => {
  return (
    <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12, padding: 16 }}>
      <div style={cardStyle}>
        <h4 style={headerStyle}>Factor Values</h4>
        <EquityCurve data={sampleData} height={200} />
      </div>
      <div style={cardStyle}>
        <h4 style={headerStyle}>Rolling IC</h4>
        <ICTimeSeries data={sampleIC} height={200} />
      </div>
      <div style={{ ...cardStyle, gridColumn: '1 / -1' }}>
        <h4 style={headerStyle}>Factor Correlation Matrix</h4>
        <HeatMap
          data={[[1,0.3,0.1],[0.3,1,0.2],[0.1,0.2,1]]}
          xLabels={['mom_20','rev_5','vol_20']}
          yLabels={['mom_20','rev_5','vol_20']}
          height={200}
        />
      </div>
    </div>
  );
};

const cardStyle: React.CSSProperties = { background: '#161b22', borderRadius: 6, padding: 12 };
const headerStyle: React.CSSProperties = { color: '#8b949e', fontSize: 11, marginBottom: 8, textTransform: 'uppercase' };

export default FactorEditor;

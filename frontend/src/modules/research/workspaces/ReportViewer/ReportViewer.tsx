import React from 'react';
import { Descriptions, Tag } from 'antd';
import { EquityCurve, ICTimeSeries } from '../../charts';

const sampleData = Array.from({ length: 200 }, (_, i) => 1 + i * 0.0015 + Math.sin(i / 12) * 0.015);
const sampleIC = Array.from({ length: 100 }, (_, i) => Math.sin(i / 7) * 0.035 + 0.025);

const ReportViewer: React.FC = () => {
  return (
    <div style={{ padding: 16, color: '#c9d1d9' }}>
      <Descriptions column={2} size="small" title={<span style={{ color: '#e6e6e6' }}>Report Summary</span>}>
        <Descriptions.Item label="IC Mean">0.034</Descriptions.Item>
        <Descriptions.Item label="IR">0.42</Descriptions.Item>
        <Descriptions.Item label="Sharpe">1.24</Descriptions.Item>
        <Descriptions.Item label="Max DD">-8.2%</Descriptions.Item>
        <Descriptions.Item label="PSR">0.96</Descriptions.Item>
        <Descriptions.Item label="Haircut SR">0.62</Descriptions.Item>
        <Descriptions.Item label="Verdict"><Tag color="green">PASSED</Tag></Descriptions.Item>
      </Descriptions>
      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12, marginTop: 16 }}>
        <div style={cardStyle}><h4 style={headerStyle}>Equity Curve</h4><EquityCurve data={sampleData} height={220} /></div>
        <div style={cardStyle}><h4 style={headerStyle}>Rolling IC</h4><ICTimeSeries data={sampleIC} height={220} /></div>
      </div>
    </div>
  );
};

const cardStyle: React.CSSProperties = { background: '#161b22', borderRadius: 6, padding: 12 };
const headerStyle: React.CSSProperties = { color: '#8b949e', fontSize: 11, marginBottom: 8, textTransform: 'uppercase' };

export default ReportViewer;

import React from 'react';
import { Progress, Statistic, Row, Col } from 'antd';
import { FeatureImportance, EquityCurve } from '../../charts';

const oosEquity = Array.from({ length: 51 }, (_, i) => 1 + i * 0.003 + Math.sin(i / 5) * 0.01);

const ModelTrainingMonitor: React.FC = () => {
  const features = { mom_20: 0.35, vol_20: 0.25, rsi_dev_14: 0.18, rev_5: 0.12, atr_pct_14: 0.10 };
  return (
    <div style={{ padding: 16, color: '#c9d1d9' }}>
      <Row gutter={16} style={{ marginBottom: 16 }}>
        <Col span={6}><Statistic title="Epoch" value="42/100" valueStyle={{ fontSize: 16, color: '#c9d1d9' }} /></Col>
        <Col span={6}><Statistic title="Train RMSE" value="0.0234" precision={4} valueStyle={{ fontSize: 16, color: '#1677ff' }} /></Col>
        <Col span={6}><Statistic title="Val RMSE" value="0.0281" precision={4} valueStyle={{ fontSize: 16, color: '#faad14' }} /></Col>
        <Col span={6}><Statistic title="OOS Sharpe" value="1.24" precision={2} valueStyle={{ fontSize: 16, color: '#52c41a' }} /></Col>
      </Row>
      <Progress percent={42} strokeColor="#1677ff" />
      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12, marginTop: 16 }}>
        <div style={cardStyle}><h4 style={headerStyle}>Feature Importance</h4><FeatureImportance features={features} height={200} /></div>
        <div style={cardStyle}><h4 style={headerStyle}>OOS Equity</h4><EquityCurve data={oosEquity} height={200} /></div>
      </div>
    </div>
  );
};

const cardStyle: React.CSSProperties = { background: '#161b22', borderRadius: 6, padding: 12 };
const headerStyle: React.CSSProperties = { color: '#8b949e', fontSize: 11, marginBottom: 8, textTransform: 'uppercase' };

export default ModelTrainingMonitor;

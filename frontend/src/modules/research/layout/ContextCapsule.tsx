import React from 'react';
import { Select, Space, Tag } from 'antd';

interface Props {
  accountId: string; symbol: string; timeframe: string;
  onAccountChange: (v: string) => void; onSymbolChange: (v: string) => void; onTimeframeChange: (v: string) => void;
}

const accounts = [{ value: 'acc-1', label: 'MT5 Demo #12345' }];
const symbols = ['EURUSD', 'GBPUSD', 'USDJPY', 'XAUUSD', 'AUDUSD'];
const timeframes = ['M1', 'M5', 'M15', 'M30', 'H1', 'H4', 'D1', 'W1'];

const ContextCapsule: React.FC<Props> = ({ accountId, symbol, timeframe, onAccountChange, onSymbolChange, onTimeframeChange }) => (
  <Space size={4} style={{ fontSize: 12 }}>
    <Select size="small" value={accountId || undefined} placeholder="Account" onChange={onAccountChange}
      options={accounts} style={{ minWidth: 130 }} bordered={false} />
    <Tag color="blue" style={{ margin: 0 }}>·</Tag>
    <Select size="small" value={symbol} onChange={onSymbolChange}
      options={symbols.map(s => ({ value: s, label: s }))} style={{ minWidth: 80 }} bordered={false} />
    <Select size="small" value={timeframe} onChange={onTimeframeChange}
      options={timeframes.map(t => ({ value: t, label: t }))} style={{ minWidth: 55 }} bordered={false} />
    <Tag color={accountId ? 'green' : 'default'} style={{ fontSize: 10, margin: 0 }}>
      {accountId ? 'ON' : 'OFF'}
    </Tag>
  </Space>
);

export default ContextCapsule;

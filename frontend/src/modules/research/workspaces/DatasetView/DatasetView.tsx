import React from 'react';
import { Select, Button, Space, Table, Tag } from 'antd';

const DatasetView: React.FC = () => (
  <div style={{ padding: 16, color: '#c9d1d9' }}>
    <Space style={{ marginBottom: 16 }}>
      <Select placeholder="Account" style={{ width: 160 }} />
      <Select placeholder="Symbol" style={{ width: 120 }} options={['EURUSD','GBPUSD','USDJPY','XAUUSD'].map(s=>({value:s,label:s}))} />
      <Select placeholder="Timeframe" style={{ width: 80 }} options={['M1','M5','H1','H4','D1'].map(t=>({value:t,label:t}))} />
      <Button type="primary">Build Dataset</Button>
    </Space>
    <Table size="small" dataSource={[]} columns={[
      { title:'ID', dataIndex:'id', key:'id' },
      { title:'Kind', dataIndex:'kind', key:'kind', render: (v:string)=><Tag>{v}</Tag> },
      { title:'Symbols', dataIndex:'symbols', key:'symbols' },
      { title:'SHA256', dataIndex:'sha256', key:'sha256', render: (v:string) => v?.slice(0,8)+'...' },
      { title:'Bars', dataIndex:'rowCount', key:'rowCount' },
    ]} />
  </div>
);

export default DatasetView;

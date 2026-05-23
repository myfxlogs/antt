import React, { useState, useEffect } from 'react';
import { Tree, Tabs, Button, Space, Descriptions, Table, Tag, Select, Typography } from 'antd';
import {
  DatabaseOutlined, LineChartOutlined, ExperimentOutlined,
  FileTextOutlined, BulbOutlined, ReloadOutlined,
} from '@ant-design/icons';
import { researchClient } from '../client/research';
import { deferEffect } from '@/pages/strategy/lib/deferEffect';

const { Text } = Typography;

/* ── Resource Tree ── */
const TREE_DATA = [
  { key: 'data', icon: <DatabaseOutlined />, title: 'Data', children: [
    { key: 'tab-datasets', title: 'Datasets', isLeaf: true },
    { key: 'tab-universes', title: 'Universes', isLeaf: true },
  ]},
  { key: 'hypotheses', icon: <BulbOutlined />, title: 'Hypotheses', isLeaf: true },
  { key: 'tab-factors', icon: <LineChartOutlined />, title: 'Factors', isLeaf: true },
  { key: 'tab-signals', icon: <ExperimentOutlined />, title: 'Signals', isLeaf: true },
  { key: 'tab-models', icon: <ExperimentOutlined />, title: 'Models', isLeaf: true },
  { key: 'tab-reports', icon: <FileTextOutlined />, title: 'Reports', isLeaf: true },
];

/* ── Context Capsule: wired to backend ── */
const ContextCapsule: React.FC = () => {
  const [accounts, setAccounts] = useState<{ accountId: string; broker: string; accountNumber: string; isDisabled: boolean; isConnected: boolean }[]>([]);
  const [symbols, setSymbols] = useState<string[]>([]);
  const [accountId, setAccountId] = useState('');
  const [symbol, setSymbol] = useState('EURUSD');
  const [timeframe, setTimeframe] = useState('H1');

  useEffect(() => deferEffect(() => {
    researchClient.dataset.listAccounts({}).then(r => setAccounts(r.accounts)).catch(() => {});
  }), []);

  useEffect(() => deferEffect(() => {
    if (!accountId) { setSymbols([]); return; }
    researchClient.dataset.listSymbols({ accountId }).then(r => setSymbols(r.symbols)).catch(() => {});
  }), [accountId]);

  return (
    <Space size={4}>
      <Select size="small" value={accountId || undefined} placeholder="Select Account"
        onChange={v => { setAccountId(v); setSymbol(''); }}
        options={accounts.filter(a => a.isConnected && !a.isDisabled).map(a => ({ value: a.accountId, label: `${a.accountNumber} (${a.broker})` }))}
        style={{ minWidth: 160, fontSize: 12 }} />
      <Select size="small" value={symbol || undefined} placeholder="Symbol"
        onChange={setSymbol} disabled={!accountId}
        options={(symbols.length ? symbols : ['EURUSD','GBPUSD','USDJPY','XAUUSD','AUDUSD']).map(s => ({ value: s, label: s }))}
        style={{ minWidth: 80, fontSize: 12 }} />
      <Select size="small" value={timeframe} onChange={setTimeframe}
        options={['M1','M5','M15','M30','H1','H4','D1','W1'].map(t => ({ value: t, label: t }))}
        style={{ minWidth: 60, fontSize: 12 }} />
    </Space>
  );
};

/* ── Datasets View ── */
const DatasetsView: React.FC = () => {
  const [datasets, setDatasets] = useState<any[]>([]);
  useEffect(() => deferEffect(() => { researchClient.dataset.listDatasets({ limit: 50 }).then(r => setDatasets(r.datasets)).catch(() => {}); }), []);
  return (
    <Table size="small" dataSource={datasets} rowKey="id" columns={[
      { title: 'ID', dataIndex: 'id', render: (v: string) => <Text code>{v?.slice(0, 8)}</Text> },
      { title: 'Kind', dataIndex: 'kind', render: (v: number) => <Tag>{['','SINGLE','PANEL','UNIVERSE'][v] || v}</Tag> },
      { title: 'Symbols', dataIndex: 'symbols', render: (v: string[]) => v?.join(', ') },
      { title: 'TF', dataIndex: 'timeframe' },
      { title: 'Bars', dataIndex: 'rowCount' },
    ]} />
  );
};

/* ── Factors View ── */
const FactorsView: React.FC = () => {
  const [factors, setFactors] = useState<any[]>([]);
  useEffect(() => deferEffect(() => { researchClient.factor.listFactors({ limit: 50 }).then(r => setFactors(r.factors)).catch(() => {}); }), []);
  return (
    <Table size="small" dataSource={factors} rowKey="factorId" columns={[
      { title: 'ID', dataIndex: 'factorId', render: (v: string) => <Text code>{v}</Text> },
      { title: 'Category', dataIndex: 'category' },
      { title: 'Status', dataIndex: 'status', render: (v: number) => {
        const labels = ['','Draft','Tested','Reviewed','Approved','Paper','Production','Deprecated'];
        const colors = ['','default','blue','gold','green','orange','green','red'] as const;
        return <Tag color={colors[v] || 'default'}>{labels[v] || v}</Tag>;
      }},
    ]} />
  );
};

/* ── Main Component ── */
const ResearchShell: React.FC = () => {
  const [tab, setTab] = useState('tab-datasets');
  const [selectedTreeKey, setSelectedTreeKey] = useState('tab-datasets');

  return (
    <div style={{ display: 'flex', height: 'calc(100vh - 120px)', gap: 0 }}>
      {/* Left Sidebar */}
      <div style={{ width: 220, minWidth: 220, background: '#FFFFFF', borderRight: '1px solid rgba(0,0,0,0.06)', overflow: 'auto', padding: '8px 4px' }}>
        <Tree showIcon treeData={TREE_DATA} defaultExpandAll selectedKeys={[selectedTreeKey]}
          onSelect={keys => { const k = keys[0] as string; if (k) { setSelectedTreeKey(k); setTab(k); } }}
          style={{ background: 'transparent', fontSize: 13 }} />
      </div>

      {/* Main Content */}
      <div style={{ flex: 1, display: 'flex', flexDirection: 'column', overflow: 'auto' }}>
        {/* Toolbar */}
        <div style={{ background: '#FFFFFF', borderBottom: '1px solid rgba(0,0,0,0.06)', padding: '8px 12px', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <ContextCapsule />
          <Space>
            <Button size="small" icon={<ReloadOutlined />} onClick={() => setTab(t => t + '_')}>Refresh</Button>
          </Space>
        </div>
        {/* Panel area */}
        <Tabs activeKey={tab} onChange={setTab} size="small" style={{ background: '#F5F7F9', padding: '0 12px' }}
          tabBarStyle={{ marginBottom: 0 }}
          items={[
            { key: 'tab-datasets', label: 'Datasets', children: <DatasetsView /> },
            { key: 'tab-universes', label: 'Universes', children: <Placeholder name="Universes" /> },
            { key: 'tab-factors', label: 'Factors', children: <FactorsView /> },
            { key: 'tab-signals', label: 'Signals', children: <Placeholder name="Signals" /> },
            { key: 'tab-models', label: 'Models', children: <Placeholder name="Models" /> },
            { key: 'tab-reports', label: 'Reports', children: <Placeholder name="Reports" /> },
          ]} />
      </div>

      {/* Right Inspector */}
      <div style={{ width: 260, minWidth: 260, background: '#FFFFFF', borderLeft: '1px solid rgba(0,0,0,0.06)', padding: 16, fontSize: 13 }}>
        <Text strong style={{ fontSize: 11, color: '#8c8c8c', textTransform: 'uppercase' }}>Inspector</Text>
        <Descriptions column={1} size="small" style={{ marginTop: 8 }}>
          <Descriptions.Item label="Account">—</Descriptions.Item>
          <Descriptions.Item label="Symbol">—</Descriptions.Item>
          <Descriptions.Item label="Timeframe">—</Descriptions.Item>
          <Descriptions.Item label="Status">Ready</Descriptions.Item>
        </Descriptions>
      </div>
    </div>
  );
};

const Placeholder: React.FC<{ name: string }> = ({ name }) => (
  <div style={{ padding: 24, color: '#8c8c8c' }}>{name} — Coming soon</div>
);

export default ResearchShell;

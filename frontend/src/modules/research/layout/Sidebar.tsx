import React from 'react';
import { Tree } from 'antd';
import { DatabaseOutlined, LineChartOutlined, ExperimentOutlined, FileTextOutlined, BulbOutlined } from '@ant-design/icons';

const treeData = [
  { key: 'data', icon: <DatabaseOutlined />, title: 'Data', children: [
    { key: 'data-datasets', title: 'Datasets' },
    { key: 'data-universes', title: 'Universes' },
  ]},
  { key: 'hypotheses', icon: <BulbOutlined />, title: 'Hypotheses' },
  { key: 'factors', icon: <LineChartOutlined />, title: 'Factors' },
  { key: 'signals', icon: <ExperimentOutlined />, title: 'Signals' },
  { key: 'models', icon: <ExperimentOutlined />, title: 'Models' },
  { key: 'reports', icon: <FileTextOutlined />, title: 'Reports' },
];

const Sidebar: React.FC = () => (
  <div style={{ padding: '8px 4px' }}>
    <Tree showIcon treeData={treeData} defaultExpandAll style={{ background: 'transparent', fontSize: 13 }} />
  </div>
);

export default Sidebar;

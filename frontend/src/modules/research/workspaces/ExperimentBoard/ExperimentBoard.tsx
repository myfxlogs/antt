import React from 'react';
import { Card, Tag, Space } from 'antd';
import { CheckCircleOutlined, CloseCircleOutlined } from '@ant-design/icons';

interface ExperimentBoardProps {
  experiments?: { id: string; name: string; status: string; metric?: string }[];
}

const ExperimentBoard: React.FC<ExperimentBoardProps> = ({ experiments = [] }) => {
  const columns = ['Queued', 'Running', 'Succeeded', 'Failed'];
  const grouped = columns.reduce((acc, col) => ({ ...acc, [col]: experiments.filter(e => e.status === col.toLowerCase()) }), {} as Record<string, typeof experiments>);

  return (
    <div style={{ display: 'flex', gap: 12, padding: 16, overflow: 'auto', height: '100%' }}>
      {columns.map(col => (
        <div key={col} style={{ flex: 1, minWidth: 200, background: '#161b22', borderRadius: 6, padding: 8 }}>
          <h4 style={{ color: '#8b949e', fontSize: 11, marginBottom: 8 }}>{col}</h4>
          {grouped[col]?.map(exp => (
            <Card key={exp.id} size="small" style={{ marginBottom: 6, background: '#0d1117', border: '1px solid #21262d' }}>
              <Space>
                {exp.status === 'succeeded' ? <CheckCircleOutlined style={{ color: '#52c41a' }} /> :
                 exp.status === 'failed' ? <CloseCircleOutlined style={{ color: '#d4380d' }} /> : null}
                <span style={{ fontSize: 12 }}>{exp.name}</span>
                {exp.metric && <Tag>{exp.metric}</Tag>}
              </Space>
            </Card>
          ))}
        </div>
      ))}
    </div>
  );
};

export default ExperimentBoard;

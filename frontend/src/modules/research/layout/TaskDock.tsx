import React, { useState } from 'react';
import { Empty, Progress } from 'antd';
import { CaretUpOutlined, CaretDownOutlined } from '@ant-design/icons';
import { useResearchStore, ResearchTask } from '../state/researchStore';

const TaskDock: React.FC = () => {
  const [expanded, setExpanded] = useState(false);
  const tasks = useResearchStore(s => s.tasks);
  const running = tasks.filter(t => t.status === 'running' || t.status === 'queued');

  return (
    <div style={{ background: '#FFFFFF', borderTop: '1px solid rgba(0,0,0,0.06)' }}>
      <div onClick={() => setExpanded(!expanded)} style={{
        display: 'flex', justifyContent: 'space-between', alignItems: 'center',
        padding: '4px 12px', fontSize: 11, cursor: 'pointer', userSelect: 'none',
        color: '#5A6B75',
      }}>
        <span>Tasks ({running.length})</span>
        {expanded ? <CaretDownOutlined /> : <CaretUpOutlined />}
      </div>
      {expanded && (
        <div style={{ maxHeight: 150, overflow: 'auto', padding: '4px 12px', fontSize: 12 }}>
          {running.length === 0 ? (
            <Empty description="No active tasks" image={Empty.PRESENTED_IMAGE_SIMPLE} />
          ) : running.map(t => <TaskRow key={t.id} task={t} />)}
        </div>
      )}
    </div>
  );
};

const TaskRow: React.FC<{ task: ResearchTask }> = ({ task }) => (
  <div style={{ marginBottom: 4 }}>
    <div style={{ display: 'flex', justifyContent: 'space-between' }}>
      <span>{task.kind}</span>
      <span style={{ color: task.status === 'failed' ? '#ff4d4f' : '#8c8c8c' }}>{task.status}</span>
    </div>
    <Progress percent={Math.round(task.progress * 100)} size="small" showInfo={false}
      strokeColor={task.status === 'failed' ? '#ff4d4f' : '#1677ff'} />
  </div>
);

export default TaskDock;

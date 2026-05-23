import React, { useState, useEffect } from 'react';
import { Modal, Input, List } from 'antd';
import { SearchOutlined } from '@ant-design/icons';

interface Command {
  id: string; label: string; action: () => void;
}

const commands: Command[] = [
  { id: 'new-hypothesis', label: 'New Hypothesis', action: () => {} },
  { id: 'build-dataset', label: 'Build Dataset', action: () => {} },
  { id: 'run-factor-test', label: 'Run Factor Test', action: () => {} },
  { id: 'train-model', label: 'Train Model', action: () => {} },
  { id: 'run-robustness', label: 'Run Robustness Suite', action: () => {} },
  { id: 'open-reports', label: 'Open Reports', action: () => {} },
];

const CommandPalette: React.FC = () => {
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState('');

  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key === 'k') { e.preventDefault(); setOpen(true); }
      if (e.key === 'Escape') setOpen(false);
    };
    window.addEventListener('keydown', handler);
    return () => window.removeEventListener('keydown', handler);
  }, []);

  const filtered = commands.filter(c => c.label.toLowerCase().includes(query.toLowerCase()));

  return (
    <Modal open={open} onCancel={() => setOpen(false)} footer={null} title={null} width={500}
      styles={{ body: { padding: 0 } }}>
      <Input prefix={<SearchOutlined />} value={query} onChange={e => setQuery(e.target.value)}
        placeholder="Type a command..." bordered={false} autoFocus
        style={{ padding: '12px 16px', fontSize: 15 }}
      />
      <List dataSource={filtered} renderItem={c => (
        <List.Item onClick={() => { c.action(); setOpen(false); }}
          style={{ padding: '8px 16px', cursor: 'pointer' }}>
          {c.label}
        </List.Item>
      )} />
    </Modal>
  );
};

export default CommandPalette;

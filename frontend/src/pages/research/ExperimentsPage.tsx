import React, { useState, useEffect, useCallback } from 'react';
import { Card, Statistic, Row, Col, Table, Tag, Typography, Button, Space } from 'antd';
import { ReloadOutlined, StopOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { researchClient } from '@/modules/research/client/research';
import { deferEffect } from '@/pages/strategy/lib/deferEffect';

const { Text } = Typography;

const statusColors: Record<string, string> = {
  '0': 'default', '1': '#8c8c8c', '2': '#1677ff', '3': '#52c41a', '4': '#ff4d4f', '5': '#faad14',
  QUEUED: '#8c8c8c', RUNNING: '#1677ff', SUCCEEDED: '#52c41a', FAILED: '#ff4d4f', CANCELLED: '#faad14',
};
const statusLabels: Record<string, string> = {
  '0': '-', '1': 'QUEUED', '2': 'RUNNING', '3': 'SUCCEEDED', '4': 'FAILED', '5': 'CANCELLED',
};
const kindLabels: Record<string, string> = {
  '0': '-', '1': 'DATASET', '2': 'FACTOR', '3': 'SIGNAL', '4': 'MODEL', '5': 'ROBUSTNESS', '6': 'PAPER',
};

const ExperimentsPage: React.FC = () => {
  const { t } = useTranslation();

  const [tasks, setTasks] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);

  const fetchTasks = useCallback(async () => {
    setLoading(true);
    try {
      const r = await researchClient.task.listResearchTasks({ limit: 50 });
      setTasks(r.tasks || []);
    } catch { setTasks([]); }
    setLoading(false);
  }, []);
  useEffect(() => { deferEffect(fetchTasks); }, [fetchTasks]);

  const queued = tasks.filter(t => t.status === 1 || t.status === '1').length;
  const running = tasks.filter(t => t.status === 2 || t.status === '2').length;
  const succeeded = tasks.filter(t => t.status === 3 || t.status === '3').length;
  const failed = tasks.filter(t => t.status === 4 || t.status === '4').length;

  const handleCancel = async (taskId: string) => {
    try {
      await researchClient.task.cancelResearchTask({ taskId });
      fetchTasks();
    } catch {}
  };

  const columns = [
    { title: 'Task ID', dataIndex: 'taskId', width: 110, render: (v: string) => <Text code copyable>{v?.slice(0, 8)}</Text> },
    { title: t('research.experiment.kind', '类型'), dataIndex: 'kind', width: 100,
      render: (v: number) => <Tag>{kindLabels[String(v)] || v}</Tag> },
    { title: t('research.experiment.subject', '主体'), dataIndex: 'subjectId',
      render: (v: string) => v ? <Text code>{v}</Text> : '-' },
    { title: t('research.experiment.status', '状态'), dataIndex: 'status', width: 100,
      render: (v: number) => <Tag color={statusColors[String(v)] || 'default'}>{statusLabels[String(v)] || v}</Tag> },
    { title: t('research.experiment.error', '错误'), dataIndex: 'error', ellipsis: true, render: (v: string) => v || '-' },
    { title: '', width: 50,
      render: (_: any, record: any) => {
        const s = String(record.status);
        if (s === '1' || s === '2' || s === 'QUEUED' || s === 'RUNNING') {
          return <Button size="small" danger icon={<StopOutlined />} onClick={() => handleCancel(record.taskId)} />;
        }
        return null;
      },
    },
  ];

  return (
    <div>
      <Row gutter={16} style={{ marginBottom: 16 }}>
        <Col span={6}><Card size="small">
          <Statistic title={t('research.experiment.queued', '排队')} value={queued} valueStyle={{ color: '#8c8c8c', fontSize: 18 }} />
        </Card></Col>
        <Col span={6}><Card size="small">
          <Statistic title={t('research.experiment.running', '运行中')} value={running} valueStyle={{ color: '#1677ff', fontSize: 18 }} />
        </Card></Col>
        <Col span={6}><Card size="small">
          <Statistic title={t('research.experiment.succeeded', '成功')} value={succeeded} valueStyle={{ color: '#52c41a', fontSize: 18 }} />
        </Card></Col>
        <Col span={6}><Card size="small">
          <Statistic title={t('research.experiment.failed', '失败')} value={failed} valueStyle={{ color: '#ff4d4f', fontSize: 18 }} />
        </Card></Col>
      </Row>

      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 12 }}>
        <Text strong>{t('research.tabs.experiments')}</Text>
        <Button icon={<ReloadOutlined />} onClick={fetchTasks} loading={loading}>
          {t('research.experiment.refresh', '刷新')}
        </Button>
      </div>
      <Table size="small" dataSource={tasks} rowKey="taskId" loading={loading} columns={columns} />
    </div>
  );
};
export default ExperimentsPage;

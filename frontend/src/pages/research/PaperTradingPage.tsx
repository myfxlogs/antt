import React, { useState, useEffect, useCallback } from 'react';
import { Table, Tag, Typography, Button, Card, Statistic, Row, Col, message, Space, Popconfirm } from 'antd';
import { ReloadOutlined, PlayCircleOutlined, StopOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { researchClient } from '@/modules/research/client/research';
import { deferEffect } from '@/pages/strategy/lib/deferEffect';

const { Text } = Typography;

const statusColors: Record<string, string> = { running: '#1677ff', completed: '#52c41a', failed: '#ff4d4f' };

const PaperTradingPage: React.FC = () => {
  const { t } = useTranslation();

  const [runs, setRuns] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);

  const fetchRuns = useCallback(async () => {
    setLoading(true);
    try {
      const r = await researchClient.paperTrading.listPaperTrading({ limit: 50 });
      setRuns(r.runs || []);
    } catch { setRuns([]); }
    setLoading(false);
  }, []);
  useEffect(() => { deferEffect(fetchRuns); }, [fetchRuns]);

  const runningCount = runs.filter(r => r.status === 'running').length;
  const completedCount = runs.filter(r => r.status === 'completed').length;

  const handleStop = async (runId: string) => {
    try {
      await researchClient.paperTrading.stopPaperTrading({ runId });
      message.success(t('research.paperTrading.stopSuccess', '已停止'));
      fetchRuns();
    } catch (e: any) {
      message.error(e?.message || t('research.paperTrading.stopFailed', '停止失败'));
    }
  };

  const columns = [
    { title: 'Run ID', dataIndex: 'id', width: 110, render: (v: string) => <Text code copyable>{v?.slice(0, 8)}</Text> },
    { title: t('research.paperTrading.subjectKind', '类型'), dataIndex: 'subjectKind', width: 80, render: (v: string) => <Tag>{v}</Tag> },
    { title: t('research.paperTrading.subjectId', '主体'), dataIndex: 'subjectId', render: (v: string) => <Text code>{v}</Text> },
    { title: t('research.paperTrading.status', '状态'), dataIndex: 'status', width: 100,
      render: (v: string) => <Tag color={statusColors[v] || 'default'}>{v}</Tag> },
    { title: t('research.paperTrading.metrics', '指标'), dataIndex: 'metricsJson', ellipsis: true, width: 200,
      render: (v: string) => {
        if (!v) return '-';
        try {
          const m = JSON.parse(v);
          return `Sharpe: ${m.sharpe?.toFixed(2) || '-'}  DD: ${m.max_dd?.toFixed(1) || '-'}%`;
        } catch { return '-'; }
      }},
    { title: t('research.paperTrading.bias', '偏离'), dataIndex: 'biasVsBacktestJson', width: 120, ellipsis: true,
      render: (v: string) => v ? <Text type="warning">{t('research.paperTrading.checkBias', '查看')}</Text> : '-' },
    { title: '', width: 50,
      render: (_: any, record: any) => record.status === 'running' ? (
        <Popconfirm title={t('research.paperTrading.confirmStop', '确定停止？')} onConfirm={() => handleStop(record.id)}>
          <Button size="small" danger icon={<StopOutlined />} />
        </Popconfirm>
      ) : null,
    },
  ];

  return (
    <div>
      <Card size="small" style={{ marginBottom: 12 }}>
        <Row gutter={16}>
          <Col span={8}>
            <Statistic title={t('research.paperTrading.active', '运行中')} value={runningCount}
              valueStyle={{ color: '#1677ff', fontSize: 20 }} />
          </Col>
          <Col span={8}>
            <Statistic title={t('research.paperTrading.completed', '已完成')} value={completedCount}
              valueStyle={{ color: '#52c41a', fontSize: 20 }} />
          </Col>
          <Col span={8}>
            <Statistic title={t('research.paperTrading.total', '总计')} value={runs.length}
              valueStyle={{ fontSize: 20 }} />
          </Col>
        </Row>
        <Space style={{ marginTop: 12 }}>
          <Text type="secondary">{t('research.paperTrading.gateHint', '上线前需N=30天纸交易验证，Paper Sharpe vs CPCV p50 ≤ 30%偏离')}</Text>
        </Space>
      </Card>

      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 12 }}>
        <Text strong>{t('research.tabs.paperTrading')}</Text>
        <Button icon={<ReloadOutlined />} onClick={fetchRuns} loading={loading}>
          {t('research.paperTrading.refresh', '刷新')}
        </Button>
      </div>
      <Table size="small" dataSource={runs} rowKey="id" loading={loading} columns={columns} />
    </div>
  );
};
export default PaperTradingPage;

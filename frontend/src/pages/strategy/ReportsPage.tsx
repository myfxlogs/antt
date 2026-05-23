import React, { useState, useEffect, useCallback } from 'react';
import { Table, Tag, Typography, Button, Space, Select } from 'antd';
import { ReloadOutlined, FileTextOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { researchClient } from '@/modules/research/client/research';
import { deferEffect } from '@/pages/strategy/lib/deferEffect';

const { Text, Paragraph } = Typography;

const REPORT_TYPE_OPTIONS = [
  { value: 0, label: 'All' },
  { value: 1, label: 'Single Factor' },
  { value: 2, label: 'Robustness' },
  { value: 3, label: 'Model' },
  { value: 4, label: 'Portfolio' },
  { value: 5, label: 'Comparison' },
];

const TYPE_COLORS: Record<number, string> = {
  0: 'default', 1: 'blue', 2: 'purple', 3: 'orange', 4: 'green', 5: 'volcano',
};

const ReportsPage: React.FC = () => {
  const { t } = useTranslation();

  const [reports, setReports] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [typeFilter, setTypeFilter] = useState<number | undefined>();

  const fetchReports = useCallback(async () => {
    setLoading(true);
    try {
      const r = await researchClient.report.listReports({ reportType: typeFilter ?? 0, limit: 50 });
      setReports(r.reports || []);
    } catch { setReports([]); }
    setLoading(false);
  }, [typeFilter]);
  useEffect(() => { deferEffect(fetchReports); }, [fetchReports]);

  const formatMetric = (v: string) => {
    if (!v) return '-';
    try {
      const m = JSON.parse(v);
      const parts: string[] = [];
      if (m.sharpe != null) parts.push(`Sharpe: ${Number(m.sharpe).toFixed(2)}`);
      if (m.max_dd != null) parts.push(`DD: ${Number(m.max_dd).toFixed(1)}%`);
      if (m.verdict) parts.push(`[${m.verdict}]`);
      return parts.join(' ') || v;
    } catch { return v; }
  };

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 12 }}>
        <Space>
          <Select placeholder="Report Type" allowClear style={{ width: 160 }} value={typeFilter}
            onChange={v => setTypeFilter(v)}
            options={REPORT_TYPE_OPTIONS} />
        </Space>
        <Button icon={<ReloadOutlined />} onClick={fetchReports} loading={loading}>Refresh</Button>
      </div>
      <Table size="small" dataSource={reports} rowKey="reportId" loading={loading} columns={[
        { title: 'ID', dataIndex: 'reportId', width: 100, render: (v: string) => <Text code copyable>{v?.slice(0, 8)}</Text> },
        { title: 'Type', dataIndex: 'reportType', width: 110,
          render: (v: number) => <Tag color={TYPE_COLORS[v] || 'default'}>{REPORT_TYPE_OPTIONS.find(o => o.value === v)?.label || v}</Tag> },
        { title: 'Subject', dataIndex: ['subject', 'kind'], width: 80, render: (v: string) => v || '-' },
        { title: 'Subject ID', dataIndex: ['subject', 'id'], width: 100, render: (v: string) => v ? <Text code>{v}</Text> : '-' },
        { title: 'Hypothesis', dataIndex: 'hypothesisId', width: 110, render: (v: string) => v ? <Text code>{v?.slice(0, 8)}</Text> : '-' },
        { title: 'Metrics', dataIndex: 'metricsJson', ellipsis: true,
          render: (v: string) => <Text style={{ fontSize: 12 }}>{formatMetric(v)}</Text> },
        { title: 'Summary', dataIndex: 'summaryText', ellipsis: true,
          render: (v: string) => v ? <Paragraph ellipsis={{ rows: 1 }} style={{ margin: 0, fontSize: 12 }}>{v}</Paragraph> : '-' },
      ]} />
    </div>
  );
};

export default ReportsPage;
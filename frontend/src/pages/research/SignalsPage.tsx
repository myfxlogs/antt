import React, { useState, useEffect, useCallback } from 'react';
import { Table, Button, Space, Typography, Tag, Card, Form, Input, Select, message } from 'antd';
import { ReloadOutlined, PlusOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { researchClient } from '@/modules/research/client/research';
import { deferEffect } from '@/pages/strategy/lib/deferEffect';

const { Text } = Typography;

const RULE_OPTIONS = [
  { value: 'threshold_zscore', label: 'Z-Score 阈值' },
  { value: 'breakout', label: '突破' },
  { value: 'crossover', label: '均线交叉' },
  { value: 'percentile', label: '分位数' },
];

const REGIME_OPTIONS = [
  { value: 'trend', label: '趋势' },
  { value: 'range', label: '震荡' },
  { value: 'any', label: '不限' },
];

const STATUS_LABELS = ['','Draft','Reviewed','Approved','Deprecated'];
const STATUS_COLORS = ['','default','gold','green','red'] as const;

const SignalsPage: React.FC = () => {
  const { t } = useTranslation();
  const [form] = Form.useForm();

  const [data, setData] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [creating, setCreating] = useState(false);

  // ── Available factors for base_factor_id picker ──
  const [factors, setFactors] = useState<{ value: string; label: string }[]>([]);
  const fetchFactors = useCallback(async () => {
    try {
      const r = await researchClient.factor.listFactors({ limit: 100 });
      setFactors((r.factors || []).map((f: any) => ({ value: f.factorId, label: `${f.factorId} (${f.category})` })));
    } catch { setFactors([]); }
  }, []);
  useEffect(() => { deferEffect(fetchFactors); }, [fetchFactors]);

  const fetchData = useCallback(async () => {
    setLoading(true);
    try { const r = await researchClient.signal.listSignals({ limit: 50 }); setData(r.signals); } catch {}
    setLoading(false);
  }, []);
  useEffect(() => { deferEffect(fetchData); }, [fetchData]);

  const handleCreate = async (values: any) => {
    setCreating(true);
    try {
      await researchClient.signal.createSignal({
        signalId: values.signalId,
        baseFactorId: values.baseFactorId,
        rule: values.rule,
        regime: values.regime || undefined,
        horizon: values.horizon || undefined,
        paramsJson: values.paramsJson || undefined,
      });
      message.success('信号创建成功');
      form.resetFields();
      fetchData();
    } catch (e: any) {
      message.error(e?.message || '创建失败');
    }
    setCreating(false);
  };

  return (
    <div>
      {/* ── Create Signal Form ── */}
      <Card size="small" style={{ marginBottom: 12 }}>
        <Form form={form} layout="vertical" onFinish={handleCreate}>
          <Space size="middle" wrap align="start">
            <Form.Item name="signalId" label="信号 ID" rules={[{ required: true, message: '请输入信号 ID' }]}>
              <Input placeholder="如：sig_mom_breakout" style={{ width: 200 }} />
            </Form.Item>
            <Form.Item name="baseFactorId" label="基础因子" rules={[{ required: true, message: '请选择基础因子' }]}>
              <Select style={{ minWidth: 200 }} options={factors} placeholder="选择因子" showSearch allowClear />
            </Form.Item>
            <Form.Item name="rule" label="规则" rules={[{ required: true, message: '请选择规则' }]}>
              <Select style={{ width: 160 }} options={RULE_OPTIONS} placeholder="选择规则" />
            </Form.Item>
            <Form.Item name="regime" label="市场状态">
              <Select style={{ width: 100 }} options={REGIME_OPTIONS} placeholder="不限" allowClear />
            </Form.Item>
            <Form.Item name="horizon" label="周期（可选）">
              <Input placeholder="如：20D" style={{ width: 100 }} />
            </Form.Item>
            <Form.Item label=" ">
              <Button type="primary" htmlType="submit" icon={<PlusOutlined />} loading={creating}>
                登记信号
              </Button>
            </Form.Item>
          </Space>
        </Form>
      </Card>

      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 12 }}>
        <Text strong>Signals</Text>
        <Button icon={<ReloadOutlined />} onClick={fetchData} loading={loading}>Refresh</Button>
      </div>
      <Table size="small" dataSource={data} rowKey="signalId" loading={loading} columns={[
        { title: 'ID', dataIndex: 'signalId', render: (v: string) => <Text code>{v}</Text> },
        { title: 'Base Factor', dataIndex: 'baseFactorId' },
        { title: 'Status', dataIndex: 'status', render: (v: number) => <Tag color={STATUS_COLORS[v] || 'default'}>{STATUS_LABELS[v] || v}</Tag> },
        { title: 'Owner', dataIndex: 'ownerId', render: (v: string) => <Text code>{v?.slice(0, 8)}</Text> },
      ]} />
    </div>
  );
};
export default SignalsPage;
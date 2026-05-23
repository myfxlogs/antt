import React, { useState, useEffect, useCallback } from 'react';
import { Table, Tag, Typography, Button, Space, Card, Form, Input, Select, InputNumber, message } from 'antd';
import { ReloadOutlined, PlusOutlined, RocketOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { researchClient } from '@/modules/research/client/research';
import { deferEffect } from '@/pages/strategy/lib/deferEffect';

const { Text } = Typography;

const MODEL_TYPES = [
  { value: 1, label: 'Regression' },
  { value: 2, label: 'Classification' },
];

const LABEL_KINDS = [
  { value: 'fixed_horizon', label: 'Fixed Horizon' },
  { value: 'triple_barrier', label: 'Triple Barrier' },
];

const STATUS_LABELS = ['','Draft','Tested','Reviewed','Approved','Paper Pending','Production','Deprecated'];
const STATUS_COLORS = ['','default','blue','gold','green','orange','green','red'] as const;

const ModelsPage: React.FC = () => {
  const { t } = useTranslation();
  const [form] = Form.useForm();

  const [models, setModels] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [training, setTraining] = useState(false);

  // ── Options for selects ──
  const [datasets, setDatasets] = useState<{ value: string; label: string }[]>([]);
  const [factors, setFactors] = useState<{ value: string; label: string }[]>([]);
  const [hypotheses, setHypotheses] = useState<{ value: string; label: string }[]>([]);

  useEffect(() => { deferEffect(async () => {
    try {
      const [dsR, facR, hypR] = await Promise.all([
        researchClient.dataset.listDatasets({ limit: 100 }),
        researchClient.factor.listFactors({ limit: 100 }),
        researchClient.hypothesis.listHypotheses({ limit: 50 }),
      ]);
      setDatasets((dsR.datasets || []).map((d: any) => ({ value: d.id, label: `${d.id?.slice(0,8)} (${d.symbols?.join(',')} ${d.timeframe})` })));
      setFactors((facR.factors || []).map((f: any) => ({ value: f.factorId, label: `${f.factorId} (${f.category})` })));
      setHypotheses((hypR.hypotheses || []).map((h: any) => ({ value: h.hypothesisId, label: h.title })));
    } catch {}
  }); }, []);

  const fetchModels = useCallback(async () => {
    setLoading(true);
    try { const r = await researchClient.model.listModels({ limit: 50 }); setModels(r.models); } catch {}
    setLoading(false);
  }, []);
  useEffect(() => { deferEffect(fetchModels); }, [fetchModels]);

  const handleTrain = async (values: any) => {
    setTraining(true);
    try {
      const resp = await researchClient.model.trainModel({
        datasetId: values.datasetId,
        factorIds: values.factorIds,
        hypothesisId: values.hypothesisId,
        modelType: values.modelType,
        labelKind: values.labelKind,
        labelHorizon: values.labelHorizon,
        cpcvN: values.cpcvN || 10,
        cpcvK: values.cpcvK || 2,
        embargoBars: values.embargoBars || 0,
      });
      message.success(`训练任务已提交: ${resp.taskId?.slice(0, 8)}`);
      form.resetFields();
      fetchModels();
    } catch (e: any) {
      message.error(e?.message || '训练提交失败');
    }
    setTraining(false);
  };

  const handlePromote = async (modelId: string) => {
    try {
      await researchClient.model.promoteModel({ modelId });
      message.success('模型已晋升');
      fetchModels();
    } catch (e: any) {
      message.error(e?.message || '晋升失败');
    }
  };

  return (
    <div>
      {/* ── Train Model Form ── */}
      <Card size="small" style={{ marginBottom: 12 }}>
        <Form form={form} layout="vertical" onFinish={handleTrain}>
          <Space size="middle" wrap align="start">
            <Form.Item name="datasetId" label="数据集" rules={[{ required: true, message: '请选择数据集' }]}>
              <Select style={{ minWidth: 220 }} options={datasets} placeholder="选择数据集" showSearch allowClear />
            </Form.Item>
            <Form.Item name="factorIds" label="因子" rules={[{ required: true, type: 'array', min: 1, message: '请选择因子' }]}>
              <Select mode="multiple" style={{ minWidth: 240 }} options={factors} placeholder="选择因子" showSearch allowClear />
            </Form.Item>
            <Form.Item name="hypothesisId" label="假设" rules={[{ required: true, message: '请选择假设' }]}>
              <Select style={{ minWidth: 200 }} options={hypotheses} placeholder="选择假设" showSearch allowClear />
            </Form.Item>
            <Form.Item name="modelType" label="模型类型" rules={[{ required: true, message: '请选择' }]}>
              <Select style={{ width: 140 }} options={MODEL_TYPES} placeholder="选择类型" />
            </Form.Item>
            <Form.Item name="labelKind" label="标签方式" initialValue="fixed_horizon">
              <Select style={{ width: 140 }} options={LABEL_KINDS} />
            </Form.Item>
            <Form.Item name="labelHorizon" label="标签周期">
              <InputNumber min={1} max={120} style={{ width: 80 }} placeholder="如 20" />
            </Form.Item>
            <Form.Item name="cpcvN" label="CPCV N" initialValue={10}>
              <InputNumber min={1} max={50} style={{ width: 70 }} />
            </Form.Item>
            <Form.Item name="cpcvK" label="CPCV K" initialValue={2}>
              <InputNumber min={1} max={10} style={{ width: 70 }} />
            </Form.Item>
            <Form.Item name="embargoBars" label="禁运K线" initialValue={0}>
              <InputNumber min={0} max={500} style={{ width: 80 }} />
            </Form.Item>
            <Form.Item label=" ">
              <Button type="primary" htmlType="submit" icon={<RocketOutlined />} loading={training}>
                训练模型
              </Button>
            </Form.Item>
          </Space>
        </Form>
      </Card>

      {/* ── Model List ── */}
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 12 }}>
        <Text strong>Models</Text>
        <Button icon={<ReloadOutlined />} onClick={fetchModels} loading={loading}>Refresh</Button>
      </div>
      <Table size="small" dataSource={models} rowKey="modelId" loading={loading} columns={[
        { title: 'ID', dataIndex: 'modelId', width: 100, render: (v: string) => <Text code copyable>{v?.slice(0, 8)}</Text> },
        { title: 'Type', dataIndex: 'type', width: 100,
          render: (v: number) => <Tag color={v === 1 ? 'blue' : 'purple'}>{v === 1 ? 'Regression' : 'Classification'}</Tag> },
        { title: 'Status', dataIndex: 'status', width: 100,
          render: (v: number) => <Tag color={STATUS_COLORS[v] || 'default'}>{STATUS_LABELS[v] || v}</Tag> },
        { title: 'Owner', dataIndex: 'ownerId', width: 90, render: (v: string) => <Text code>{v?.slice(0, 8)}</Text> },
        { title: 'Factors', dataIndex: 'featureSet', render: (v: string[]) => v?.length ? v.map((f: string) => <Tag key={f} color="blue">{f}</Tag>) : '-' },
        { title: '', width: 140,
          render: (_: any, record: any) => (
            <Space size={0}>
              <Button size="small" type="link" onClick={() => handlePromote(record.modelId)}>Promote</Button>
            </Space>
          ),
        },
      ]} />
    </div>
  );
};

export default ModelsPage;
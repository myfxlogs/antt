import React, { useState, useEffect, useCallback } from 'react';
import { Table, Tag, Typography, Button, Card, Form, Input, Space, message, Popconfirm, Select } from 'antd';
import { ReloadOutlined, PlusOutlined, DeleteOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { researchClient } from '@/modules/research/client/research';
import { deferEffect } from '@/pages/strategy/lib/deferEffect';

const { Text } = Typography;
const { TextArea } = Input;

const FeatureSetsPage: React.FC = () => {
  const { t } = useTranslation();
  const [form] = Form.useForm();

  const [data, setData] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [creating, setCreating] = useState(false);

  // ── Available factors for the factor_ids picker ──
  const [factors, setFactors] = useState<{ value: string; label: string }[]>([]);
  const [factorsLoading, setFactorsLoading] = useState(false);
  const fetchFactors = useCallback(async () => {
    setFactorsLoading(true);
    try {
      const r = await researchClient.factor.listFactors({ limit: 100 });
      setFactors((r.factors || []).map((f: any) => ({ value: f.factorId, label: `${f.factorId} (${f.category})` })));
    } catch { setFactors([]); }
    setFactorsLoading(false);
  }, []);
  useEffect(() => { deferEffect(fetchFactors); }, [fetchFactors]);

  const fetchData = useCallback(async () => {
    setLoading(true);
    try {
      const r = await researchClient.featureSet.listFeatureSets({ limit: 50 });
      setData(r.featureSets || []);
    } catch { setData([]); }
    setLoading(false);
  }, []);
  useEffect(() => { deferEffect(fetchData); }, [fetchData]);

  const handleCreate = async (values: any) => {
    setCreating(true);
    try {
      const factorIds = Array.isArray(values.factorIds) ? values.factorIds : (values.factorIds ? [values.factorIds] : []);
      await researchClient.featureSet.createFeatureSet({
        name: values.name,
        description: values.description || '',
        factorIds,
      });
      message.success(t('research.featureSet.createSuccess', '创建成功'));
      form.resetFields();
      fetchData();
    } catch (e: any) {
      message.error(e?.message || t('research.featureSet.createFailed', '创建失败'));
    }
    setCreating(false);
  };

  const handleDelete = async (id: string) => {
    try {
      await researchClient.featureSet.deprecateFeatureSet({ featureSetId: id });
      message.success(t('research.featureSet.deleteSuccess', '删除成功'));
      fetchData();
    } catch (e: any) {
      message.error(e?.message || t('research.featureSet.deleteFailed', '删除失败'));
    }
  };

  const statusColors: Record<string, string> = { draft: 'default', reviewed: 'gold', approved: 'green', deprecated: 'red' };

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 100, render: (v: string) => <Text code copyable>{v?.slice(0, 8)}</Text> },
    { title: t('research.featureSet.name', '名称'), dataIndex: 'name' },
    { title: t('research.featureSet.factors', '包含因子'), dataIndex: 'factorIds', render: (v: string[]) => v?.length ? v.map((f: string) => <Tag key={f} color="blue">{f}</Tag>) : '-' },
    { title: t('research.featureSet.description', '描述'), dataIndex: 'description', ellipsis: true },
    { title: t('research.featureSet.status', '状态'), dataIndex: 'status', width: 80, render: (v: string) => <Tag color={statusColors[v] || 'default'}>{v}</Tag> },
    { title: '', width: 50, render: (_: any, record: any) => (
      <Popconfirm title={t('research.featureSet.confirmDelete', '确定删除此特征集？')} onConfirm={() => handleDelete(record.id)}>
        <Button size="small" danger icon={<DeleteOutlined />} />
      </Popconfirm>
    )},
  ];

  return (
    <div>
      <Card size="small" style={{ marginBottom: 12 }}>
        <Form form={form} layout="vertical" onFinish={handleCreate}>
          <Space size="large" wrap align="start">
            <Form.Item name="name" label={t('research.featureSet.name', '名称')} rules={[{ required: true, message: t('research.featureSet.nameRequired', '请输入名称') }]}>
              <Input placeholder={t('research.featureSet.nameHint', '如：价格动量组合')} style={{ width: 200 }} />
            </Form.Item>
            <Form.Item name="factorIds" label={t('research.featureSet.factors', '选择因子')} rules={[{ required: true, message: t('research.featureSet.factorsRequired', '请选择因子') }]}>
              <Select mode="multiple" style={{ minWidth: 280 }} placeholder={t('research.featureSet.factorsHint', '选择要组合的因子')}
                options={factors} loading={factorsLoading} showSearch allowClear />
            </Form.Item>
            <Form.Item name="description" label={t('research.featureSet.description', '描述')}>
              <TextArea placeholder={t('research.featureSet.descriptionHint', '描述此特征集的用途')} style={{ width: 260 }} rows={1} />
            </Form.Item>
            <Form.Item label=" ">
              <Button type="primary" htmlType="submit" icon={<PlusOutlined />} loading={creating}>
                {t('research.featureSet.create', '创建特征集')}
              </Button>
            </Form.Item>
          </Space>
        </Form>
      </Card>

      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 12 }}>
        <Text strong>{t('research.tabs.featureSets')}</Text>
        <Button icon={<ReloadOutlined />} onClick={fetchData} loading={loading}>
          {t('research.featureSet.refresh', '刷新')}
        </Button>
      </div>
      <Table size="small" dataSource={data} rowKey="id" loading={loading} columns={columns} />
    </div>
  );
};
export default FeatureSetsPage;

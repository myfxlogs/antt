import React, { useState, useEffect, useCallback, useMemo } from 'react';
import { Table, Tag, Typography, Button, Card, Form, Input, Select, Space, message, Popconfirm, Modal, Alert } from 'antd';
import { ReloadOutlined, PlusOutlined, DeleteOutlined, EditOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { researchClient } from '@/modules/research/client/research';
import { marketApi } from '@/client/market';
import { deferEffect } from '@/pages/strategy/lib/deferEffect';

const { Text } = Typography;

type Mode = 'static' | 'rule';
const MODE_OPTIONS = [
  { value: 'static' as const, labelKey: 'research.universe.modeStatic', labelFallback: '静态' },
  { value: 'rule' as const, labelKey: 'research.universe.modeRule', labelFallback: '规则' },
];

const UniversesPage: React.FC = () => {
  const { t } = useTranslation();
  const [form] = Form.useForm();
  const [editForm] = Form.useForm();

  // ── Data ──
  const [data, setData] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [creating, setCreating] = useState(false);
  const [updating, setUpdating] = useState(false);
  const [editModalVisible, setEditModalVisible] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);

  // ── Account & Symbol ──
  const [accounts, setAccounts] = useState<any[]>([]);
  const [accLoading, setAccLoading] = useState(false);
  const [symbols, setSymbols] = useState<{ value: string; label: string }[]>([]);
  const [symLoading, setSymLoading] = useState(false);
  const [symError, setSymError] = useState<string | null>(null);

  const createAccountId = Form.useWatch('accountId', form);
  const editAccountId = Form.useWatch('accountId', editForm);
  const activeAccountId = editModalVisible ? editAccountId : createAccountId;

  // ── Helpers ──
  const isKnownAccount = useCallback(
    (id: string) => accounts.length > 0 && accounts.some((a) => a.id === id),
    [accounts],
  );

  const buildSpec = useCallback((values: any) => ({
    mode: (values.mode || 'static') as Mode,
    accountId: values.accountId || '',
    ...(values.mode !== 'rule'
      ? { symbols: values.symbols || [] }
      : { rule: values.rule || '' }),
  }), []);

  const accountOptions = useMemo(() => accounts.map((a) => ({
    value: a.id,
    label: a.alias ? `${a.alias} (${a.login})` : `${a.login} — ${a.brokerCompany}`,
  })), [accounts]);

  // ── Fetchers ──
  const fetchData = useCallback(async () => {
    setLoading(true);
    try {
      const r = await researchClient.universe.listUniverses({ limit: 50 });
      setData(r.universes || []);
    } catch { setData([]); }
    setLoading(false);
  }, []);
  useEffect(() => { deferEffect(fetchData); }, [fetchData]);

  const fetchAccounts = useCallback(async () => {
    setAccLoading(true);
    try {
      const r = await researchClient.dataset.listAccounts({});
      setAccounts(
        (r.accounts || [])
          .filter((a: any) => !a.isDisabled)
          .map((a: any) => ({
            id: a.accountId, login: a.accountNumber,
            brokerCompany: a.broker || '', alias: a.accountNumber,
          })),
      );
    } catch { setAccounts([]); }
    setAccLoading(false);
  }, []);
  useEffect(() => { deferEffect(fetchAccounts); }, [fetchAccounts]);

  const fetchSymbols = useCallback(async () => {
    if (!activeAccountId || !isKnownAccount(activeAccountId)) {
      setSymbols([]); setSymError(null); return;
    }
    setSymLoading(true); setSymError(null);
    try {
      const list = await marketApi.getSymbols(activeAccountId);
      const seen = new Set<string>();
      setSymbols(
        (list || [])
          .map((s: any) => String(s?.symbol || '').trim())
          .filter((v) => v && !seen.has(v) && (seen.add(v), true))
          .map((v) => ({ value: v, label: v })),
      );
    } catch (e: any) {
      setSymbols([]);
      setSymError(e?.message || String(e) || 'Failed to fetch symbols');
    }
    setSymLoading(false);
  }, [activeAccountId, isKnownAccount]);
  useEffect(() => { deferEffect(fetchSymbols); }, [fetchSymbols]);

  useEffect(() => { form.setFieldsValue({ symbols: undefined }); }, [createAccountId, form]);

  // ── Actions ──
  const handleCreate = async (values: any) => {
    setCreating(true);
    try {
      await researchClient.universe.createUniverse({ name: values.name, spec: buildSpec(values) });
      message.success(t('research.universe.createSuccess', '创建成功'));
      form.resetFields();
      fetchData();
    } catch (e: any) {
      message.error(e?.message || t('research.universe.createFailed', '创建失败'));
    }
    setCreating(false);
  };

  const openEdit = (record: any) => {
    setEditingId(record.id);
    const spec = record.spec || {};
    editForm.setFieldsValue({
      name: record.name,
      mode: spec.mode || 'static',
      accountId: isKnownAccount(spec.accountId) ? spec.accountId : undefined,
      symbols: spec.symbols || [],
      rule: spec.rule || '',
    });
    setEditModalVisible(true);
  };

  const handleUpdate = async (values: any) => {
    if (!editingId) return;
    setUpdating(true);
    try {
      await researchClient.universe.updateUniverse({
        universeId: editingId, name: values.name, spec: buildSpec(values),
      });
      message.success(t('research.universe.updateSuccess', '更新成功'));
      setEditModalVisible(false);
      fetchData();
    } catch (e: any) {
      message.error(e?.message || t('research.universe.updateFailed', '更新失败'));
    }
    setUpdating(false);
  };

  const handleDelete = async (id: string) => {
    try {
      await researchClient.universe.deleteUniverse({ universeId: id });
      message.success(t('research.universe.deleteSuccess', '删除成功'));
      fetchData();
    } catch (e: any) {
      message.error(e?.message || t('research.universe.deleteFailed', '删除失败'));
    }
  };

  // ── Table ──
  const columns = [
    { title: 'ID', dataIndex: 'id', width: 100, render: (v: string) => <Text code copyable>{v?.slice(0, 8)}</Text> },
    { title: t('research.universe.name', '名称'), dataIndex: 'name' },
    {
      title: t('research.universe.mode', '模式'), dataIndex: ['spec', 'mode'], width: 80,
      render: (v: string) => <Tag color={v === 'static' ? 'blue' : 'purple'}>{v}</Tag>,
    },
    {
      title: t('research.universe.symbols', '交易商品'), dataIndex: ['spec', 'symbols'],
      render: (v: string[]) => v?.length ? v.slice(0, 5).join(', ') + (v.length > 5 ? ` +${v.length - 5}` : '') : '-',
    },
    { title: t('research.universe.rule', '规则'), dataIndex: ['spec', 'rule'], render: (v: string) => v || '-' },
    {
      title: '', width: 80,
      render: (_: any, record: any) => (
        <Space size={0}>
          <Button size="small" icon={<EditOutlined />} onClick={() => openEdit(record)} />
          <Popconfirm
            title={t('research.universe.confirmDelete', '确定删除此交易商品池？')}
            onConfirm={() => handleDelete(record.id)}>
            <Button size="small" danger icon={<DeleteOutlined />} />
          </Popconfirm>
        </Space>
      ),
    },
  ];

  // ── Shared fields ──
  const renderAccountSelect = () => (
    <Select style={{ minWidth: 200, maxWidth: 260 }}
      options={accountOptions} loading={accLoading}
      showSearch allowClear
      placeholder={t('research.universe.selectAccount', '选择账号')} />
  );

  const renderSymbolSelect = (isEdit: boolean) => {
    if (symError && !isEdit) {
      return (
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, minWidth: 280 }}>
          <Alert type="error" message={symError} style={{ flex: 1, padding: '4px 12px' }} />
          <Button size="small" onClick={fetchSymbols} loading={symLoading}>Retry</Button>
        </div>
      );
    }
    return (
      <Select mode="tags" style={{ minWidth: 280, maxWidth: 440 }}
        options={symbols} disabled={!isEdit && !activeAccountId} loading={symLoading}
        placeholder={
          isEdit ? t('research.universe.editSymbols', '编辑交易商品')
            : activeAccountId ? t('research.universe.selectSymbols', '选择或输入交易商品')
            : t('research.universe.selectAccountFirstHint', '请先选择账号')
        }
        showSearch allowClear />
    );
  };

  const renderModeField = (isEdit: boolean) => (
    <Form.Item noStyle shouldUpdate={(prev, cur) => prev.mode !== cur.mode}>
      {({ getFieldValue }) =>
        getFieldValue('mode') !== 'rule' ? (
          <Form.Item name="symbols" label={t('research.universe.symbols', '交易商品')}
            rules={[{ required: true, type: 'array', min: 1, message: t('research.universe.symbolsRequired', '请选择交易商品') }]}
            help={!isEdit && !activeAccountId ? t('research.universe.selectAccountFirst', '请先选择账号') : undefined}>
            {renderSymbolSelect(isEdit)}
          </Form.Item>
        ) : (
          <Form.Item name="rule" label={t('research.universe.rule', '规则')}
            rules={[{ required: true, message: t('research.universe.ruleRequired', '请输入规则') }]}>
            <Input placeholder={t('research.universe.ruleHint', 'FX major + XAUUSD')} style={{ width: 280 }} />
          </Form.Item>
        )
      }
    </Form.Item>
  );

  // ── Render ──
  return (
    <div>
      <Card size="small" style={{ marginBottom: 12 }}>
        <Form form={form} layout="vertical" onFinish={handleCreate}>
          <Space size="large" wrap align="start">
            <Form.Item name="name" label={t('research.universe.name', '名称')}
              rules={[{ required: true, message: t('research.universe.nameRequired', '请输入名称') }]}>
              <Input placeholder={t('research.universe.namePlaceholder', '交易商品池名称')} style={{ width: 200 }} />
            </Form.Item>
            <Form.Item name="accountId" label={t('research.universe.account', '账号')}
              rules={[{ required: true, message: t('research.universe.accountRequired', '请选择交易账号') }]}
              help={accounts.length === 0 ? t('research.universe.noAccounts', '无可用账号') : undefined}>
              {renderAccountSelect()}
            </Form.Item>
            <Form.Item name="mode" label={t('research.universe.mode', '模式')} initialValue="static">
              <Select style={{ width: 120 }}
                options={MODE_OPTIONS.map((o) => ({ value: o.value, label: t(o.labelKey, o.labelFallback) }))} />
            </Form.Item>
            {renderModeField(false)}
            <Form.Item label=" ">
              <Button type="primary" htmlType="submit" icon={<PlusOutlined />}
                loading={creating} disabled={!activeAccountId}>
                {t('research.universe.create', '创建')}
              </Button>
            </Form.Item>
          </Space>
        </Form>
      </Card>

      <Modal title={t('research.universe.edit', '编辑交易商品池')}
        open={editModalVisible} onCancel={() => setEditModalVisible(false)}
        footer={null} destroyOnClose>
        <Form form={editForm} layout="vertical" onFinish={handleUpdate}>
          <Form.Item name="name" label={t('research.universe.name', '名称')} rules={[{ required: true }]}>
            <Input />
          </Form.Item>
          <Form.Item name="accountId" label={t('research.universe.account', '账号')}
            rules={[{ required: true, message: t('research.universe.accountRequired', '请选择交易账号') }]}>
            {renderAccountSelect()}
          </Form.Item>
          <Form.Item name="mode" label={t('research.universe.mode', '模式')}>
            <Select options={MODE_OPTIONS.map((o) => ({ value: o.value, label: t(o.labelKey, o.labelFallback) }))} />
          </Form.Item>
          {renderModeField(true)}
          <Form.Item>
            <Button type="primary" htmlType="submit" loading={updating}>
              {t('research.universe.save', '保存')}
            </Button>
          </Form.Item>
        </Form>
      </Modal>

      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 12 }}>
        <Text strong>{t('research.tabs.universes')}</Text>
        <Button icon={<ReloadOutlined />} onClick={fetchData} loading={loading}>
          {t('research.universe.refresh', '刷新')}
        </Button>
      </div>
      <Table size="small" dataSource={data} rowKey="id" loading={loading} columns={columns} />
    </div>
  );
};

export default UniversesPage;

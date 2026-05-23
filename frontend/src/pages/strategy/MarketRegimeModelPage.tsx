import { useCallback, useEffect, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { usePageQuery } from '@/hooks/usePageQuery';
import { usePlaybook } from '@/hooks/usePlaybook';
import { getErrorMessage } from '@/utils/error';
import {
  Alert,
  Button,
  Card,
  Collapse,
  Col,
  Descriptions,
  Input,
  Modal,
  Popconfirm,
  Row,
  Select,
  Space,
  Spin,
  Table,
  Tag,
  Typography,
  InputNumber,
  Form,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { marketRegimeApi, type MarketRegimeModel } from '@/client/marketRegime';
import { accountApi } from '@/client/account';
import { marketApi } from '@/client/market';
import { showError, showSuccess } from '@/utils/message';
import { formatDateTime } from '@/utils/date';
import MarketRegimeSubnav from '@/components/strategy/MarketRegimeSubnav';
import ErrorAlertWithRetry from '@/components/common/ErrorAlertWithRetry';
import { loadMarketRegimeWorkspaceSnapshot } from '@/utils/marketRegimeWorkspace';
import { codeAssistApi } from '@/client/codeAssist';
import { isFeatureEnabled } from '@/config/features';
import {
  DEFAULT_RULE_REGIME_MODEL_CONFIG,
  extractRuleConfigFromUnknown,
  parseJSONObjectFromAssistText,
} from '@/utils/marketRegimeRuleDefaults';

const { Text, Title, Paragraph } = Typography;

const MR_MODELS_PLAYBOOK_LS = 'anttrader.strategy.marketRegime.models.playbook.v1.dismissed';

const CONFIG_FIELD_SPECS: { key: string; step: number; min: number; max: number }[] = [
  { key: 'trend_efficiency_threshold', step: 0.01, min: 0.1, max: 0.9 },
  { key: 'trend_return_threshold', step: 0.001, min: 0.001, max: 0.1 },
  { key: 'high_volatility_threshold', step: 0.001, min: 0.005, max: 0.1 },
  { key: 'average_range_threshold', step: 0.001, min: 0.005, max: 0.1 },
  { key: 'confidence_base', step: 0.05, min: 0, max: 1 },
  { key: 'confidence_efficiency_weight', step: 0.05, min: 0, max: 1 },
  { key: 'confidence_volatility_weight', step: 0.5, min: 1, max: 20 },
  { key: 'confidence_cap', step: 0.05, min: 0.5, max: 1 },
];

function statusMeta(t: (k: string) => string, status: string): { color: string; label: string } {
  if (status === 'draft') return { color: 'default', label: t('strategy.marketRegimeModels.status.draft') };
  if (status === 'active') return { color: 'green', label: t('strategy.marketRegimeModels.status.active') };
  if (status === 'archived') return { color: 'default', label: t('strategy.marketRegimeModels.status.archived') };
  return { color: 'default', label: status };
}

export default function MarketRegimeModelPage() {
  const { t, i18n } = useTranslation();
  const playbook = usePlaybook(MR_MODELS_PLAYBOOK_LS);
  const [editOpen, setEditOpen] = useState(false);
  const [editModel, setEditModel] = useState<MarketRegimeModel | null>(null);
  const [editLoading, setEditLoading] = useState(false);
  const [detailOpen, setDetailOpen] = useState(false);
  const [detailModel, setDetailModel] = useState<MarketRegimeModel | null>(null);
  const [form] = Form.useForm();
  const [scanForm] = Form.useForm();
  const [createForm] = Form.useForm();
  const [createOpen, setCreateOpen] = useState(false);
  const [createLoading, setCreateLoading] = useState(false);
  const [aiGoal, setAiGoal] = useState('');
  const [aiDraftText, setAiDraftText] = useState('');
  const [aiGenLoading, setAiGenLoading] = useState(false);
  const selectedScanAccountId = Form.useWatch('accountId', scanForm);

  const [scanLoading, setScanLoading] = useState(false);
  const [scanResults, setScanResults] = useState<any[]>([]);

  const loadScanAccounts = useCallback(
    () =>
      accountApi.list().then((rows: any[]) =>
        (rows || [])
          .filter((a) => {
            if (a?.isDisabled || a?.is_disabled) return false;
            const st = a?.status != null ? String(a.status).toLowerCase() : '';
            if (st && st !== 'connected') return false;
            return true;
          })
          .map((a) => ({
            id: a.id,
            login: a.login,
            brokerCompany: a.brokerCompany || '',
            alias: a.alias || '',
          })),
      ),
    [],
  );
  const {
    data: scanAccounts = [],
    loading: scanAccountsLoading,
    error: scanAccountsQueryError,
    refetch: refetchScanAccounts,
  } = usePageQuery(loadScanAccounts);

  const scanAccountsError = scanAccountsQueryError
    ? getErrorMessage(scanAccountsQueryError, t('strategy.marketRegimeDetect.errors.accountsLoadDefault'))
    : !scanAccountsLoading && scanAccounts.length === 0
      ? t('strategy.marketRegimeModels.scan.noEligibleAccounts')
      : '';

  const loadScanSymbols = useCallback(() => {
    if (!selectedScanAccountId) {
      return Promise.resolve({ names: [] as string[], bizError: '' });
    }
    return marketApi.getSymbols(selectedScanAccountId).then((list) => {
      const names = list.map((s) => s.symbol).filter(Boolean);
      return {
        names,
        bizError: names.length === 0 ? t('strategy.marketRegimeDetect.biz.noSymbolsOnAccount') : '',
      };
    });
  }, [selectedScanAccountId, t]);

  const {
    data: scanSymData,
    loading: scanSymbolsLoading,
    error: scanSymbolsQueryError,
    refetch: refetchScanSymbols,
  } = usePageQuery(loadScanSymbols);
  const scanSymbols = scanSymbolsLoading ? [] : (scanSymData?.names ?? []);
  const scanSymbolsError = scanSymbolsQueryError
    ? getErrorMessage(scanSymbolsQueryError, t('strategy.marketRegimeDetect.errors.symbolsLoadDefault'))
    : (scanSymData?.bizError ?? '');

  useEffect(() => {
    scanForm.setFieldsValue({ symbol: undefined });
  }, [selectedScanAccountId, scanForm]);

  const applyWorkspaceSnapshotToScan = useCallback(() => {
    const snap = loadMarketRegimeWorkspaceSnapshot();
    if (!snap) {
      showError(t('strategy.marketRegimeModels.scan.noWorkspaceSnapshot'));
      return;
    }
    if (!scanAccounts.some((a) => a.id === snap.accountId)) {
      showError(t('strategy.marketRegimeModels.scan.workspaceSnapshotAccountIneligible'));
      return;
    }
    scanForm.setFieldsValue({
      accountId: snap.accountId,
      symbol: snap.symbol,
      timeframe: snap.timeframe || 'H1',
      topN: 10,
    });
    showSuccess(t('strategy.marketRegimeModels.scan.workspaceSnapshotApplied'));
  }, [scanAccounts, scanForm, t]);

  const scanAccountOptions = scanAccounts.map((a) => ({
    value: a.id,
    label: a.alias ? `${a.alias} (${a.login})` : `${a.login} — ${a.brokerCompany}`,
  }));

  const doScan = useCallback(async () => {
    let values: { accountId: string; symbol: string; timeframe: string; topN?: number };
    try {
      values = (await scanForm.validateFields()) as typeof values;
    } catch {
      return;
    }
    setScanLoading(true);
    try {
      const resp = await marketRegimeApi.scanThresholds({
        accountId: values.accountId,
        symbol: values.symbol,
        timeframe: values.timeframe,
        count: 120,
        topN: Number(values.topN) || 10,
      });
      setScanResults(resp.results || []);
      showSuccess(t('strategy.marketRegimeModels.scan.done', { count: String(resp.results?.length || 0) }));
    } catch (e: unknown) {
      showError(getErrorMessage(e, t('strategy.marketRegimeModels.scan.failedDefault')));
    } finally {
      setScanLoading(false);
    }
  }, [scanForm, t]);

  const adoptScanResult = useCallback(
    (row: any) => {
      form.setFieldsValue({
        trend_efficiency_threshold: row.trendEfficiencyThreshold,
        trend_return_threshold: row.trendReturnThreshold,
        high_volatility_threshold: row.highVolatilityThreshold,
        average_range_threshold: row.averageRangeThreshold,
        confidence_base: row.confidenceBase,
        confidence_efficiency_weight: row.confidenceEfficiencyWeight,
        confidence_volatility_weight: row.confidenceVolatilityWeight,
        confidence_cap: row.confidenceCap,
      });
      showSuccess(t('strategy.marketRegimeModels.scan.adoptSuccess'));
    },
    [form, t],
  );

  const loadModels = useCallback(
    () => marketRegimeApi.listModels(100, 0).then((res) => res.models),
    [],
  );
  const { data: models = [], loading, error, refetch } = usePageQuery(loadModels);

  useEffect(() => {
    const onVisibility = () => {
      if (document.visibilityState === 'visible') {
        refetch();
      }
    };
    document.addEventListener('visibilitychange', onVisibility);
    return () => document.removeEventListener('visibilitychange', onVisibility);
  }, [refetch]);

  const handleEdit = useCallback((model: MarketRegimeModel) => {
    setEditModel(model);
    form.setFieldsValue(model.configJson || {});
    setEditOpen(true);
  }, [form]);

  const handleSaveConfig = useCallback(async () => {
    if (!editModel) return;
    setEditLoading(true);
    try {
      const values = form.getFieldsValue();
      const cleanValues: Record<string, number> = {};
      for (const k of CONFIG_FIELD_SPECS.map((f) => f.key)) {
        if (values[k] !== undefined) cleanValues[k] = values[k];
      }
      await marketRegimeApi.updateModelConfig(editModel.id, cleanValues);
      showSuccess(t('strategy.marketRegimeModels.messages.saveSuccess'));
      setEditOpen(false);
      refetch();
    } catch (e: unknown) {
      showError(getErrorMessage(e, t('strategy.marketRegimeModels.messages.saveFailed')));
    } finally {
      setEditLoading(false);
    }
  }, [editModel, form, refetch, t]);

  const handleActivate = useCallback(
    async (model: MarketRegimeModel) => {
      try {
        await marketRegimeApi.activateModel(model.id);
        showSuccess(t('strategy.marketRegimeModels.messages.activateSuccess'));
        refetch();
      } catch (e: unknown) {
        showError(getErrorMessage(e, t('strategy.marketRegimeModels.messages.activateFailed')));
      }
    },
    [refetch, t],
  );

  const handleArchive = useCallback(
    async (model: MarketRegimeModel) => {
      try {
        await marketRegimeApi.archiveModel(model.id);
        showSuccess(t('strategy.marketRegimeModels.messages.archiveSuccess'));
        refetch();
      } catch (e: unknown) {
        showError(getErrorMessage(e, t('strategy.marketRegimeModels.messages.archiveFailed')));
      }
    },
    [refetch, t],
  );

  const handleRollback = useCallback(
    async (model: MarketRegimeModel) => {
      try {
        await marketRegimeApi.rollbackModel(model.id);
        showSuccess(t('strategy.marketRegimeModels.messages.rollbackSuccess'));
        refetch();
      } catch (e: unknown) {
        showError(getErrorMessage(e, t('strategy.marketRegimeModels.messages.rollbackFailed')));
      }
    },
    [refetch, t],
  );

  const openCreateModal = useCallback(() => {
    createForm.setFieldsValue({
      name: '',
      description: '',
      ...DEFAULT_RULE_REGIME_MODEL_CONFIG,
    });
    setAiGoal('');
    setAiDraftText('');
    setCreateOpen(true);
  }, [createForm]);

  const handleCreateModelSubmit = useCallback(async () => {
    let v: Record<string, unknown>;
    try {
      v = await createForm.validateFields();
    } catch {
      return;
    }
    const name = String(v.name || '').trim();
    const description = String(v.description || '').trim();
    const config: Record<string, number> = {};
    for (const f of CONFIG_FIELD_SPECS) {
      config[f.key] = Number(v[f.key]);
    }
    setCreateLoading(true);
    try {
      await marketRegimeApi.createModel(name, 'rule', config, description);
      showSuccess(t('strategy.marketRegimeModels.messages.createSuccess'));
      setCreateOpen(false);
      refetch();
    } catch (e: unknown) {
      showError(getErrorMessage(e, t('strategy.marketRegimeModels.messages.createFailed')));
    } finally {
      setCreateLoading(false);
    }
  }, [createForm, refetch, t]);

  const buildCreateConfigPayload = useCallback(() => {
    const raw = createForm.getFieldsValue();
    const out: Record<string, number> = { ...DEFAULT_RULE_REGIME_MODEL_CONFIG };
    for (const f of CONFIG_FIELD_SPECS) {
      const n = Number(raw[f.key]);
      if (Number.isFinite(n)) out[f.key] = n;
    }
    return out;
  }, [createForm]);

  const generateAiConfigDraft = useCallback(async () => {
    if (!aiGoal.trim()) {
      showError(t('strategy.marketRegimeModels.aiAssist.goalRequired'));
      return;
    }
    setAiGenLoading(true);
    try {
      const base = buildCreateConfigPayload();
      const instruction = t('strategy.marketRegimeModels.aiAssist.instruction', {
        goal: aiGoal.trim(),
        keys: CONFIG_FIELD_SPECS.map((f) => f.key).join(', '),
      });
      const r = await codeAssistApi.revise({
        code: JSON.stringify(base, null, 2),
        instruction,
        locale: (i18n.resolvedLanguage || i18n.language || '').slice(0, 8),
      });
      setAiDraftText((r.python || r.text || '').trim());
      showSuccess(t('strategy.marketRegimeModels.aiAssist.draftReady'));
    } catch (e: unknown) {
      showError(getErrorMessage(e, t('strategy.marketRegimeModels.aiAssist.draftFailed')));
    } finally {
      setAiGenLoading(false);
    }
  }, [aiGoal, buildCreateConfigPayload, i18n.language, i18n.resolvedLanguage, t]);

  const applyAiDraftToCreateForm = useCallback(() => {
    const parsed = parseJSONObjectFromAssistText(aiDraftText);
    if (!parsed) {
      showError(t('strategy.marketRegimeModels.aiAssist.parseFailed'));
      return;
    }
    const next = extractRuleConfigFromUnknown(parsed);
    if (Object.keys(next).length === 0) {
      showError(t('strategy.marketRegimeModels.aiAssist.parseFailed'));
      return;
    }
    createForm.setFieldsValue(next);
    showSuccess(t('strategy.marketRegimeModels.aiAssist.appliedToForm'));
  }, [aiDraftText, createForm, t]);

  const columns: ColumnsType<MarketRegimeModel> = useMemo(
    () => [
      {
        title: t('strategy.marketRegimeModels.columns.name'),
        dataIndex: 'name',
        width: 200,
        render: (name: string, row: MarketRegimeModel) => (
          <Space wrap>
            <Text strong>{name}</Text>
            {row.status === 'active' && <Tag color="green">{t('strategy.marketRegimeModels.tagCurrentUse')}</Tag>}
          </Space>
        ),
      },
      { title: t('strategy.marketRegimeModels.columns.version'), dataIndex: 'version', width: 120 },
      {
        title: t('strategy.marketRegimeModels.columns.type'),
        dataIndex: 'modelType',
        width: 100,
        render: (mt: string) => t(`strategy.marketRegimeModels.modelType.${mt}`, { defaultValue: mt }),
      },
      {
        title: t('strategy.marketRegimeModels.columns.status'),
        dataIndex: 'status',
        width: 80,
        render: (s: string) => {
          const m = statusMeta(t, s);
          return <Tag color={m.color}>{m.label}</Tag>;
        },
      },
      { title: t('strategy.marketRegimeModels.columns.description'), dataIndex: 'description', ellipsis: true },
      {
        title: t('strategy.marketRegimeModels.columns.createdAt'),
        dataIndex: 'createdAt',
        width: 180,
        render: (v: any) => formatDateTime(v),
      },
      {
        title: t('strategy.marketRegimeModels.columns.actions'),
        key: 'actions',
        width: 320,
        render: (_: any, row: MarketRegimeModel) => (
          <Space size="small">
            <Button size="small" onClick={() => { setDetailModel(row); setDetailOpen(true); }}>
              {t('strategy.marketRegimeModels.columns.detail')}
            </Button>
            {row.status === 'draft' && (
              <Button size="small" onClick={() => handleEdit(row)}>{t('strategy.marketRegimeModels.columns.editParams')}</Button>
            )}
            {row.status !== 'active' && (
              <Popconfirm title={t('strategy.marketRegimeModels.popconfirm.activate')} onConfirm={() => void handleActivate(row)}>
                <Button size="small" type="primary">{t('strategy.marketRegimeModels.columns.activate')}</Button>
              </Popconfirm>
            )}
            {row.status !== 'active' && row.status !== 'archived' && (
              <Popconfirm title={t('strategy.marketRegimeModels.popconfirm.archive')} onConfirm={() => void handleArchive(row)}>
                <Button size="small">{t('strategy.marketRegimeModels.columns.archive')}</Button>
              </Popconfirm>
            )}
            <Popconfirm title={t('strategy.marketRegimeModels.popconfirm.rollback')} onConfirm={() => void handleRollback(row)}>
              <Button size="small" danger>{t('strategy.marketRegimeModels.columns.rollback')}</Button>
            </Popconfirm>
          </Space>
        ),
      },
    ],
    [handleActivate, handleArchive, handleEdit, handleRollback, t],
  );

  const scanColumns = useMemo(
    () => [
      { title: t('strategy.marketRegimeModels.scan.columns.rank'), dataIndex: 'rank', width: 60, render: (_: unknown, __: unknown, i: number) => i + 1 },
      { title: t('strategy.marketRegimeModels.scan.columns.score'), dataIndex: 'score', width: 80, render: (v: number) => v.toFixed(3) },
      { title: t('strategy.marketRegimeModels.scan.columns.trendEfficiency'), dataIndex: 'trendEfficiencyThreshold', width: 90 },
      { title: t('strategy.marketRegimeModels.scan.columns.trendReturn'), dataIndex: 'trendReturnThreshold', width: 90 },
      { title: t('strategy.marketRegimeModels.scan.columns.volThreshold'), dataIndex: 'highVolatilityThreshold', width: 90 },
      { title: t('strategy.marketRegimeModels.scan.columns.rangeThreshold'), dataIndex: 'averageRangeThreshold', width: 90 },
      { title: t('strategy.marketRegimeModels.scan.columns.label'), dataIndex: 'label' },
      {
        title: t('strategy.marketRegimeModels.scan.columns.actions'),
        width: 80,
        render: (_: unknown, row: any) => (
          <Button size="small" type="link" onClick={() => adoptScanResult(row)}>
            {t('strategy.marketRegimeModels.actions.adopt')}
          </Button>
        ),
      },
    ],
    [adoptScanResult, t],
  );

  return (
    <div className="space-y-4">
      <div>
        <Title level={3}>{t('strategy.marketRegimeModels.pageTitle')}</Title>
        <Text type="secondary">{t('strategy.marketRegimeModels.pageSubtitle')}</Text>
      </div>
      <MarketRegimeSubnav />

      {playbook.open ? (
        <Alert
          type="info"
          showIcon
          closable
          message={t('strategy.marketRegimeModels.playbook.title')}
          description={t('strategy.marketRegimeModels.playbook.body')}
          onClose={() => {
            try {
              localStorage.setItem(MR_MODELS_PLAYBOOK_LS, '1');
            } catch {
              /* ignore */
            }
            playbook.dismiss();
          }}
        />
      ) : null}

      <Alert type="info" showIcon message={t('strategy.marketRegimeModels.operationalAlert')} />

      <ErrorAlertWithRetry
        className="at-responsive-alert"
        message={scanAccountsError}
        onRetry={() => refetchScanAccounts()}
        retryLabel={t('strategy.marketRegimeModels.actions.retry')}
      />
      {selectedScanAccountId && (
        <ErrorAlertWithRetry
          className="at-responsive-alert"
          message={scanSymbolsError}
          onRetry={() => refetchScanSymbols()}
          retryLabel={t('strategy.marketRegimeModels.actions.retry')}
        />
      )}

      <ErrorAlertWithRetry
        className="at-responsive-alert"
        message={error ? getErrorMessage(error, t('strategy.marketRegimeModels.errors.loadFailed')) : ''}
        onRetry={() => refetch()}
        retryLabel={t('strategy.marketRegimeModels.actions.retry')}
      />

      <Card
        title={t('strategy.marketRegimeModels.cards.modelList')}
        extra={
          <Space>
            <Button type="primary" onClick={() => openCreateModal()}>
              {t('strategy.marketRegimeModels.actions.newRuleModel')}
            </Button>
            <Button onClick={() => refetch()}>{t('strategy.marketRegimeModels.actions.refresh')}</Button>
          </Space>
        }
      >
        <Table
          columns={columns}
          dataSource={models}
          rowKey="id"
          loading={loading}
          pagination={false}
          size="middle"
        />
      </Card>

      <Card title={t('strategy.marketRegimeModels.cards.scanTitle')}>
        <Alert
          type="info"
          showIcon
          style={{ marginBottom: 12 }}
          message={t('strategy.marketRegimeModels.scan.accountFilterNote')}
        />
        <Spin spinning={scanAccountsLoading} tip={t('strategy.marketRegimeDetect.loadingAccountsTip')}>
          <Form
            form={scanForm}
            layout="vertical"
            onFinish={() => void doScan()}
            initialValues={{ timeframe: 'H1', topN: 10 }}
          >
            <Form.Item
              name="accountId"
              label={t('strategy.marketRegimeDetect.form.account')}
              rules={[{ required: true, message: t('strategy.marketRegimeDetect.form.ruleSelectAccount') }]}
              validateStatus={scanAccountsError ? 'error' : undefined}
              help={
                scanAccountsError ? (
                  <span className="at-form-help-wrap">{scanAccountsError}</span>
                ) : undefined
              }
            >
              <Select
                style={{ maxWidth: 400 }}
                placeholder={t('strategy.marketRegimeDetect.form.placeholderAccount')}
                options={scanAccountOptions}
                showSearch
                filterOption={(input, option) => (option?.label ?? '').toLowerCase().includes(input.toLowerCase())}
                disabled={scanAccountsLoading || scanAccounts.length === 0}
                allowClear
              />
            </Form.Item>
            <Space size="large" wrap>
              <Form.Item
                name="symbol"
                label={t('strategy.marketRegimeDetect.form.symbol')}
                rules={[{ required: true, message: t('strategy.marketRegimeDetect.form.ruleSelectSymbol') }]}
                validateStatus={scanSymbolsError ? 'error' : undefined}
                help={
                  scanSymbolsError ? (
                    <span className="at-form-help-wrap">{scanSymbolsError}</span>
                  ) : undefined
                }
              >
                <Select
                  style={{ width: 200 }}
                  placeholder={t('strategy.marketRegimeDetect.form.placeholderSymbol')}
                  options={scanSymbols.map((s) => ({ value: s, label: s }))}
                  showSearch
                  filterOption={(input, option) => (option?.label ?? '').toLowerCase().includes(input.toLowerCase())}
                  disabled={!selectedScanAccountId || scanSymbolsLoading || scanSymbols.length === 0}
                  loading={scanSymbolsLoading}
                  allowClear
                />
              </Form.Item>
              <Form.Item name="timeframe" label={t('strategy.marketRegimeDetect.form.timeframe')}>
                <Select
                  style={{ width: 140 }}
                  options={['M1', 'M5', 'M15', 'M30', 'H1', 'H4', 'D1'].map((v) => ({ value: v, label: v }))}
                />
              </Form.Item>
              <Form.Item name="topN" label={t('strategy.marketRegimeModels.scan.labels.topN')}>
                <InputNumber min={1} max={50} style={{ width: 100 }} />
              </Form.Item>
            </Space>
            <Form.Item>
              <Space wrap>
                <Button type="primary" htmlType="submit" loading={scanLoading} disabled={scanAccounts.length === 0}>
                  {t('strategy.marketRegimeModels.actions.startScan')}
                </Button>
                <Button onClick={() => applyWorkspaceSnapshotToScan()} disabled={scanAccounts.length === 0}>
                  {t('strategy.marketRegimeModels.scan.applyWorkspaceSnapshot')}
                </Button>
              </Space>
            </Form.Item>
            <Paragraph type="secondary" style={{ marginBottom: 0 }}>
              {t('strategy.marketRegimeModels.scan.applyWorkspaceSnapshotHint')}
            </Paragraph>
          </Form>
        </Spin>
        {scanResults.length > 0 && (
          <Table
            style={{ marginTop: 12 }}
            dataSource={scanResults}
            rowKey={(_, i) => String(i)}
            size="small"
            pagination={false}
            columns={scanColumns}
          />
        )}
      </Card>

      <Modal
        title={t('strategy.marketRegimeModels.modal.createTitle')}
        open={createOpen}
        onOk={() => void handleCreateModelSubmit()}
        onCancel={() => setCreateOpen(false)}
        confirmLoading={createLoading}
        width={720}
        destroyOnClose
      >
        <Form form={createForm} layout="vertical">
          <Row gutter={[12, 0]}>
            <Col xs={24} md={12}>
              <Form.Item name="name" label={t('strategy.marketRegimeModels.create.name')} rules={[{ required: true }]}>
                <Input maxLength={120} showCount />
              </Form.Item>
            </Col>
            <Col xs={24} md={12}>
              <Form.Item name="description" label={t('strategy.marketRegimeModels.create.description')}>
                <Input.TextArea rows={2} maxLength={500} showCount />
              </Form.Item>
            </Col>
          </Row>
          <Paragraph type="secondary" style={{ marginBottom: 8 }}>
            {t('strategy.marketRegimeModels.create.ruleParamsIntro')}
          </Paragraph>
          <Row gutter={[12, 4]}>
            {CONFIG_FIELD_SPECS.map((f) => (
              <Col xs={24} sm={12} lg={6} key={f.key}>
                <Form.Item
                  name={f.key}
                  label={t(`strategy.marketRegimeModels.configFields.${f.key}`)}
                  rules={[{ required: true }]}
                >
                  <InputNumber style={{ width: '100%' }} step={f.step} min={f.min} max={f.max} />
                </Form.Item>
              </Col>
            ))}
          </Row>
          {isFeatureEnabled('ai') ? (
            <Collapse
              style={{ marginTop: 8 }}
              items={[
                {
                  key: 'ai',
                  label: t('strategy.marketRegimeModels.aiAssist.panelTitle'),
                  children: (
                    <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
                      <Paragraph type="secondary" style={{ marginBottom: 0 }}>
                        {t('strategy.marketRegimeModels.aiAssist.panelIntro')}
                      </Paragraph>
                      <Input.TextArea
                        rows={3}
                        value={aiGoal}
                        onChange={(e) => setAiGoal(e.target.value)}
                        placeholder={t('strategy.marketRegimeModels.aiAssist.goalPlaceholder')}
                      />
                      <Space wrap>
                        <Button type="primary" ghost loading={aiGenLoading} onClick={() => void generateAiConfigDraft()}>
                          {t('strategy.marketRegimeModels.aiAssist.generateDraft')}
                        </Button>
                        <Button onClick={() => applyAiDraftToCreateForm()} disabled={!aiDraftText.trim()}>
                          {t('strategy.marketRegimeModels.aiAssist.applyDraft')}
                        </Button>
                      </Space>
                      <Input.TextArea
                        rows={8}
                        value={aiDraftText}
                        onChange={(e) => setAiDraftText(e.target.value)}
                        placeholder={t('strategy.marketRegimeModels.aiAssist.draftPlaceholder')}
                      />
                    </div>
                  ),
                },
              ]}
            />
          ) : (
            <Alert type="info" showIcon style={{ marginTop: 12 }} message={t('strategy.marketRegimeModels.aiAssist.featureDisabled')} />
          )}
        </Form>
      </Modal>

      <Modal
        title={t('strategy.marketRegimeModels.modal.editTitle', { name: editModel?.name || '' })}
        open={editOpen}
        onOk={() => void handleSaveConfig()}
        onCancel={() => setEditOpen(false)}
        confirmLoading={editLoading}
        width={720}
      >
        <Form form={form} layout="vertical">
          <Row gutter={[12, 4]}>
            {CONFIG_FIELD_SPECS.map((f) => (
              <Col xs={24} sm={12} lg={6} key={f.key}>
                <Form.Item name={f.key} label={t(`strategy.marketRegimeModels.configFields.${f.key}`)}>
                  <InputNumber style={{ width: '100%' }} step={f.step} min={f.min} max={f.max} />
                </Form.Item>
              </Col>
            ))}
          </Row>
        </Form>
      </Modal>

      <Modal
        title={t('strategy.marketRegimeModels.modal.detailTitle', { name: detailModel?.name || '' })}
        open={detailOpen}
        onCancel={() => setDetailOpen(false)}
        footer={<Button onClick={() => setDetailOpen(false)}>{t('strategy.marketRegimeModels.actions.close')}</Button>}
        width={700}
      >
        {detailModel && (
          <Descriptions bordered size="small" column={2}>
            <Descriptions.Item label={t('strategy.marketRegimeModels.detailLabels.id')}>{detailModel.id}</Descriptions.Item>
            <Descriptions.Item label={t('strategy.marketRegimeModels.detailLabels.name')}>{detailModel.name}</Descriptions.Item>
            <Descriptions.Item label={t('strategy.marketRegimeModels.detailLabels.version')}>{detailModel.version}</Descriptions.Item>
            <Descriptions.Item label={t('strategy.marketRegimeModels.detailLabels.type')}>
              {t(`strategy.marketRegimeModels.modelType.${detailModel.modelType}`, { defaultValue: detailModel.modelType })}
            </Descriptions.Item>
            <Descriptions.Item label={t('strategy.marketRegimeModels.detailLabels.status')}>
              <Tag color={statusMeta(t, detailModel.status).color}>{statusMeta(t, detailModel.status).label}</Tag>
            </Descriptions.Item>
            <Descriptions.Item label={t('strategy.marketRegimeModels.detailLabels.description')} span={2}>
              {detailModel.description || '-'}
            </Descriptions.Item>
            <Descriptions.Item label={t('strategy.marketRegimeModels.detailLabels.config')} span={2}>
              <Text code>{JSON.stringify(detailModel.configJson)}</Text>
            </Descriptions.Item>
            <Descriptions.Item label={t('strategy.marketRegimeModels.detailLabels.createdAt')}>{formatDateTime(detailModel.createdAt)}</Descriptions.Item>
            <Descriptions.Item label={t('strategy.marketRegimeModels.detailLabels.updatedAt')}>{formatDateTime(detailModel.updatedAt)}</Descriptions.Item>
            {detailModel.activatedAt && (
              <Descriptions.Item label={t('strategy.marketRegimeModels.detailLabels.activatedAt')}>{formatDateTime(detailModel.activatedAt)}</Descriptions.Item>
            )}
          </Descriptions>
        )}
      </Modal>
    </div>
  );
}

import { useCallback, useEffect, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';

import {
  Alert,
  Button,
  Card,
  Col,
  Form,
  Input,
  InputNumber,
  Row,
  Select,
  Space,
  Spin,
  Table,
  Tag,
  Typography,
} from 'antd';
import { usePageQuery } from '@/hooks/usePageQuery';
import { getErrorMessage } from '@/utils/error';
import { showError, showSuccess } from '@/utils/message';
import { formatDateTime } from '@/utils/date';
import MarketRegimeSubnav from '@/components/strategy/MarketRegimeSubnav';
import { indicatorComposerApi, type IndicatorPackage } from '@/client/indicatorComposer';
import { accountApi } from '@/client/account';
import { marketApi } from '@/client/market';

const { Text, Title } = Typography;

const COMPOSER_PLAYBOOK_LS = 'anttrader.strategy.indicatorComposer.playbook.v1.dismissed';

const EXAMPLE_DSL = {
  version: 'v1',
  outputs: {
    rsi_divergence: {
      op: 'sub',
      left: { op: 'indicator', name: 'rsi', params: { period: 14 } },
      right: { op: 'indicator', name: 'rsi', params: { period: 7 } },
    },
    norm_atr: {
      op: 'div',
      left: { op: 'indicator', name: 'atr', params: { period: 14 } },
      right: { op: 'price', field: 'close' },
    },
    trend_strength: {
      op: 'mul',
      left: { op: 'indicator', name: 'adx' },
      right: { op: 'indicator', name: 'ma_trend_20' },
    },
    custom_momentum: {
      op: 'expr',
      formula: 'rsi - 50',
    },
    macd_custom: {
      op: 'sub',
      left: { op: 'indicator', name: 'macd_line' },
      right: { op: 'indicator', name: 'macd_signal' },
    },
  },
};

function formatJSON(obj: unknown): string {
  try {
    return JSON.stringify(obj, null, 2);
  } catch {
    return '{}';
  }
}

function parseJSONSafe(text: string): Record<string, unknown> | null {
  try {
    const o = JSON.parse(text);
    return o && typeof o === 'object' && !Array.isArray(o) ? (o as Record<string, unknown>) : null;
  } catch {
    return null;
  }
}

export default function IndicatorComposerPage() {
  const { t } = useTranslation();

  const [playbookOpen, setPlaybookOpen] = useState(() => {
    if (typeof window === 'undefined') return true;
    try { return !localStorage.getItem(COMPOSER_PLAYBOOK_LS); } catch { return true; }
  });
  const [dslText, setDslText] = useState(formatJSON(EXAMPLE_DSL));
  const [validateLoading, setValidateLoading] = useState(false);
  const [validationResult, setValidationResult] = useState<{ valid: boolean; errors: string[] } | null>(null);
  const [createOpen, setCreateOpen] = useState(false);
  const [createName, setCreateName] = useState('');
  const [createDesc, setCreateDesc] = useState('');
  const [createVisibility, setCreateVisibility] = useState<string>('private');
  const [createLoading, setCreateLoading] = useState(false);
  const [evalForm] = Form.useForm();
  const [evalLoading, setEvalLoading] = useState(false);
  const [evalResult, setEvalResult] = useState<Record<string, number> | null>(null);
  const _selectedPackageId = Form.useWatch('packageId', evalForm);
  const selectedEvalAccountId = Form.useWatch('accountId', evalForm);

  // Load packages for evaluation dropdown
  const loadPackages = useCallback(() => indicatorComposerApi.listPackages(100, 0, false).then((res) => res.packages as IndicatorPackage[]), []);
  const { data: packages = [], loading: packagesLoading, refetch: refetchPackages } = usePageQuery(loadPackages);

  // Eval: accounts
  const loadAccounts = useCallback(
    () => accountApi.list().then((rows: any[]) =>
      (rows || [])
        .filter((a: any) => {
          if (a?.isDisabled || a?.is_disabled) return false;
          const st = a?.status != null ? String(a.status).toLowerCase() : '';
          if (st && st !== 'connected') return false;
          return true;
        })
        .map((a: any) => ({ id: a.id, login: a.login, alias: a.alias || '', brokerCompany: a.brokerCompany || '' })),
    ),
    [],
  );
  const { data: evalAccounts = [], loading: evalAccountsLoading } = usePageQuery(loadAccounts);

  // Eval: symbols
  const loadEvalSymbols = useCallback(() => {
    if (!selectedEvalAccountId) return Promise.resolve({ names: [] as string[] });
    return marketApi.getSymbols(selectedEvalAccountId).then((list: any[]) => ({
      names: list.map((s: any) => s.symbol).filter(Boolean),
    }));
  }, [selectedEvalAccountId]);
  const { data: symData, loading: symLoading } = usePageQuery(loadEvalSymbols);
  const evalSymbols = symLoading ? [] : (symData?.names ?? []);

  useEffect(() => { evalForm.setFieldsValue({ symbol: undefined }); }, [selectedEvalAccountId, evalForm]);

  const handleValidate = useCallback(async () => {
    const parsed = parseJSONSafe(dslText);
    if (!parsed) { showError(t('indicatorComposer.errors.invalidJSON')); return; }
    setValidateLoading(true);
    setValidationResult(null);
    try {
      const resp = await indicatorComposerApi.validateDSL(parsed);
      setValidationResult({ valid: resp.valid, errors: (resp.errors || []).map((e) => `${e.path}: ${e.message}`) });
    } catch (e: unknown) {
      showError(getErrorMessage(e, t('indicatorComposer.errors.validateFailed')));
    } finally { setValidateLoading(false); }
  }, [dslText, t]);

  const handleCreate = useCallback(async () => {
    const parsed = parseJSONSafe(dslText);
    if (!parsed) { showError(t('indicatorComposer.errors.invalidJSON')); return; }
    if (!createName.trim()) { showError(t('indicatorComposer.errors.nameRequired')); return; }
    setCreateLoading(true);
    try {
      await indicatorComposerApi.createPackage(createName.trim(), parsed, createDesc.trim(), createVisibility);
      showSuccess(t('indicatorComposer.messages.createSuccess'));
      setCreateOpen(false);
      setCreateName('');
      setCreateDesc('');
      refetchPackages();
    } catch (e: unknown) {
      showError(getErrorMessage(e, t('indicatorComposer.messages.createFailed')));
    } finally { setCreateLoading(false); }
  }, [dslText, createName, createDesc, createVisibility, refetchPackages, t]);

  const handleEvaluate = useCallback(async () => {
    let values: { packageId: string; accountId: string; symbol: string; timeframe: string; count: number };
    try { values = await evalForm.validateFields(); } catch { return; }
    setEvalLoading(true);
    setEvalResult(null);
    try {
      const resp = await indicatorComposerApi.evaluate({
        packageId: values.packageId,
        accountId: values.accountId,
        symbol: values.symbol,
        timeframe: values.timeframe,
        count: values.count,
      });
      setEvalResult(resp.features || {});
      showSuccess(t('indicatorComposer.messages.evalSuccess'));
    } catch (e: unknown) {
      showError(getErrorMessage(e, t('indicatorComposer.messages.evalFailed')));
    } finally { setEvalLoading(false); }
  }, [evalForm, t]);

  const loadTemplate = useCallback(() => { setDslText(formatJSON(EXAMPLE_DSL)); }, []);

  const evalColumns = useMemo(() => [
    { title: t('indicatorComposer.eval.columns.key'), dataIndex: 'key', width: 200, render: (v: string) => <Tag color="green">{v}</Tag> },
    { title: t('indicatorComposer.eval.columns.value'), dataIndex: 'value', render: (v: number) => <Text code>{Number.isFinite(v) ? v.toFixed(6) : String(v)}</Text> },
  ], [t]);

  return (
    <div className="space-y-4">
      <div>
        <Title level={3}>{t('indicatorComposer.pageTitle')}</Title>
        <Text type="secondary">{t('indicatorComposer.pageSubtitle')}</Text>
      </div>
      <MarketRegimeSubnav />

      {playbookOpen ? (
        <Alert type="info" showIcon closable message={t('indicatorComposer.playbook.title')} description={t('indicatorComposer.playbook.body')}
          onClose={() => { try { localStorage.setItem(COMPOSER_PLAYBOOK_LS, '1'); } catch {} setPlaybookOpen(false); }} />
      ) : null}

      <Card
        title={t('indicatorComposer.cards.editor')}
        extra={
          <Space>
            <Button onClick={loadTemplate}>{t('indicatorComposer.actions.loadExample')}</Button>
            <Button type="primary" ghost loading={validateLoading} onClick={() => void handleValidate()}>
              {t('indicatorComposer.actions.validate')}
            </Button>
            <Button type="primary" onClick={() => setCreateOpen(true)} disabled={!dslText.trim()}>
              {t('indicatorComposer.actions.create')}
            </Button>
          </Space>
        }
      >
        <Alert type="info" showIcon style={{ marginBottom: 12 }} message={t('indicatorComposer.editor.help')} />
        <Input.TextArea
          value={dslText}
          onChange={(e) => { setDslText(e.target.value); setValidationResult(null); }}
          rows={18}
          style={{ fontFamily: 'monospace', fontSize: 13 }}
          placeholder={formatJSON(EXAMPLE_DSL)}
        />
        {validationResult && (
          <Alert
            type={validationResult.valid ? 'success' : 'error'}
            showIcon
            style={{ marginTop: 12 }}
            message={validationResult.valid ? t('indicatorComposer.validate.valid') : t('indicatorComposer.validate.invalid')}
            description={validationResult.errors.length > 0 ? (
              <ul style={{ margin: 0, paddingLeft: 18 }}>{validationResult.errors.map((e, i) => <li key={i}>{e}</li>)}</ul>
            ) : undefined}
          />
        )}
      </Card>

      <Card
        title={t('indicatorComposer.cards.testRun')}
        extra={<Button onClick={() => refetchPackages()}>{t('indicatorComposer.actions.refresh')}</Button>}
      >
        <Spin spinning={packagesLoading}>
          <Form form={evalForm} layout="vertical" initialValues={{ timeframe: 'H1', count: 120 }} onFinish={() => void handleEvaluate()}>
            <Row gutter={[12, 8]}>
              <Col xs={24} sm={12} lg={6}>
                <Form.Item name="packageId" label={t('indicatorComposer.eval.form.package')} rules={[{ required: true }]}>
                  <Select
                    placeholder={t('indicatorComposer.eval.form.packagePlaceholder')}
                    options={packages.map((pkg) => ({ value: pkg.id, label: `${pkg.name} · ${pkg.version}` }))}
                    showSearch filterOption={(input, option) => (option?.label ?? '').toLowerCase().includes(input.toLowerCase())}
                    disabled={packages.length === 0}
                  />
                </Form.Item>
              </Col>
              <Col xs={24} sm={12} lg={6}>
                <Form.Item name="accountId" label={t('indicatorComposer.eval.form.account')} rules={[{ required: true }]}>
                  <Select
                    loading={evalAccountsLoading}
                    showSearch
                    filterOption={(input, option) => (option?.label ?? '').toLowerCase().includes(input.toLowerCase())}
                    options={evalAccounts.map((a: any) => ({ value: a.id, label: a.alias ? `${a.alias} (${a.login})` : `${a.login} — ${a.brokerCompany}` }))}
                    disabled={evalAccounts.length === 0}
                  />
                </Form.Item>
              </Col>
              <Col xs={12} sm={8} lg={4}>
                <Form.Item name="symbol" label={t('indicatorComposer.eval.form.symbol')} rules={[{ required: true }]}>
                  <Select
                    showSearch
                    filterOption={(input, option) => (option?.label ?? '').toLowerCase().includes(input.toLowerCase())}
                    options={evalSymbols.map((s: string) => ({ value: s, label: s }))}
                    disabled={!selectedEvalAccountId}
                  />
                </Form.Item>
              </Col>
              <Col xs={12} sm={8} lg={4}>
                <Form.Item name="timeframe" label={t('indicatorComposer.eval.form.timeframe')}>
                  <Select options={['M1', 'M5', 'M15', 'M30', 'H1', 'H4', 'D1'].map((v) => ({ value: v, label: v }))} />
                </Form.Item>
              </Col>
              <Col xs={12} sm={8} lg={4}>
                <Form.Item name="count" label={t('indicatorComposer.eval.form.count')}>
                  <InputNumber min={20} max={500} />
                </Form.Item>
              </Col>
            </Row>
            <Button type="primary" htmlType="submit" loading={evalLoading}>
              {t('indicatorComposer.eval.actions.run')}
            </Button>
          </Form>
        </Spin>
        {evalResult && Object.keys(evalResult).length > 0 && (
          <Table
            style={{ marginTop: 12 }}
            dataSource={Object.entries(evalResult).map(([key, value]) => ({ key, value }))}
            columns={evalColumns}
            rowKey="key"
            size="small"
            pagination={false}
          />
        )}
      </Card>

      {createOpen && (
        <Card title={t('indicatorComposer.create.title')} style={{ marginTop: 16 }}>
          <Space direction="vertical" style={{ width: '100%' }}>
            <Input placeholder={t('indicatorComposer.create.namePlaceholder')} value={createName} onChange={(e) => setCreateName(e.target.value)} maxLength={120} />
            <Input.TextArea placeholder={t('indicatorComposer.create.descPlaceholder')} value={createDesc} onChange={(e) => setCreateDesc(e.target.value)} rows={2} maxLength={500} />
            <Select value={createVisibility} onChange={setCreateVisibility}
              options={[
                { value: 'private', label: t('indicatorComposer.create.visibilityPrivate') },
                { value: 'public', label: t('indicatorComposer.create.visibilityPublic') },
              ]}
            />
            <Space>
              <Button type="primary" loading={createLoading} onClick={() => void handleCreate()}>{t('indicatorComposer.create.submit')}</Button>
              <Button onClick={() => setCreateOpen(false)}>{t('indicatorComposer.create.cancel')}</Button>
            </Space>
          </Space>
        </Card>
      )}

      {packages.length > 0 && (
        <Card title={t('indicatorComposer.cards.myPackages')} size="small">
          <Table
            dataSource={packages}
            rowKey="id"
            columns={[
              { title: t('indicatorComposer.table.name'), dataIndex: 'name', width: 180 },
              { title: t('indicatorComposer.table.version'), dataIndex: 'version', width: 140 },
              { title: t('indicatorComposer.table.outputs'), dataIndex: 'outputKeys', render: (keys: string[]) => keys.map((k) => <Tag key={k} color="blue">{k}</Tag>) },
              { title: t('indicatorComposer.table.status'), dataIndex: 'status', width: 90, render: (s: string) => <Tag color={s === 'active' ? 'green' : s === 'archived' ? 'default' : 'orange'}>{s}</Tag> },
              { title: t('indicatorComposer.table.visibility'), dataIndex: 'visibility', width: 90 },
              { title: t('indicatorComposer.table.createdAt'), dataIndex: 'createdAt', width: 160, render: (v: any) => formatDateTime(v) },
            ]}
            size="small" pagination={false}
          />
        </Card>
      )}
    </div>
  );
}

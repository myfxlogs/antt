import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Alert, Button, Card, Col, Form, Input, List, Row, Select, Space, Switch, Table, Tag, Typography } from 'antd';
import { SearchOutlined, LoadingOutlined } from '@ant-design/icons';
import { marketRegimeApi, type MarketRegime, type MarketRegimeModel } from '@/client/marketRegime';
import { accountApi } from '@/client/account';
import { marketApi } from '@/client/market';
import { showError, showSuccess } from '@/utils/message';
import { usePageQuery } from '@/hooks/usePageQuery';
import { usePlaybook } from '@/hooks/usePlaybook';
import { getErrorMessage } from '@/utils/error';
import MarketRegimeSubnav from '@/components/strategy/MarketRegimeSubnav';
import ErrorAlertWithRetry from '@/components/common/ErrorAlertWithRetry';
import { usePrefillRegimeModelField } from '@/hooks/usePrefillRegimeModelField';
import { saveMarketRegimeWorkspaceSnapshot } from '@/utils/marketRegimeWorkspace';
import { classifyMarketRegimeDetectFailure, formatConnectLikeError } from '@/utils/marketRegimeDetectUi';

const { Text, Title, Paragraph } = Typography;

type SuggestedIndicator = {
  key: string;
  name: string;
  description: string;
  reason: string;
};

const MR_INDICATORS_PLAYBOOK_LS = 'anttrader.strategy.marketRegime.indicators.playbook.v1.dismissed';

const INDICATOR_KEYS = [
  'adx',
  'atr',
  'atr_percent',
  'rsi',
  'bollinger_bandwidth',
  'bollinger_percent_b',
  'macd_line',
  'macd_signal',
  'macd_histogram',
  'cci',
  'obv_trend',
  'ma_trend_5',
  'ma_trend_10',
  'ma_trend_20',
  'keltner_width',
  'support_proximity',
  'resistance_proximity',
  'pivot_count',
  'volume_ratio',
] as const;

const TYPEWRITER_SPEED = 35; // ms per character
const INDICATOR_STAGGER = 250; // ms delay between each indicator appearing

function useTypewriter(target: string, enabled: boolean) {
  const [displayed, setDisplayed] = useState('');
  const indexRef = useRef(0);
  const timeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const targetRef = useRef(target);

  /* eslint-disable react-hooks/set-state-in-effect -- reset displayed text when target/enabled changes before (re)starting the animation */
  useEffect(() => {
    targetRef.current = target;
    if (timeoutRef.current) {
      clearTimeout(timeoutRef.current);
      timeoutRef.current = null;
    }
    if (!enabled || !target) {
      setDisplayed('');
      indexRef.current = 0;
      return;
    }
    // Reset on target change
    setDisplayed('');
    indexRef.current = 0;

    const step = () => {
      const currentTarget = targetRef.current;
      if (indexRef.current >= currentTarget.length) {
        return;
      }
      indexRef.current++;
      setDisplayed(currentTarget.slice(0, indexRef.current));
      if (indexRef.current < currentTarget.length) {
        timeoutRef.current = setTimeout(step, TYPEWRITER_SPEED);
      }
    };
    timeoutRef.current = setTimeout(step, TYPEWRITER_SPEED);

    return () => {
      if (timeoutRef.current) {
        clearTimeout(timeoutRef.current);
        timeoutRef.current = null;
      }
    };
  }, [target, enabled]);
  /* eslint-enable react-hooks/set-state-in-effect */

  return displayed;
}

function useStaggeredList<T>(items: T[], enabled: boolean): T[] {
  const [visible, setVisible] = useState<T[]>([]);
  const timeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    if (timeoutRef.current) {
      clearTimeout(timeoutRef.current);
      timeoutRef.current = null;
    }
    let cancelled = false;
    void Promise.resolve().then(() => {
      if (cancelled) return;
      if (!enabled || items.length === 0) {
        setVisible(enabled ? [] : items);
        return;
      }
      setVisible([]);
      let idx = 0;
      const step = () => {
        idx++;
        if (idx > items.length) {
          return;
        }
        setVisible(items.slice(0, idx));
        if (idx < items.length) {
          timeoutRef.current = setTimeout(step, INDICATOR_STAGGER);
        }
      };
      timeoutRef.current = setTimeout(step, INDICATOR_STAGGER);
    });
    return () => {
      cancelled = true;
      if (timeoutRef.current) {
        clearTimeout(timeoutRef.current);
        timeoutRef.current = null;
      }
    };
  }, [items, enabled]);

  // When not animating, return all items
  if (!enabled) return items;
  return visible;
}

export default function MarketRegimeIndicatorPage() {
  const { t } = useTranslation();
  const playbook = usePlaybook(MR_INDICATORS_PLAYBOOK_LS);
  const [form] = Form.useForm();
  const [query, setQuery] = useState('');
  const [suggestLoading, setSuggestLoading] = useState(false);
  const [rawIndicators, setRawIndicators] = useState<SuggestedIndicator[]>([]);
  const [rawSummary, setRawSummary] = useState('');
  const [streaming, setStreaming] = useState(false);
  const [enabled, setEnabled] = useState<Set<string>>(new Set(['adx', 'atr', 'rsi', 'bollinger_bandwidth', 'ma_trend_20']));
  const [detectLoading, setDetectLoading] = useState(false);
  const [featureValues, setFeatureValues] = useState<Record<string, number> | null>(null);
  const [featureTime, setFeatureTime] = useState<string | null>(null);

  // Typewriter hooks
  const displayedSummary = useTypewriter(rawSummary, streaming);
  const displayedIndicators = useStaggeredList(rawIndicators, streaming);

  const selectedAccountId = Form.useWatch('accountId', form);

  const loadAccounts = useCallback(
    () =>
      accountApi.list().then((rows: any[]) =>
        (rows || [])
          .filter((a: any) => !a.isDisabled)
          .map((a: any) => ({
            id: a.id,
            login: a.login,
            brokerCompany: a.brokerCompany || '',
            alias: a.alias || '',
            isDisabled: Boolean(a.isDisabled),
          })),
      ),
    [],
  );
  const {
    data: accounts = [],
    loading: accountsLoading,
    error: accountsQueryError,
    refetch: refetchAccounts,
  } = usePageQuery(loadAccounts);

  const loadRegimeModels = useCallback(
    () => marketRegimeApi.listModels(100, 0).then((res) => res.models as MarketRegimeModel[]),
    [],
  );
  const { data: regimeModels = [], loading: regimeModelsLoading } = usePageQuery(loadRegimeModels);
  const accountsError = useMemo(() => {
    if (accountsQueryError) {
      return getErrorMessage(accountsQueryError, t('strategy.marketRegimeIndicators.errors.accountsLoadDefault'));
    }
    if (!accountsLoading && accounts.length === 0) {
      return t('strategy.marketRegimeIndicators.errors.noAccountsAvailable');
    }
    return '';
  }, [accountsQueryError, accountsLoading, accounts.length, t]);

  const loadSymbols = useCallback(() => {
    if (!selectedAccountId) {
      return Promise.resolve({ names: [] as string[], bizError: '' });
    }
    return marketApi.getSymbols(selectedAccountId).then((list: any[]) => {
      const names = list.map((s: any) => s.symbol).filter(Boolean);
      return {
        names,
        bizError: names.length === 0 ? t('strategy.marketRegimeIndicators.biz.noSymbolsOnAccount') : '',
      };
    });
  }, [selectedAccountId, t]);

  const {
    data: symData,
    loading: symbolsLoading,
    error: symbolsQueryError,
    refetch: refetchSymbols,
  } = usePageQuery(loadSymbols);
  const symbols = symbolsLoading ? [] : (symData?.names ?? []);
  const symbolsError = useMemo(() => {
    if (symbolsQueryError) {
      return getErrorMessage(symbolsQueryError, t('strategy.marketRegimeIndicators.errors.symbolsLoadDefault'));
    }
    return symData?.bizError ?? '';
  }, [symbolsQueryError, symData?.bizError, t]);

  useEffect(() => {
    form.setFieldsValue({ symbol: undefined });
  }, [selectedAccountId, form]);

  usePrefillRegimeModelField(form, 'modelId', regimeModels);

  const toggleIndicator = useCallback((key: string, checked: boolean) => {
    setEnabled(prev => {
      const next = new Set(prev);
      if (checked) next.add(key);
      else next.delete(key);
      return next;
    });
  }, []);

  const handleDescribe = useCallback(async () => {
    if (!query.trim()) return;
    setStreaming(false);
    setRawSummary('');
    setRawIndicators([]);
    setSuggestLoading(true);
    try {
      const resp = await marketRegimeApi.describeFeatures(query.trim());
      const newIndicators = resp.indicators || [];
      const newSummary = resp.summary || '';
      setRawIndicators(newIndicators);
      setRawSummary(newSummary);
      setSuggestLoading(false);
      setStreaming(true);
    } catch {
      showError(t('strategy.marketRegimeIndicators.messages.suggestFailed'));
      setSuggestLoading(false);
    }
  }, [query, t]);

  const handleDetect = useCallback(
    async (values: { accountId: string; symbol: string; timeframe: string; count: number; modelId: string }) => {
    setDetectLoading(true);
    setFeatureValues(null);
    setFeatureTime(null);
    try {
      const row: MarketRegime = await marketRegimeApi.detect({
        accountId: values.accountId,
        symbol: values.symbol,
        timeframe: values.timeframe,
        count: values.count,
        modelId: String(values.modelId || '').trim(),
      });
      saveMarketRegimeWorkspaceSnapshot({
        accountId: values.accountId,
        symbol: values.symbol,
        timeframe: values.timeframe,
        count: values.count,
        regimeId: row.id,
        regime: row.regime,
        confidence: row.confidence,
        modelId: row.modelId,
        modelVersion: row.modelVersion,
      });
      if (row.features) {
        const fv: Record<string, number> = {};
        for (const [key, val] of Object.entries(row.features)) {
          if (typeof val === 'number') fv[key] = val;
        }
        setFeatureValues(fv);
        setFeatureTime(new Date().toLocaleTimeString());
      }
      showSuccess(t('strategy.marketRegimeIndicators.messages.detectSuccess'));
    } catch (err: unknown) {
      const combined = formatConnectLikeError(err);
      if (classifyMarketRegimeDetectFailure(combined) === 'klines') {
        showError(t('strategy.marketRegimeIndicators.messages.klinesInsufficient'));
      } else {
        showError(t('strategy.marketRegimeIndicators.messages.detectFailed'));
      }
    } finally {
      setDetectLoading(false);
    }
  },
  [t],
);

  const allIndicators = useMemo(
    () =>
      INDICATOR_KEYS.map((key) => ({
        key,
        name: t(`strategy.marketRegimeIndicators.builtin.${key}.name`),
        description: t(`strategy.marketRegimeIndicators.builtin.${key}.description`),
      })),
    [t],
  );

  const formatValue = useCallback(
    (key: string): string => {
      const dash = t('strategy.marketRegimeIndicators.table.dash');
      if (!featureValues || featureValues[key] === undefined) return dash;
      const v = featureValues[key];
      if (Math.abs(v) < 0.01) return v.toFixed(6);
      if (Math.abs(v) < 1) return v.toFixed(4);
      return v.toFixed(2);
    },
    [featureValues, t],
  );

  const indicatorTableColumns = useMemo(
    () => [
      { title: t('strategy.marketRegimeIndicators.table.key'), dataIndex: 'key', width: 160, render: (v: string) => <Tag color="blue">{v}</Tag> },
      { title: t('strategy.marketRegimeIndicators.table.name'), dataIndex: 'name', width: 140 },
      { title: t('strategy.marketRegimeIndicators.table.description'), dataIndex: 'description' },
      {
        title: t('strategy.marketRegimeIndicators.table.lastValue'),
        width: 120,
        render: (_: unknown, r: (typeof allIndicators)[0]) => <Text code>{formatValue(r.key)}</Text>,
      },
      {
        title: t('strategy.marketRegimeIndicators.table.updatedAt'),
        width: 100,
        render: () => (
          featureTime ? <Text type="secondary">{featureTime}</Text> : <Text type="secondary">{t('strategy.marketRegimeIndicators.table.dash')}</Text>
        ),
      },
      {
        title: t('strategy.marketRegimeIndicators.table.toggle'),
        width: 60,
        render: (_: unknown, r: (typeof allIndicators)[0]) => (
          <Switch size="small" checked={enabled.has(r.key)} onChange={(v) => toggleIndicator(r.key, v)} />
        ),
      },
    ],
    [enabled, featureTime, formatValue, t, toggleIndicator],
  );

  return (
    <div className="space-y-4">
      <div>
        <Title level={3}>{t('strategy.marketRegimeIndicators.pageTitle')}</Title>
        <Text type="secondary">{t('strategy.marketRegimeIndicators.pageSubtitle')}</Text>
      </div>
      <MarketRegimeSubnav />

      {playbook.open ? (
        <Alert
          type="info"
          showIcon
          closable
          message={t('strategy.marketRegimeIndicators.playbook.title')}
          description={t('strategy.marketRegimeIndicators.playbook.body')}
          onClose={() => {
            try {
              localStorage.setItem(MR_INDICATORS_PLAYBOOK_LS, '1');
            } catch {
              /* ignore */
            }
            playbook.dismiss();
          }}
        />
      ) : null}

      <Alert type="info" showIcon message={t('strategy.marketRegimeIndicators.operationalAlert')} />

      <ErrorAlertWithRetry
        message={accountsError}
        onRetry={() => refetchAccounts()}
        retryLabel={t('strategy.marketRegimeIndicators.actions.retry')}
      />
      {selectedAccountId && (
        <ErrorAlertWithRetry
          message={symbolsError}
          onRetry={() => refetchSymbols()}
          retryLabel={t('strategy.marketRegimeIndicators.actions.retry')}
        />
      )}

      <Card title={t('strategy.marketRegimeIndicators.cards.latestValues')} size="small">
        <Form form={form} layout="vertical" onFinish={handleDetect} initialValues={{ timeframe: 'H1', count: 100 }}>
          <Row gutter={[12, 8]} wrap>
            <Col xs={24} sm={12} md={8} lg={5}>
              <Form.Item
                name="accountId"
                label={t('strategy.marketRegimeIndicators.form.account')}
                rules={[{ required: true, message: t('strategy.marketRegimeIndicators.form.accountRequired') }]}
              >
                <Select
                  style={{ width: '100%', minWidth: 200 }}
                  loading={accountsLoading}
                  placeholder={t('strategy.marketRegimeIndicators.form.placeholderAccount')}
                  notFoundContent={accountsError || t('strategy.marketRegimeIndicators.form.notFoundAccounts')}
                  options={accounts.map((a) => ({ value: a.id, label: `${a.login}${a.alias ? ` (${a.alias})` : ''}` }))}
                />
              </Form.Item>
            </Col>
            <Col xs={24} sm={12} md={8} lg={5}>
              <Form.Item
                name="symbol"
                label={t('strategy.marketRegimeIndicators.form.symbol')}
                rules={[{ required: true, message: t('strategy.marketRegimeIndicators.form.symbolRequired') }]}
              >
                <Select
                  showSearch
                  style={{ width: '100%', minWidth: 160 }}
                  loading={symbolsLoading}
                  disabled={!selectedAccountId}
                  placeholder={t('strategy.marketRegimeIndicators.form.placeholderSymbol')}
                  notFoundContent={symbolsError || t('strategy.marketRegimeIndicators.form.notFoundSymbolsBeforeAccount')}
                  filterOption={(input, option) =>
                    (option?.label as string)?.toLowerCase().includes(input.toLowerCase())
                  }
                  optionFilterProp="label"
                  options={symbols.map((s) => ({ value: s, label: s }))}
                />
              </Form.Item>
            </Col>
            <Col xs={12} sm={8} md={5} lg={3}>
              <Form.Item name="timeframe" label={t('strategy.marketRegimeIndicators.form.timeframe')}>
                <Select
                  style={{ width: '100%' }}
                  options={[
                    { value: 'M1', label: 'M1' },
                    { value: 'M5', label: 'M5' },
                    { value: 'M15', label: 'M15' },
                    { value: 'M30', label: 'M30' },
                    { value: 'H1', label: 'H1' },
                    { value: 'H4', label: 'H4' },
                    { value: 'D1', label: 'D1' },
                  ]}
                />
              </Form.Item>
            </Col>
            <Col xs={12} sm={8} md={5} lg={3}>
              <Form.Item name="count" label={t('strategy.marketRegimeIndicators.form.barCount')}>
                <Select
                  style={{ width: '100%' }}
                  options={[
                    { value: 50, label: '50' },
                    { value: 100, label: '100' },
                    { value: 200, label: '200' },
                    { value: 500, label: '500' },
                  ]}
                />
              </Form.Item>
            </Col>
            <Col xs={24} sm={24} md={12} lg={8}>
              <Form.Item
                name="modelId"
                label={t('strategy.marketRegimeIndicators.form.model')}
                rules={[{ required: true, message: t('strategy.marketRegimeIndicators.form.modelRequired') }]}
              >
                <Select
                  style={{ width: '100%', maxWidth: 480 }}
                  loading={regimeModelsLoading}
                  disabled={regimeModels.length === 0}
                  placeholder={t('strategy.marketRegimeIndicators.form.placeholderModel')}
                  showSearch
                  optionFilterProp="label"
                  options={regimeModels.map((m) => ({ value: m.id, label: `${m.name} · ${m.version}` }))}
                />
              </Form.Item>
            </Col>
            <Col xs={24} sm={24} md={24} lg={24}>
              <div style={{ paddingTop: 4 }}>
                <Button type="primary" htmlType="submit" loading={detectLoading} disabled={regimeModels.length === 0}>
                  {t('strategy.marketRegimeIndicators.actions.getLatest')}
                </Button>
              </div>
            </Col>
          </Row>
        </Form>
        {featureTime && (
          <Text type="secondary" style={{ display: 'block', marginTop: 8 }}>
            {t('strategy.marketRegimeIndicators.dataUpdatedAt', { time: featureTime })}
          </Text>
        )}
      </Card>

      <Card title={t('strategy.marketRegimeIndicators.cards.aiRecommend')}>
        <Space.Compact style={{ width: '100%' }}>
          <Input
            placeholder={t('strategy.marketRegimeIndicators.ai.placeholder')}
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            onPressEnter={() => void handleDescribe()}
          />
          <Button type="primary" icon={<SearchOutlined />} loading={suggestLoading} onClick={() => void handleDescribe()}>
            {t('strategy.marketRegimeIndicators.actions.suggest')}
          </Button>
        </Space.Compact>

        {(displayedSummary || suggestLoading) && (
          <Alert
            type="success"
            style={{ marginTop: 12 }}
            message={
              displayedSummary ? (
                <span>
                  {displayedSummary}
                  {streaming && displayedSummary.length < rawSummary.length && (
                    <Text type="secondary" className="animate-pulse-cursor">|</Text>
                  )}
                </span>
              ) : (
                <span>
                  <LoadingOutlined style={{ marginRight: 8 }} />
                  {t('strategy.marketRegimeIndicators.ai.analyzing')}
                </span>
              )
            }
          />
        )}

        {displayedIndicators.length > 0 && (
          <List
            style={{ marginTop: 12 }}
            dataSource={displayedIndicators}
            renderItem={(item) => (
              <List.Item className="animate-fadeIn">
                <List.Item.Meta
                  title={<Tag color="blue">{item.name}</Tag>}
                  description={
                    <>
                      <Paragraph type="secondary" style={{ margin: 0 }}>{item.description}</Paragraph>
                      <Text type="secondary" style={{ fontSize: 12 }}>
                        {t('strategy.marketRegimeIndicators.ai.reasonPrefix')}
                        {item.reason}
                      </Text>
                    </>
                  }
                />
              </List.Item>
            )}
          />
        )}

        {!streaming && !suggestLoading && rawIndicators.length === 0 && (
          <Text type="secondary" style={{ display: 'block', marginTop: 12 }}>
            {t('strategy.marketRegimeIndicators.ai.footerHint')}
          </Text>
        )}
      </Card>

      <Card title={t('strategy.marketRegimeIndicators.cards.builtinTableTitle', { count: String(allIndicators.length) })}>
        <Table
          dataSource={allIndicators}
          rowKey="key"
          size="small"
          pagination={false}
          columns={indicatorTableColumns}
        />
        <Text type="secondary" style={{ display: 'block', marginTop: 8 }}>
          {t('strategy.marketRegimeIndicators.enabledSummary', {
            enabled: String(enabled.size),
            total: String(allIndicators.length),
          })}
        </Text>
      </Card>
    </div>
  );
}

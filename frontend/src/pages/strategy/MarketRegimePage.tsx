import { useCallback, useEffect, useMemo, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { Alert, Button, Card, Form, InputNumber, Progress, Select, Space, Spin, Tag, Typography } from 'antd';
import { marketRegimeApi, type MarketRegime, type MarketRegimeModel } from '@/client/marketRegime';
import { accountApi } from '@/client/account';
import { marketApi } from '@/client/market';
import { showError, showSuccess } from '@/utils/message';
import { usePageQuery } from '@/hooks/usePageQuery';
import { usePlaybook } from '@/hooks/usePlaybook';
import { getErrorMessage } from '@/utils/error';
import { ProductComplianceBanner } from '@/components/product/ProductComplianceBanner';
import MarketRegimeSubnav from '@/components/strategy/MarketRegimeSubnav';
import ErrorAlertWithRetry from '@/components/common/ErrorAlertWithRetry';
import { usePrefillRegimeModelField } from '@/hooks/usePrefillRegimeModelField';
import { saveMarketRegimeWorkspaceSnapshot } from '@/utils/marketRegimeWorkspace';
import { classifyMarketRegimeDetectFailure, formatConnectLikeError } from '@/utils/marketRegimeDetectUi';

const { Text, Title } = Typography;

type DetectPhase = 'idle' | 'connecting' | 'fetching_klines' | 'analyzing' | 'done' | 'error';

const MARKET_REGIME_PLAYBOOK_LS = 'anttrader.strategy.marketRegime.playbook.v1.dismissed';
const MARKET_REGIME_LAST_LS_PREFIX = 'anttrader.marketRegime.lastResult.v1';

type StoredRegimeBrief = { regime: string; confidence: number; modelVersion?: string };

function marketRegimeLastResultKey(accountId: string, symbol: string, timeframe: string, count: number, modelId: string) {
  return `${MARKET_REGIME_LAST_LS_PREFIX}:${accountId}:${symbol}:${timeframe}:${count}:${modelId}`;
}

const PHASE_PROGRESS: Record<DetectPhase, number> = {
  idle: 0,
  connecting: 25,
  fetching_klines: 60,
  analyzing: 90,
  done: 100,
  error: 0,
};

export default function MarketRegimePage() {
  const { t } = useTranslation();
  const [form] = Form.useForm();
  const navigate = useNavigate();

  const phaseLabels = useMemo(
    () =>
      ({
        idle: '',
        connecting: t('strategy.marketRegimeDetect.phases.connecting'),
        fetching_klines: t('strategy.marketRegimeDetect.phases.fetching_klines'),
        analyzing: t('strategy.marketRegimeDetect.phases.analyzing'),
        done: t('strategy.marketRegimeDetect.phases.done'),
        error: t('strategy.marketRegimeDetect.phases.error'),
      }) satisfies Record<DetectPhase, string>,
    [t],
  );
  const playbook = usePlaybook(MARKET_REGIME_PLAYBOOK_LS);
  const [result, setResult] = useState<MarketRegime | null>(null);
  const [detectLoading, setDetectLoading] = useState(false);
  const [phase, setPhase] = useState<DetectPhase>('idle');
  const [compareHint, setCompareHint] = useState<
    { kind: 'same' | 'changed'; prev: StoredRegimeBrief; cur: StoredRegimeBrief } | null
  >(null);

  const selectedAccountId = Form.useWatch('accountId', form);

  const loadAccounts = useCallback(
    () =>
      accountApi.list().then((rows: any[]) =>
        (rows || [])
          .filter((a) => !a.isDisabled)
          .map((a) => ({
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
  const accountsError = accountsQueryError
    ? getErrorMessage(accountsQueryError, t('strategy.marketRegimeDetect.errors.accountsLoadDefault'))
    : !accountsLoading && accounts.length === 0
      ? t('strategy.marketRegimeDetect.errors.noAccountsAvailable')
      : '';

  const loadRegimeModels = useCallback(
    () => marketRegimeApi.listModels(100, 0).then((res) => res.models as MarketRegimeModel[]),
    [],
  );
  const { data: regimeModels = [], loading: regimeModelsLoading } = usePageQuery(loadRegimeModels);

  const loadSymbols = useCallback(() => {
    if (!selectedAccountId) {
      return Promise.resolve({ names: [] as string[], bizError: '' });
    }
    return marketApi.getSymbols(selectedAccountId).then((list) => {
      const names = list.map((s) => s.symbol).filter(Boolean);
      return {
        names,
        bizError: names.length === 0 ? t('strategy.marketRegimeDetect.biz.noSymbolsOnAccount') : '',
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
  const symbolsError = symbolsQueryError
    ? getErrorMessage(symbolsQueryError, t('strategy.marketRegimeDetect.errors.symbolsLoadDefault'))
    : (symData?.bizError ?? '');

  useEffect(() => {
    form.setFieldsValue({ symbol: undefined });
  }, [selectedAccountId, form]);

  usePrefillRegimeModelField(form, 'modelId', regimeModels);

  const detect = async (values: {
    accountId: string;
    symbol: string;
    timeframe: string;
    count: number;
    modelId?: string;
  }) => {
    setDetectLoading(true);
    setPhase('connecting');
    setResult(null);
    setCompareHint(null);

    const timers: ReturnType<typeof setTimeout>[] = [];
    const schedule = (p: DetectPhase, delay: number) => {
      timers.push(setTimeout(() => setPhase(p), delay));
    };

    try {
      // 模拟阶段进度，让用户感知检测在进行中
      schedule('fetching_klines', 1200);
      schedule('analyzing', 3500);

      const modelId = String(values.modelId || '').trim();
      const row = await marketRegimeApi.detect({
        ...values,
        modelId,
      });

      const key = marketRegimeLastResultKey(
        values.accountId,
        values.symbol,
        values.timeframe,
        values.count,
        modelId,
      );
      let prev: StoredRegimeBrief | null = null;
      try {
        const raw = localStorage.getItem(key);
        if (raw) {
          const o = JSON.parse(raw) as Partial<StoredRegimeBrief>;
          if (o && typeof o.regime === 'string') {
            const c = typeof o.confidence === 'number' ? o.confidence : Number(o.confidence);
            prev = {
              regime: o.regime,
              confidence: Number.isFinite(c) ? c : 0,
              modelVersion: typeof o.modelVersion === 'string' ? o.modelVersion : undefined,
            };
          }
        }
      } catch {
        /* ignore */
      }
      const cur: StoredRegimeBrief = {
        regime: row.regime,
        confidence: row.confidence,
        modelVersion: row.modelVersion,
      };
      if (prev) {
        setCompareHint(prev.regime === cur.regime ? { kind: 'same', prev, cur } : { kind: 'changed', prev, cur });
      } else {
        setCompareHint(null);
      }
      try {
        localStorage.setItem(key, JSON.stringify(cur));
      } catch {
        /* ignore */
      }

      timers.forEach(clearTimeout);
      setPhase('done');
      setResult(row);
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
      showSuccess(t('strategy.marketRegimeDetect.errors.detectSuccess'));
    } catch (err: unknown) {
      timers.forEach(clearTimeout);
      setPhase('error');
      const kind = classifyMarketRegimeDetectFailure(formatConnectLikeError(err));
      if (kind === 'klines') {
        showError(t('strategy.marketRegimeDetect.errors.klinesInsufficient'));
      } else if (kind === 'account') {
        showError(t('strategy.marketRegimeDetect.errors.accountNotFound'));
      } else if (kind === 'connect') {
        showError(t('strategy.marketRegimeDetect.errors.mtConnectFail'));
      } else if (kind === 'modelId') {
        showError(t('strategy.marketRegimeDetect.errors.modelIdRequired'));
      } else {
        showError(t('strategy.marketRegimeDetect.errors.detectFail'));
      }
    } finally {
      setDetectLoading(false);
    }
  };

  const accountSelectOptions = accounts.map((a) => ({
    value: a.id,
    label: a.alias ? `${a.alias} (${a.login})` : `${a.login} — ${a.brokerCompany}`,
  }));

  const showProgress = detectLoading || phase === 'error' || phase === 'done';

  return (
    <div className="space-y-4 max-w-[1400px] mx-auto px-2 sm:px-4">
      <ProductComplianceBanner />
      <div>
        <Title level={3}>{t('strategy.marketRegimeDetect.pageTitle')}</Title>
        <Text type="secondary">{t('strategy.marketRegimeDetect.pageSubtitle')}</Text>
      </div>
      <MarketRegimeSubnav />

      {playbook.open ? (
        <Alert
          type="info"
          showIcon
          closable
          message={t('strategy.marketRegimeDetect.playbook.title')}
          description={t('strategy.marketRegimeDetect.playbook.body')}
          onClose={() => {
            try {
              localStorage.setItem(MARKET_REGIME_PLAYBOOK_LS, '1');
            } catch {
              /* ignore */
            }
            playbook.dismiss();
          }}
        />
      ) : null}

      <Alert
        type="info"
        showIcon
        message={
          <Space>
            <span>{t('strategy.marketRegimeDetect.operational.line')}</span>
            <Button type="link" size="small" onClick={() => navigate('/strategy/market-regime/models')}>
              {t('strategy.marketRegimeDetect.operational.linkModels')}
            </Button>
          </Space>
        }
      />

      <Alert
        type="info"
        showIcon
        message={t('strategy.marketRegimeDetect.windowAlign.message')}
        description={t('strategy.marketRegimeDetect.windowAlign.description')}
      />

      {compareHint && result ? (
        <Alert
          type={compareHint.kind === 'same' ? 'success' : 'warning'}
          showIcon
          message={
            compareHint.kind === 'same'
              ? t('strategy.marketRegimeDetect.compare.sameTitle')
              : t('strategy.marketRegimeDetect.compare.changedTitle')
          }
          description={
            compareHint.kind === 'same'
              ? t('strategy.marketRegimeDetect.compare.sameBody', {
                  regime: compareHint.cur.regime,
                  prevConf: (compareHint.prev.confidence * 100).toFixed(1),
                  curConf: (compareHint.cur.confidence * 100).toFixed(1),
                })
              : t('strategy.marketRegimeDetect.compare.changedBody', {
                  prevRegime: compareHint.prev.regime,
                  prevConf: (compareHint.prev.confidence * 100).toFixed(1),
                  curRegime: compareHint.cur.regime,
                  curConf: (compareHint.cur.confidence * 100).toFixed(1),
                })
          }
        />
      ) : null}

      <ErrorAlertWithRetry
        message={accountsError}
        onRetry={() => refetchAccounts()}
        retryLabel={t('strategy.marketRegimeDetect.actions.retry')}
      />
      {selectedAccountId && (
        <ErrorAlertWithRetry
          message={symbolsError}
          onRetry={() => refetchSymbols()}
          retryLabel={t('strategy.marketRegimeDetect.actions.retry')}
        />
      )}

      {!regimeModelsLoading && regimeModels.length === 0 ? (
        <Alert
          type="warning"
          showIcon
          message={t('strategy.marketRegimeDetect.errors.noModelsYet')}
          action={
            <Button size="small" type="primary" onClick={() => navigate('/strategy/market-regime/models')}>
              {t('strategy.marketRegimeDetect.operational.linkModels')}
            </Button>
          }
        />
      ) : null}

      <Card title={t('strategy.marketRegimeDetect.cards.paramsTitle')}>
        <Spin spinning={accountsLoading} tip={t('strategy.marketRegimeDetect.loadingAccountsTip')}>
          <Form form={form} layout="vertical" onFinish={detect} initialValues={{ timeframe: 'M15', count: 120 }}>
            <Form.Item
              name="accountId"
              label={t('strategy.marketRegimeDetect.form.account')}
              rules={[{ required: true, message: t('strategy.marketRegimeDetect.form.ruleSelectAccount') }]}
              validateStatus={accountsError ? 'error' : undefined}
              help={accountsError || undefined}
            >
              <Select
                style={{ width: 320 }}
                placeholder={t('strategy.marketRegimeDetect.form.placeholderAccount')}
                options={accountSelectOptions}
                showSearch
                filterOption={(input, option) =>
                  (option?.label ?? '').toLowerCase().includes(input.toLowerCase())
                }
                disabled={accountsLoading || accounts.length === 0}
                allowClear
              />
            </Form.Item>

            <Space size="large" wrap>
              <Form.Item
                name="symbol"
                label={t('strategy.marketRegimeDetect.form.symbol')}
                rules={[{ required: true, message: t('strategy.marketRegimeDetect.form.ruleSelectSymbol') }]}
                validateStatus={symbolsError ? 'error' : undefined}
                help={symbolsError || undefined}
              >
                <Select
                  style={{ width: 180 }}
                  placeholder={t('strategy.marketRegimeDetect.form.placeholderSymbol')}
                  options={symbols.map((s) => ({ value: s, label: s }))}
                  showSearch
                  filterOption={(input, option) =>
                    (option?.label ?? '').toLowerCase().includes(input.toLowerCase())
                  }
                  disabled={!selectedAccountId || symbolsLoading || symbols.length === 0}
                  loading={symbolsLoading}
                  allowClear
                />
              </Form.Item>
              <Form.Item name="timeframe" label={t('strategy.marketRegimeDetect.form.timeframe')}>
                <Select style={{ width: 140 }} options={['M1', 'M5', 'M15', 'M30', 'H1', 'H4', 'D1'].map((v) => ({ value: v, label: v }))} />
              </Form.Item>
              <Form.Item name="count" label={t('strategy.marketRegimeDetect.form.count')}>
                <InputNumber min={20} max={500} />
              </Form.Item>
            </Space>

            <Form.Item
              name="modelId"
              label={t('strategy.marketRegimeDetect.form.model')}
              rules={[{ required: true, message: t('strategy.marketRegimeDetect.form.ruleSelectModel') }]}
            >
              <Select
                style={{ maxWidth: 420 }}
                loading={regimeModelsLoading}
                placeholder={t('strategy.marketRegimeDetect.form.placeholderModel')}
                options={regimeModels.map((m) => ({
                  value: m.id,
                  label: `${m.name} · ${m.version}`,
                }))}
                disabled={regimeModels.length === 0}
                showSearch
                filterOption={(input, option) =>
                  (option?.label ?? '').toLowerCase().includes(input.toLowerCase())
                }
              />
            </Form.Item>

            <Form.Item>
              <Button type="primary" htmlType="submit" loading={detectLoading} disabled={accounts.length === 0}>
                {t('strategy.marketRegimeDetect.actions.startDetect')}
              </Button>
            </Form.Item>
          </Form>
        </Spin>

        {showProgress && (
          <div style={{ marginTop: 16 }}>
            <Progress
              percent={PHASE_PROGRESS[phase]}
              status={phase === 'error' ? 'exception' : phase === 'done' ? 'success' : 'active'}
              showInfo={false}
              strokeWidth={8}
            />
            <Text type={phase === 'error' ? 'danger' : 'secondary'} style={{ marginTop: 4, display: 'block' }}>
              {phaseLabels[phase]}
            </Text>
          </div>
        )}
      </Card>

      {result && (
        <>
          <Card
            title={
              <Space>
                <span>{t('strategy.marketRegimeDetect.cards.resultTitle')}</span>
                <Tag color={result.regime === 'trend_up' ? 'green' : result.regime === 'trend_down' ? 'red' : result.regime === 'high_volatile' ? 'orange' : 'blue'}>
                  {t(`strategy.regimeLabels.${result.regime}`, { defaultValue: result.regime })}
                </Tag>
              </Space>
            }
          >
            <div style={{ marginBottom: 16 }}>
              <Text type="secondary">{t('strategy.marketRegimeDetect.descriptions.confidence')}</Text>
              <Progress
                percent={result.confidence * 100}
                size="small"
                strokeColor={
                  result.confidence > 0.7 ? '#52c41a' : result.confidence > 0.4 ? '#faad14' : '#ff4d4f'
                }
                format={(p) => `${p?.toFixed(1)}%`}
              />
            </div>

            <Alert
              type="info"
              showIcon
              style={{ marginBottom: 16 }}
              message={t(`strategy.regimeGuidance.${result.regime}`, { defaultValue: '' })}
              description={
                result.strategyFamilies && result.strategyFamilies.length > 0 ? (
                  <Space wrap style={{ marginTop: 8 }}>
                    <Text strong>{t('strategy.marketRegimeDetect.descriptions.strategyFamilies')}:</Text>
                    {result.strategyFamilies.map((fam) => (
                      <Tag key={fam} color="blue">
                        {t(`strategy.strategyFamilies.${fam}`, { defaultValue: fam })}
                      </Tag>
                    ))}
                  </Space>
                ) : undefined
              }
            />

            <Space wrap>
              <Button
                type="primary"
                onClick={() =>
                  navigate(
                    `/strategy/experiments?accountId=${encodeURIComponent(form.getFieldValue('accountId'))}&symbol=${encodeURIComponent(form.getFieldValue('symbol'))}`,
                  )
                }
              >
                {t('strategy.actions.createExperiment')}
              </Button>
              <Button onClick={() => navigate('/strategy/market-regime/models')}>
                {t('strategy.actions.goScanThresholds')}
              </Button>
            </Space>
          </Card>
        </>
      )}
    </div>
  );
}

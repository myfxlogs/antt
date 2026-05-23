import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { Alert, Button, Card, Form, Modal, Table, Typography } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { accountApi } from '@/client/account';
import { marketApi, type SymbolInfo } from '@/client/market';
import { strategyApi } from '@/client/strategy';
import type { TemplateParameter } from '@/gen/strategy_template_entity_pb';
import { strategyExperimentApi, type StrategyExperiment, type StrategyExperimentCandidate } from '@/client/strategyExperiment';
import { jobApi, type JobEvent } from '@/client/job';
import { usePageQuery } from '@/hooks/usePageQuery';
import { getErrorMessage } from '@/utils/error';
import { showError, showSuccess } from '@/utils/message';
import i18n from '@/i18n';
import { rowsToParameterSpace, type ParamSpaceRowForm } from '@/pages/strategy/strategyExperimentParamSpace';
import { ProductComplianceBanner } from '@/components/product/ProductComplianceBanner';
import { ProductEmptyHero } from '@/components/product/ProductEmptyHero';
import experimentEmptyArt from '@/assets/product/experiment-empty.svg';
import { EXPERIMENT_DETAIL_CARDS_VISITED_LS, EXPERIMENT_PLAYBOOK_LS, maxJobEvents, TIMEFRAME_KEYS } from '@/pages/strategy/experiment/strategyExperimentConstants';
import { deferEffect } from '@/pages/strategy/experiment/strategyExperimentJobUtils';
import type { AccountRow, ExperimentWorkspace, SubmitExperimentValues } from '@/pages/strategy/experiment/experimentTypes';
import { ExperimentSubmitFormCard } from '@/pages/strategy/experiment/ExperimentSubmitFormCard';
import { ExperimentJobPipelineSteps } from '@/pages/strategy/experiment/ExperimentJobPipelineSteps';
import { ExperimentJobEventStreamCard } from '@/pages/strategy/experiment/ExperimentJobEventStreamCard';
import { ExperimentDetectedRegimeSnapshotCard } from '@/pages/strategy/experiment/ExperimentDetectedRegimeSnapshotCard';
import { ExperimentDetectedRegimeFeaturesCard } from '@/pages/strategy/experiment/ExperimentDetectedRegimeFeaturesCard';
import { ExperimentScoreComponentsPanel } from '@/pages/strategy/experiment/ExperimentScoreComponentsPanel';
import { buildCandidateColumns, buildExperimentColumns } from '@/pages/strategy/experiment/experimentTableColumns';

const { Text, Title } = Typography;

export default function StrategyExperimentPage() {
  const { t } = useTranslation();
  const location = useLocation();
  const navigate = useNavigate();
  const presetTemplateId = useMemo(() => {
    const q = new URLSearchParams(location.search || '');
    return String(q.get('templateId') || '').trim();
  }, [location.search]);
  const [form] = Form.useForm();
  const accountIdWatch = Form.useWatch('accountId', form);
  const baseTemplateIdWatch = Form.useWatch('baseTemplateId', form);
  const paramRowsWatch = Form.useWatch('paramRows', form) as ParamSpaceRowForm[] | undefined;
  const paramSpaceAdvancedWatch = Form.useWatch('paramSpaceAdvanced', form);
  const [symbolInfos, setSymbolInfos] = useState<SymbolInfo[]>([]);
  const [symbolsLoading, setSymbolsLoading] = useState(false);
  const [symbolsError, setSymbolsError] = useState<string | null>(null);
  const symbolsAbortRef = useRef<AbortController | null>(null);
  const [playbookOpen, setPlaybookOpen] = useState(() => {
    if (typeof window === 'undefined') return true;
    try {
      return !localStorage.getItem(EXPERIMENT_PLAYBOOK_LS);
    } catch {
      return true;
    }
  });
  const [candidates, setCandidates] = useState<StrategyExperimentCandidate[]>([]);
  const [selectedExperimentId, setSelectedExperimentId] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [candidateLoading, setCandidateLoading] = useState(false);
  const [jobEvents, setJobEvents] = useState<JobEvent[]>([]);
  const [pendingOpId, setPendingOpId] = useState('');
  const candidateCardRef = useRef<HTMLDivElement>(null);
  // 同步阻断器：删除操作期间阻止 effect 链请求已删除的实验
  const deletingExperimentIdRef = useRef<string | null>(null);
  const isDeleting = (id: string) => deletingExperimentIdRef.current === id;

  // 详情卡片（job事件流/市场状态/特征向量）首次自动展开，后续默认收拢
  const [detailCardsDefaultCollapsed] = useState(() => {
    try {
      return localStorage.getItem(EXPERIMENT_DETAIL_CARDS_VISITED_LS) === '1';
    } catch {
      return false;
    }
  });
  useEffect(() => {
    try { localStorage.setItem(EXPERIMENT_DETAIL_CARDS_VISITED_LS, '1'); } catch { /* ignore */ }
  }, []);

  const loadWorkspace = useCallback(
    (): Promise<ExperimentWorkspace> =>
      Promise.all([strategyApi.listTemplates(), strategyExperimentApi.list(), accountApi.list()]).then(([templates, experiments, accounts]) => ({
        templates,
        experiments,
        accounts: (accounts || []) as AccountRow[],
      })),
    [],
  );
  const { data, loading, error, refetch } = usePageQuery(loadWorkspace);
  const templates = useMemo(() => data?.templates ?? [], [data]);
  const experiments = useMemo(() => data?.experiments ?? [], [data]);
  const accounts = useMemo(() => data?.accounts ?? [], [data]);

  const experimentsTableLocale = useMemo(() => {
    if (loading || experiments.length > 0) return undefined;
    return {
      emptyText: (
        <ProductEmptyHero
          imageSrc={experimentEmptyArt}
          title={t('strategy.experimentWorkspace.experimentListEmpty.title')}
          description={t('strategy.experimentWorkspace.experimentListEmpty.description')}
          primaryLabel={t('strategy.experimentWorkspace.experimentListEmpty.cta')}
          onPrimary={() => navigate('/strategy/templates')}
        />
      ),
    };
  }, [loading, experiments.length, t, navigate]);

  const selectedTemplate = useMemo(
    () => templates.find(tpl => String(tpl.id) === String(baseTemplateIdWatch || '').trim()),
    [templates, baseTemplateIdWatch],
  );

  const templateParamByKey = useMemo(() => {
    const m = new Map<string, TemplateParameter>();
    for (const p of selectedTemplate?.parameters || []) {
      const n = String(p.name || '').trim();
      if (n) m.set(n, p);
    }
    return m;
  }, [selectedTemplate]);

  const tplParamNameSet = useMemo(() => new Set(templateParamByKey.keys()), [templateParamByKey]);

  const usedParamKeys = useMemo(
    () => new Set((paramRowsWatch || []).map(r => String(r?.paramKey || '').trim()).filter(Boolean)),
    [paramRowsWatch],
  );

  const canAddMoreParamRows = tplParamNameSet.size === 0 || usedParamKeys.size < tplParamNameSet.size;

  const applyTemplateParamDefaults = useCallback(
    (rowIdx: number, paramName: string) => {
      const p = templateParamByKey.get(paramName);
      if (!p) return;
      const rows = ((form.getFieldValue('paramRows') as ParamSpaceRowForm[] | undefined) || []).slice();
      if (!rows[rowIdx]) return;
      const minS = String(p.min ?? '').trim();
      const maxS = String(p.max ?? '').trim();
      let next: ParamSpaceRowForm;
      if (minS && maxS && Number.isFinite(Number(minS)) && Number.isFinite(Number(maxS))) {
        next = { ...rows[rowIdx], mode: 'range', min: Number(minS), max: Number(maxS), listCsv: '' };
      } else {
        const def = String(p.default ?? '').trim();
        const optCsv = (p.options?.length ? p.options.map(x => String(x).trim()).filter(Boolean).join(', ') : '').trim();
        next = {
          ...rows[rowIdx],
          mode: 'list',
          min: null,
          max: null,
          listCsv: def || optCsv || rows[rowIdx].listCsv || '',
        };
      }
      rows[rowIdx] = next;
      form.setFieldsValue({ paramRows: rows });
    },
    [form, templateParamByKey],
  );

  const getParamKeySelectOptions = (rowFieldIndex: number) => {
    const current = String(paramRowsWatch?.[rowFieldIndex]?.paramKey || '').trim();
    const taken = new Set(
      (paramRowsWatch || []).flatMap((row, idx) =>
        idx !== rowFieldIndex && row?.paramKey ? [String(row.paramKey).trim()] : [],
      ),
    );
    return (selectedTemplate?.parameters || [])
      .filter(p => {
        const n = String(p.name || '').trim();
        return n && (!taken.has(n) || n === current);
      })
      .map(p => {
        const n = String(p.name || '').trim();
        const lab = String(p.label ?? '').trim();
        const typ = String(p.type ?? '').trim();
        const labelText = lab ? `${lab} (${n})` : typ ? `${n} (${typ})` : n;
        return { value: n, label: labelText };
      });
  };

  const { selectableAccounts, accountLabelById } = useMemo(() => {
    const sel: AccountRow[] = [];
    const labels = new Map<string, string>();
    for (const a of accounts) {
      if (!a.isDisabled && String(a.id || '').trim()) sel.push(a);
      const id = String(a.id || '').trim();
      if (!id) continue;
      const bits = [a.login, a.brokerCompany].filter(Boolean);
      labels.set(id, bits.length ? bits.join(' · ') : id);
    }
    return { selectableAccounts: sel, accountLabelById: labels };
  }, [accounts]);

  useEffect(() => {
    if (!presetTemplateId || loading) return;
    const hit = templates.find((tpl) => String(tpl.id) === presetTemplateId);
    if (!hit) return;
    const current = form.getFieldValue('baseTemplateId');
    if (String(current || '') === presetTemplateId) return;
    form.setFieldsValue({ baseTemplateId: presetTemplateId });
  }, [presetTemplateId, loading, templates, form]);

  const fetchSymbols = useCallback(
    (aid: string) => {
      symbolsAbortRef.current?.abort();
      setSymbolsError(null);
      const ac = new AbortController();
      symbolsAbortRef.current = ac;
      setSymbolsLoading(true);
      marketApi.getSymbols(aid, ac.signal)
        .then(list => {
          if (ac.signal.aborted) return;
          setSymbolInfos(Array.isArray(list) ? list : []);
          const symbols = (Array.isArray(list) ? list : []).map(s => String(s.symbol || '').trim()).filter(Boolean);
          const cur = String(form.getFieldValue('symbol') || '').trim();
          if (symbols.length > 0 && (!cur || !symbols.includes(cur))) {
            form.setFieldsValue({ symbol: symbols[0] });
          }
          setSymbolsError(null);
        })
        .catch((e: unknown) => {
          if (ac.signal.aborted) return;
          setSymbolInfos([]);
          setSymbolsError(getErrorMessage(e, t('strategy.experimentWorkspace.errors.loadSymbolsFailed')));
        })
        .finally(() => {
          if (!ac.signal.aborted) setSymbolsLoading(false);
        });
    },
    [form, t],
  );

  const retrySymbols = useCallback(() => {
    const aid = String(accountIdWatch || '').trim();
    if (!aid) return;
    fetchSymbols(aid);
  }, [accountIdWatch, fetchSymbols]);

  useEffect(() => {
    const aid = String(accountIdWatch || '').trim();
    if (!aid) {
      deferEffect(() => {
        setSymbolInfos([]);
        setSymbolsError(null);
        form.setFieldsValue({ symbol: undefined });
      });
      return;
    }
    deferEffect(() => { fetchSymbols(aid); });
    return () => {
      symbolsAbortRef.current?.abort();
    };
  }, [accountIdWatch, fetchSymbols, form]);

  useEffect(() => {
    const cur = String(form.getFieldValue('accountId') || '').trim();
    if (!cur) return;
    const ok = selectableAccounts.some(a => String(a.id || '').trim() === cur);
    if (!ok) {
      deferEffect(() => {
        form.setFieldsValue({ accountId: undefined, symbol: undefined });
        setSymbolInfos([]);
      });
    }
  }, [selectableAccounts, form]);

  const selectedExperiment = useMemo(
    () => experiments.find(e => e.id === selectedExperimentId),
    [selectedExperimentId, experiments],
  );


  const loadCandidates = useCallback(async (experimentId: string) => {
    if (!experimentId) { setCandidates([]); return; }
    if (isDeleting(experimentId)) { setCandidates([]); return; }
    setCandidateLoading(true);
    try {
      setCandidates(await strategyExperimentApi.listCandidates(experimentId));
    } catch (e: unknown) {
      // NotFound 说明实验已被删除，静默清空，不弹错误
      const msg = String(getErrorMessage(e, ''));
      if (msg.includes('not found') || msg.includes('NotFound')) {
        setCandidates([]);
      } else {
        showError(getErrorMessage(e, t('strategy.experimentWorkspace.errors.loadCandidatesFailed')));
      }
    } finally {
      setCandidateLoading(false);
    }
  }, [t]);

  useEffect(() => {
    if (!selectedExperimentId && experiments.length > 0) {
      const first = experiments[0];
      // 跳过正在被删除的实验，避免 auto-select 把它重新选中后触发 404
      if (first && isDeleting(first.id)) return;
      deferEffect(() => setSelectedExperimentId(first.id));
    }
  }, [experiments, selectedExperimentId]);

  useEffect(() => {
    deferEffect(() => void loadCandidates(selectedExperimentId));
  }, [selectedExperimentId, loadCandidates]);

  const handleSelectExperiment = useCallback((expId: string) => {
    setSelectedExperimentId(expId);
    scrollTimerRef.current = window.setTimeout(() => {
      candidateCardRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' });
    }, 150);
  }, []);

  useEffect(() => {
    let cancelled = false;
    const jobId = selectedExperiment?.jobId;
    const experimentId = selectedExperimentId;

    const refreshExperimentDetail = () => {
      const id = experimentId;
      if (!id) return;
      // 若实验已被用户删除，静默跳过
      if (isDeleting(id)) return;
      void refetch();
      void loadCandidates(id);
    };

    const run = async () => {
      await Promise.resolve();
      if (cancelled) return;
      setJobEvents([]);
      if (!jobId) return;
      try {
        await jobApi.subscribe(jobId, event => {
          if (!cancelled) {
            setJobEvents(prev => [...prev.slice(1 - maxJobEvents), event]);
            const p = event.payload as Record<string, unknown> | undefined;
            const ph = String(p?.phase || '');
            const regimeDone =
              p &&
              (ph === 'regime' || ph === 'regime_detect') &&
              (String(p.state || '') === 'succeeded' || String(p.state || '') === 'skipped');
            const terminal = event.type === 'completed' || event.type === 'failed' || event.type === 'cancelled';
            if (regimeDone || terminal) refreshExperimentDetail();
          }
        });
      } catch (e: unknown) {
        if (!cancelled) {
          showError(getErrorMessage(e, t('strategy.experimentWorkspace.errors.subscribeJobFailed')));
        }
      }
    };

    void run();
    return () => {
      cancelled = true;
    };
  }, [selectedExperiment?.jobId, selectedExperimentId, t, refetch, loadCandidates]);

  const handleSubmit = async (values: SubmitExperimentValues) => {
    setSubmitting(true);
    try {
      let parameterSpace: Record<string, unknown>;
      if (values.paramSpaceAdvanced) {
        try {
          parameterSpace = JSON.parse(values.parameterSpace || '{}') as Record<string, unknown>;
        } catch {
          showError(t('strategy.experimentWorkspace.errors.paramSpaceJsonInvalid'));
          setSubmitting(false);
          return;
        }
      } else {
        parameterSpace = rowsToParameterSpace(values.paramRows);
      }
      if (!values.paramSpaceAdvanced) {
        for (const row of values.paramRows || []) {
          const k = String(row?.paramKey || '').trim();
          if (!k) continue;
          if (row?.mode === 'range') {
            if (row.min == null || row.max == null || Number.isNaN(Number(row.min)) || Number.isNaN(Number(row.max))) {
              showError(t('strategy.experimentWorkspace.errors.paramRowRangeIncomplete', { key: k }));
              setSubmitting(false);
              return;
            }
          } else if (!String(row?.listCsv || '').trim()) {
            showError(t('strategy.experimentWorkspace.errors.paramRowListEmpty', { key: k }));
            setSubmitting(false);
            return;
          }
        }
      }
      if (!parameterSpace || Object.keys(parameterSpace).length === 0) {
        showError(t('strategy.experimentWorkspace.errors.paramSpaceEmpty'));
        setSubmitting(false);
        return;
      }
      const res = await strategyExperimentApi.submit({
        baseTemplateId: values.baseTemplateId,
        accountId: values.accountId,
        symbol: String(values.symbol || '').trim(),
        timeframe: String(values.timeframe || '').trim(),
        initialCapital: Number(values.initialCapital) || 10000,
        rangeDays: Number(values.rangeDays) || 90,
        parameterSpace,
        searchMethod: values.searchMethod,
        maxCandidates: values.maxCandidates,
        objective: values.objective,
      });
      showSuccess(t('strategy.experimentWorkspace.messages.submitSuccess'));
      form.resetFields();
      setSymbolInfos([]);
      const expId = String(res.experiment?.id || '').trim();
      if (expId) {
        setSelectedExperimentId(expId);
        setTimeout(() => {
          candidateCardRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' });
        }, 150);
      }
      refetch();
    } catch (e: unknown) {
      showError(getErrorMessage(e, t('strategy.experimentWorkspace.errors.submitFailed')));
    } finally {
      setSubmitting(false);
    }
  };

  const cancelExperiment = useCallback(
    async (experimentId: string) => {
      setPendingOpId(experimentId);
      try {
        await strategyExperimentApi.cancel(experimentId);
        showSuccess(t('strategy.experimentWorkspace.messages.cancelSuccess'));
        refetch();
      } catch (e: unknown) {
        showError(getErrorMessage(e, t('strategy.experimentWorkspace.errors.cancelFailed')));
      } finally {
        setPendingOpId('');
      }
    },
    [t, refetch],
  );

  const promote = useCallback(
    async (candidate: StrategyExperimentCandidate) => {
      try {
        const draftName = t('strategy.experimentWorkspace.messages.promoteDraftName', { rank: String(candidate.rank) });
        const res = await strategyExperimentApi.promoteCandidateToDraft(candidate.id, draftName);
        Modal.success({
          title: t('strategy.experimentWorkspace.messages.promoteModalTitle'),
          content: t('strategy.experimentWorkspace.messages.promoteModalContent', { templateId: res.templateId }),
          okText: t('strategy.experimentWorkspace.messages.promoteModalOpen'),
          cancelText: t('strategy.experimentWorkspace.messages.promoteModalClose'),
          onOk: () => {
            navigate(`/strategy/templates?templateId=${encodeURIComponent(res.templateId)}`);
          },
        });
        refetch();
      } catch (e: unknown) {
        showError(getErrorMessage(e, t('strategy.experimentWorkspace.errors.promoteFailed')));
      }
    },
    [t, refetch, navigate],
  );

  const deleteExperiment = useCallback(
    async (experimentId: string) => {
      deletingExperimentIdRef.current = experimentId;
      const wasSelected = selectedExperimentId === experimentId;
      if (wasSelected) {
        setSelectedExperimentId('');
        setCandidates([]);
      }
      try {
        await strategyExperimentApi.deleteExperiment(experimentId);
        showSuccess(t('strategy.experimentWorkspace.messages.deleteExperimentSuccess'));
        refetch();
      } catch (e: unknown) {
        const msg = String(getErrorMessage(e, ''));
        // 如果后端返回 NotFound（实验已被删），不恢复选中状态，避免 404 链
        if (wasSelected && !msg.includes('not found') && !msg.includes('NotFound')) {
          setSelectedExperimentId(experimentId);
        }
        showError(getErrorMessage(e, t('strategy.experimentWorkspace.errors.deleteExperimentFailed')));
      } finally {
        deletingExperimentIdRef.current = null;
      }
    },
    [t, selectedExperimentId, refetch],
  );

  const deleteCandidate = useCallback(
    async (candidateId: string) => {
      setPendingOpId(candidateId);
      try {
        await strategyExperimentApi.deleteCandidate(candidateId);
        showSuccess(t('strategy.experimentWorkspace.messages.deleteCandidateSuccess'));
        setCandidates(prev => prev.filter(c => c.id !== candidateId));
      } catch (e: unknown) {
        showError(getErrorMessage(e, t('strategy.experimentWorkspace.errors.deleteCandidateFailed')));
      } finally {
        setPendingOpId('');
      }
    },
    [t],
  );

  const localizeSearchMethodCell = useCallback(
    (v: string) => {
      const u = String(v || '').toLowerCase();
      if (u === 'grid') return t('strategy.experimentWorkspace.form.searchMethodGrid');
      if (u === 'random') return t('strategy.experimentWorkspace.form.searchMethodRandom');
      return v;
    },
    [t],
  );

  const localizeObjectiveCell = useCallback(
    (v: string) => {
      const u = String(v || '').toLowerCase().replace(/[^a-z0-9_]/g, '_');
      const key = `strategy.experimentWorkspace.form.objectiveOption_${u}`;
      if (i18n.exists(key)) return t(key);
      const aliases: Record<string, string> = {
        returns: 'return',
        profit: 'return',
        drawdown: 'risk',
        defensive: 'risk',
        sharpe: 'stability',
      };
      const mapped = aliases[u];
      if (mapped) {
        const k2 = `strategy.experimentWorkspace.form.objectiveOption_${mapped}`;
        if (i18n.exists(k2)) return t(k2);
      }
      return v;
    },
    [t],
  );

  /* eslint-disable react-hooks/refs */
  const experimentColumns: ColumnsType<StrategyExperiment> = useMemo(
    () =>
      buildExperimentColumns({
        t,
        accountLabelById,
        cancelExperiment,
        cancelingId: pendingOpId,
        localizeSearchMethodCell,
        localizeObjectiveCell,
        setSelectedExperimentId: handleSelectExperiment,
        deleteExperiment,
        deletingRunId: pendingOpId,
      }),
    [t, accountLabelById, cancelExperiment, pendingOpId, localizeSearchMethodCell, localizeObjectiveCell, handleSelectExperiment, deleteExperiment],
  );
  /* eslint-enable react-hooks/refs */

  const candidateColumns: ColumnsType<StrategyExperimentCandidate> = useMemo(
    () =>
      buildCandidateColumns({
        t,
        navigate,
        promote,
        selectedExperiment,
        deleteCandidate,
        deletingRunId: pendingOpId,
      }),
    [promote, t, navigate, selectedExperiment, deleteCandidate, pendingOpId],
  );

  const timeframeOptions = useMemo(
    () =>
      TIMEFRAME_KEYS.map(tf => ({
        value: tf,
        label: t(`strategy.experimentWorkspace.form.timeframes.${tf}`),
      })),
    [t],
  );

  return (
    <div className="space-y-4 max-w-[1400px] mx-auto px-2 sm:px-4">
      <ProductComplianceBanner />
      <div>
        <Title level={3}>{t('strategy.experimentWorkspace.pageTitle')}</Title>
        <Text type="secondary">{t('strategy.experimentWorkspace.pageSubtitle')}</Text>
      </div>

      {playbookOpen ? (
        <Alert
          type="info"
          showIcon
          closable
          message={t('strategy.experimentWorkspace.playbook.title')}
          description={t('strategy.experimentWorkspace.playbook.body')}
          onClose={() => {
            try {
              localStorage.setItem(EXPERIMENT_PLAYBOOK_LS, '1');
            } catch {
              /* ignore */
            }
            setPlaybookOpen(false);
          }}
        />
      ) : null}

      <Alert type="info" showIcon message={t('strategy.experimentWorkspace.operationalAlert')} />
      <Alert type="warning" showIcon message={t('strategy.experimentWorkspace.regimeBoundaryNote')} />

      {error ? (
        <Alert
          type="error"
          showIcon
          message={getErrorMessage(error, t('strategy.experimentWorkspace.errors.loadWorkspaceFailed'))}
          action={
            <Button size="small" onClick={() => refetch()}>
              {t('strategy.experimentWorkspace.actions.retry')}
            </Button>
          }
        />
      ) : null}

      <ExperimentSubmitFormCard
        form={form}
        loading={loading}
        submitting={submitting}
        templates={templates}
        selectableAccounts={selectableAccounts}
        accountIdWatch={accountIdWatch}
        symbolInfos={symbolInfos}
        symbolsLoading={symbolsLoading}
        symbolsError={symbolsError}
        onRetrySymbols={retrySymbols}
        timeframeOptions={timeframeOptions}
        paramSpaceAdvancedWatch={paramSpaceAdvancedWatch}
        baseTemplateIdWatch={baseTemplateIdWatch}
        selectedTemplate={selectedTemplate}
        templateParamByKey={templateParamByKey}
        getParamKeySelectOptions={getParamKeySelectOptions}
        applyTemplateParamDefaults={applyTemplateParamDefaults}
        canAddMoreParamRows={canAddMoreParamRows}
        onFinish={handleSubmit}
      />

      <Card
        title={t('strategy.experimentWorkspace.cards.experimentList')}
        extra={(
          <Button size="small" onClick={() => refetch()} disabled={loading}>
            {t('strategy.experimentWorkspace.actions.refresh')}
          </Button>
        )}
      >
        <Table
          rowKey="id"
          size="small"
          loading={loading}
          dataSource={experiments}
          columns={experimentColumns}
          pagination={false}
          locale={experimentsTableLocale}
          rowClassName={(r) => r.id === selectedExperimentId ? 'ant-table-row-selected' : ''}
        />
      </Card>

      <ExperimentJobPipelineSteps events={jobEvents} experiment={selectedExperiment} />

      {selectedExperiment && (
        <div className="space-y-4">
          <ExperimentJobEventStreamCard jobId={selectedExperiment.jobId} events={jobEvents} defaultCollapsed={detailCardsDefaultCollapsed} />
          <ExperimentDetectedRegimeSnapshotCard experiment={selectedExperiment} defaultCollapsed={detailCardsDefaultCollapsed} />
          <ExperimentDetectedRegimeFeaturesCard experiment={selectedExperiment} defaultCollapsed={detailCardsDefaultCollapsed} />
        </div>
      )}

      <div ref={candidateCardRef}>
      <Card
        title={
          selectedExperiment
            ? t('strategy.experimentWorkspace.cards.candidateListWithId', { id: selectedExperiment.id })
            : t('strategy.experimentWorkspace.cards.candidateList')
        }
      >
        <Table
          rowKey="id"
          size="small"
          loading={candidateLoading}
          dataSource={candidates}
          columns={candidateColumns}
          pagination={false}
          scroll={{ x: 1280 }}
          expandable={{
            expandedRowRender: row => {
              const sc = row.scoreComponents;
              const plain =
                sc && typeof sc === 'object' && !Array.isArray(sc) ? (sc as Record<string, unknown>) : undefined;
              return <ExperimentScoreComponentsPanel components={plain} />;
            },
            rowExpandable: row => {
              const sc = row.scoreComponents;
              return Boolean(sc && typeof sc === 'object' && !Array.isArray(sc) && Object.keys(sc as object).length > 0);
            },
          }}
        />
      </Card>
      </div>
    </div>
  );
}

import { useCallback, useMemo, useState } from 'react';
import {
  Alert,
  Button,
  Card,
  Descriptions,
  Divider,
  message,
  Space,
  Spin,
  Table,
  Tabs,
  Tag,
  Typography,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { useNavigate, useParams } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { pythonStrategyApi } from '@/client/pythonStrategy';
import { strategyScheduleV2Api, strategyTemplateApi, type StrategyTemplate } from '@/client/strategy';
import { usePageQuery } from '@/hooks/usePageQuery';
import { getErrorMessage } from '@/utils/error';
import { formatDateTime } from '@/utils/date';
import { isFeatureEnabled } from '@/config/features';
import { scheduleHealthApi } from '@/client/scheduleHealth';
import ScheduleHealthModal from './components/ScheduleHealthModal';
import { DEFAULT_TEMPLATES } from './StrategyTemplatePage.defaults';
import { loadRunTitles } from './StrategyTemplatePage.utils';
import { formatScheduleDisplayTime } from './scheduleDisplayTime';

const { Title, Paragraph } = Typography;

function templateGroupForLink(tpl: StrategyTemplate): 'system' | 'user' {
  const tags = Array.isArray((tpl as any)?.tags) ? (tpl as any).tags : [];
  const id = String((tpl as any)?.id || '');
  const isSystem =
    Boolean((tpl as any)?.isSystem) || tags.includes('preset') || id.startsWith('default-');
  return isSystem ? 'system' : 'user';
}

function displayName(tpl: StrategyTemplate | undefined, t: (k: string) => string): string {
  if (!tpl) return '';
  const nk = (tpl as any)?.nameKey;
  if (typeof nk === 'string' && nk) return t(nk);
  return String((tpl as any)?.name || '');
}

function displayDescription(tpl: StrategyTemplate | undefined, t: (k: string) => string): string {
  if (!tpl) return '';
  const dk = (tpl as any)?.descriptionKey;
  if (typeof dk === 'string' && dk) return t(dk);
  return String((tpl as any)?.description || '');
}

type LifecycleData = {
  recentRuns: any[];
  schedulesForTpl: any[];
  runsTotal: number;
  schedulesTotal: number;
};

function runCreatedMs(r: any): number {
  const raw = r?.createdAt ?? r?.created_at;
  if (!raw) return 0;
  if (typeof raw === 'string' || raw instanceof Date) {
    const t = new Date(raw).getTime();
    return Number.isFinite(t) ? t : 0;
  }
  const sec = typeof raw?.seconds === 'bigint' ? Number(raw.seconds) : Number(raw?.seconds ?? 0);
  return sec > 0 ? sec * 1000 : 0;
}

export default function StrategyTemplateAnchorPage() {
  const { t } = useTranslation();
  const { templateId } = useParams();
  const navigate = useNavigate();

  const loadAnchor = useCallback(async (): Promise<StrategyTemplate> => {
    const id = String(templateId || '').trim();
    if (!id) throw new Error('missing template id');
    try {
      return (await strategyTemplateApi.get(id)) as StrategyTemplate;
    } catch {
      const list = ((await strategyTemplateApi.list()) as StrategyTemplate[]) || [];
      const hit = list.find((x) => String((x as any)?.id) === id);
      if (hit) return hit;
      const def = (DEFAULT_TEMPLATES || []).find((x) => String(x?.id) === id);
      if (def) return def as StrategyTemplate;
      throw new Error('not found');
    }
  }, [templateId]);

  const { data: tpl, loading, error, refetch } = usePageQuery(loadAnchor);

  const loadLifecycle = useCallback(async (): Promise<LifecycleData> => {
    const tid = String(templateId || '').trim();
    if (!tid) return { recentRuns: [], schedulesForTpl: [], runsTotal: 0, schedulesTotal: 0 };
    const titles = loadRunTitles();
    const [runsResp, schedulesRaw] = await Promise.all([
      pythonStrategyApi.listBacktestRuns({ limit: 100, offset: 0 }),
      strategyScheduleV2Api.list(),
    ]);
    const allRuns = ((runsResp as any)?.runs || []).map((r: any) => ({
      ...r,
      templateId: r.templateId || r.template_id,
      title: titles[String(r?.id || '')] || '',
    }));
    const forTpl = allRuns.filter((r: any) => String(r?.templateId || '') === tid);
    forTpl.sort((a, b) => runCreatedMs(b) - runCreatedMs(a));
    const schList = ((schedulesRaw as any[]) || []).filter(
      (s: any) => String(s?.templateId || s?.template_id || '') === tid,
    );
    return {
      recentRuns: forTpl.slice(0, 5),
      schedulesForTpl: schList.slice(0, 8),
      runsTotal: forTpl.length,
      schedulesTotal: schList.length,
    };
  }, [templateId]);

  const {
    data: life,
    loading: lifeLoading,
    error: lifeError,
    refetch: refetchLife,
  } = usePageQuery(loadLifecycle);

  const group = useMemo(() => (tpl ? templateGroupForLink(tpl) : 'user'), [tpl]);
  const id = String((tpl as any)?.id || templateId || '');

  const templatesHref = useMemo(() => {
    const enc = encodeURIComponent(id);
    return `/strategy/templates?group=${group}&templateId=${enc}`;
  }, [group, id]);

  const schedulesHref = useMemo(() => {
    const enc = encodeURIComponent(id);
    return `/strategy/schedules?templateId=${enc}`;
  }, [id]);

  const experimentsHref = useMemo(() => {
    const enc = encodeURIComponent(id);
    return `/strategy/experiments?templateId=${enc}`;
  }, [id]);

  const [healthOpen, setHealthOpen] = useState(false);
  const [healthLoading, setHealthLoading] = useState(false);
  const [healthTarget, setHealthTarget] = useState<any | null>(null);
  const [healthSummary, setHealthSummary] = useState<any | null>(null);

  const loadScheduleHealth = useCallback(
    async (row: any) => {
      if (!row?.id) return;
      setHealthLoading(true);
      try {
        setHealthSummary(await scheduleHealthApi.getScheduleHealth(String(row.id)));
      } catch (e: unknown) {
        const err = e as { message?: string };
        message.error(err?.message || t('strategy.schedules.health.messages.loadFailed'));
        setHealthSummary(null);
      } finally {
        setHealthLoading(false);
      }
    },
    [t],
  );

  const runColumns: ColumnsType<any> = useMemo(
    () => [
      {
        title: t('strategy.workspace.templateAnchor.colRunTitle'),
        key: 'title',
        ellipsis: true,
        render: (_: unknown, r: any) =>
          String(r?.title || '').trim() || String(r?.id || '').slice(0, 12) || '—',
      },
      {
        title: t('strategy.workspace.templateAnchor.colRunStatus'),
        dataIndex: 'status',
        key: 'status',
        width: 110,
        render: (s: string) => s || '—',
      },
      {
        title: t('strategy.workspace.templateAnchor.colRunCreated'),
        key: 'created',
        width: 168,
        render: (_: unknown, r: any) => formatDateTime(r?.createdAt || r?.created_at),
      },
      {
        title: t('strategy.workspace.templateAnchor.colRunAction'),
        key: 'act',
        width: 120,
        render: (_: unknown, r: any) => {
          const rid = String(r?.id || '');
          if (!rid) return null;
          return (
            <Button
              type="link"
              size="small"
              onClick={() =>
                navigate(`${templatesHref}&runId=${encodeURIComponent(rid)}`)
              }
            >
              {t('strategy.workspace.templateAnchor.openRun')}
            </Button>
          );
        },
      },
    ],
    [t, navigate, templatesHref],
  );

  const scheduleColumns: ColumnsType<any> = useMemo(
    () => [
      {
        title: t('strategy.workspace.templateAnchor.colScheduleName'),
        dataIndex: 'name',
        key: 'name',
        ellipsis: true,
      },
      {
        title: t('strategy.schedules.table.status'),
        dataIndex: 'isActive',
        key: 'isActive',
        width: 100,
        render: (v: boolean | undefined) =>
          v ? t('strategy.schedules.status.running') : t('strategy.schedules.status.disabled'),
      },
      {
        title: t('strategy.workspace.templateAnchor.colScheduleHealth'),
        key: 'health',
        width: 110,
        render: (_: unknown, row: any) => {
          const sid = String(row?.id || '');
          if (!sid) return null;
          return (
            <Button
              type="link"
              size="small"
              onClick={() => {
                setHealthTarget(row);
                setHealthOpen(true);
                void loadScheduleHealth(row);
              }}
            >
              {t('strategy.schedules.actions.healthCheck')}
            </Button>
          );
        },
      },
      {
        title: t('strategy.schedules.actions.logs'),
        key: 'logs',
        width: 100,
        render: (_: unknown, row: any) => {
          const sid = String(row?.id || '');
          if (!sid) return null;
          return (
            <Button type="link" size="small" onClick={() => navigate(`/strategy/schedules/${encodeURIComponent(sid)}/logs`)}>
              {t('strategy.schedules.actions.logs')}
            </Button>
          );
        },
      },
    ],
    [t, navigate, loadScheduleHealth],
  );

  const tags = useMemo(() => {
    const raw = Array.isArray((tpl as any)?.tags) ? (tpl as any).tags : [];
    return (raw as string[]).filter(Boolean);
  }, [tpl]);

  if (!templateId?.trim()) {
    return (
      <Alert type="warning" showIcon message={t('strategy.workspace.templateAnchor.notFound')} />
    );
  }

  if (loading) {
    return (
      <div className="flex justify-center py-16">
        <Spin size="large" />
      </div>
    );
  }

  if (error || !tpl) {
    return (
      <Space orientation="vertical" style={{ width: '100%' }}>
        <Alert
          type="error"
          showIcon
          message={getErrorMessage(error, t('strategy.workspace.templateAnchor.loadError'))}
          action={
            <Button size="small" onClick={() => refetch()}>
              {t('common.refresh')}
            </Button>
          }
        />
        <Button onClick={() => navigate('/strategy/templates')}>{t('common.back')}</Button>
      </Space>
    );
  }

  const isPreset = id.startsWith('default-');

  return (
    <div style={{ paddingBottom: 24 }}>
      <Space orientation="vertical" size="middle" style={{ width: '100%' }}>
        <div>
          <Title level={4} style={{ marginBottom: 4 }}>
            {displayName(tpl, t)}
          </Title>
          <Paragraph type="secondary" style={{ marginBottom: 0 }}>
            {t('strategy.workspace.templateAnchor.pageSubtitle')}
          </Paragraph>
        </div>

        {isPreset ? (
          <Alert type="info" showIcon message={t('strategy.workspace.templateAnchor.presetHint')} />
        ) : null}

        <Card>
          <Tabs
            items={[
              {
                key: 'overview',
                label: t('strategy.workspace.templateAnchor.tabs.overview'),
                children: (
                  <Space orientation="vertical" size="middle" style={{ width: '100%' }}>
                    <Paragraph style={{ marginBottom: 0 }}>
                      {t('strategy.workspace.templateAnchor.summaryIntro')}
                    </Paragraph>
                    <Descriptions bordered size="small" column={1}>
                      <Descriptions.Item label={t('strategy.workspace.templateAnchor.idLabel')}>
                        <Typography.Text code>{id}</Typography.Text>
                      </Descriptions.Item>
                      <Descriptions.Item label={t('strategy.templates.table.description')}>
                        {displayDescription(tpl, t) || '—'}
                      </Descriptions.Item>
                      <Descriptions.Item label={t('strategy.templates.table.tags')}>
                        {tags.length ? (
                          <Space size={[4, 4]} wrap>
                            {tags.map((tag) => (
                              <Tag key={tag}>{tag}</Tag>
                            ))}
                          </Space>
                        ) : (
                          '—'
                        )}
                      </Descriptions.Item>
                      <Descriptions.Item label={t('strategy.templates.table.useCount')}>
                        {Number((tpl as any)?.useCount ?? 0)}
                      </Descriptions.Item>
                    </Descriptions>

                    <Space style={{ width: '100%', justifyContent: 'space-between' }} align="center">
                      <Typography.Text strong>
                        {t('strategy.workspace.templateAnchor.lifecycleTitle')}
                      </Typography.Text>
                      <Button size="small" loading={lifeLoading} onClick={() => refetchLife()}>
                        {t('common.refresh')}
                      </Button>
                    </Space>
                    {lifeError ? (
                      <Alert
                        type="warning"
                        showIcon
                        message={getErrorMessage(lifeError, t('common.loadingFailed'))}
                      />
                    ) : null}

                    <Card size="small" title={t('strategy.workspace.templateAnchor.recentBacktestsTitle')}>
                      {lifeLoading && !(life?.recentRuns?.length) ? (
                        <Spin />
                      ) : (life?.recentRuns || []).length === 0 ? (
                        <Typography.Text type="secondary">
                          {t('strategy.workspace.templateAnchor.recentBacktestsEmpty')}
                        </Typography.Text>
                      ) : (
                        <>
                          <Table
                            size="small"
                            pagination={false}
                            rowKey={(r) => String((r as any)?.id || '')}
                            dataSource={life?.recentRuns || []}
                            columns={runColumns}
                          />
                          <Typography.Paragraph type="secondary" style={{ marginBottom: 0, marginTop: 8 }}>
                            {t('strategy.workspace.templateAnchor.recentBacktestsMore', {
                              total: life?.runsTotal ?? 0,
                            })}
                          </Typography.Paragraph>
                        </>
                      )}
                    </Card>

                    <Card size="small" title={t('strategy.workspace.templateAnchor.schedulesTitle')}>
                      {lifeLoading && !(life?.schedulesForTpl?.length) ? (
                        <Spin />
                      ) : (life?.schedulesForTpl || []).length === 0 ? (
                        <Typography.Text type="secondary">
                          {t('strategy.workspace.templateAnchor.schedulesEmpty')}
                        </Typography.Text>
                      ) : (
                        <>
                          <Table
                            size="small"
                            pagination={false}
                            rowKey={(r) => String((r as any)?.id || '')}
                            dataSource={life?.schedulesForTpl || []}
                            columns={scheduleColumns}
                          />
                          <Typography.Paragraph type="secondary" style={{ marginBottom: 0, marginTop: 8 }}>
                            {t('strategy.workspace.templateAnchor.schedulesMore', {
                              shown: life?.schedulesForTpl?.length ?? 0,
                              total: life?.schedulesTotal ?? 0,
                            })}
                          </Typography.Paragraph>
                          <Button type="link" size="small" style={{ paddingLeft: 0 }} onClick={() => navigate(schedulesHref)}>
                            {t('strategy.workspace.templateAnchor.goSchedules')}
                          </Button>
                        </>
                      )}
                    </Card>
                  </Space>
                ),
              },
              {
                key: 'shortcuts',
                label: t('strategy.workspace.templateAnchor.tabs.shortcuts'),
                children: (
                  <Space orientation="vertical" style={{ width: '100%' }} size="middle">
                    <div>
                      <Typography.Text strong>{t('strategy.workspace.templateAnchor.taskFlowTitle')}</Typography.Text>
                      <Paragraph type="secondary" style={{ marginBottom: 0, marginTop: 4 }}>
                        {t('strategy.workspace.templateAnchor.taskFlowIntro')}
                      </Paragraph>
                    </div>
                    <Button type="primary" block onClick={() => navigate(templatesHref)}>
                      {t('strategy.workspace.templateAnchor.goTemplates')}
                    </Button>
                    {isFeatureEnabled('strategy_experiment') ? (
                      <Button block onClick={() => navigate(experimentsHref)}>
                        {t('strategy.workspace.templateAnchor.shortcutExperiments')}
                      </Button>
                    ) : null}
                    {isFeatureEnabled('market_regime') ? (
                      <Button block onClick={() => navigate('/strategy/market-regime')}>
                        {t('strategy.workspace.templateAnchor.shortcutMarketRegime')}
                      </Button>
                    ) : null}
                    {isFeatureEnabled('strategy_asset') ? (
                      <Button block onClick={() => navigate('/strategy/assets')}>
                        {t('strategy.workspace.templateAnchor.shortcutAssets')}
                      </Button>
                    ) : null}
                    <Divider style={{ margin: '8px 0' }} />
                    <Button block onClick={() => navigate(schedulesHref)}>
                      {t('strategy.workspace.templateAnchor.goSchedules')}
                    </Button>
                    <Button type="link" block onClick={() => navigate('/strategy/schedules')}>
                      {t('strategy.workspace.templateAnchor.goSchedulesAll')}
                    </Button>
                  </Space>
                ),
              },
            ]}
          />
        </Card>
      </Space>

      <ScheduleHealthModal
        open={healthOpen}
        target={healthTarget}
        loading={healthLoading}
        summary={healthSummary}
        onRefresh={() => {
          if (healthTarget) void loadScheduleHealth(healthTarget);
        }}
        onClose={() => {
          setHealthOpen(false);
          setHealthTarget(null);
          setHealthSummary(null);
        }}
        formatTime={formatScheduleDisplayTime}
      />
    </div>
  );
}

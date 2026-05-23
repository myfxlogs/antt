import { Button, Popconfirm, Popover, Space, Tag, Typography } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import type { TFunction } from 'i18next';
import type { NavigateFunction } from 'react-router-dom';
import type { StrategyExperiment, StrategyExperimentCandidate } from '@/client/strategyExperiment';
import { DeleteOutlined } from '@ant-design/icons';

const { Text, Paragraph } = Typography;

export function buildExperimentColumns(params: {
  t: TFunction;
  accountLabelById: Map<string, string>;
  cancelExperiment: (id: string) => void | Promise<void>;
  cancelingId: string;
  localizeSearchMethodCell: (v: string) => string;
  localizeObjectiveCell: (v: string) => string;
  setSelectedExperimentId: (id: string) => void;
  deleteExperiment?: (experimentId: string) => void | Promise<void>;
  deletingRunId?: string;
}): ColumnsType<StrategyExperiment> {
  const {
    t,
    accountLabelById,
    cancelExperiment,
    cancelingId,
    localizeSearchMethodCell,
    localizeObjectiveCell,
    setSelectedExperimentId,
    deleteExperiment,
    deletingRunId,
  } = params;

  return [
    {
      title: t('strategy.experimentWorkspace.experimentColumns.status'),
      dataIndex: 'status',
      render: (v: string) => {
        const u = String(v || '').toUpperCase();
        let c: string = 'blue';
        if (u === 'SUCCEEDED') c = 'success';
        else if (u === 'FAILED' || u === 'CANCELLED') c = 'error';
        else if (u === 'RUNNING') c = 'processing';
        else if (u === 'QUEUED') c = 'warning';
        return <Tag color={c}>{v}</Tag>;
      },
    },
    {
      title: t('strategy.experimentWorkspace.experimentColumns.account'),
      dataIndex: 'accountId',
      ellipsis: true,
      width: 160,
      render: (id: string) => <Text ellipsis={{ tooltip: true }}>{accountLabelById.get(String(id || '')) || id || '—'}</Text>,
    },
    { title: t('strategy.experimentWorkspace.experimentColumns.symbol'), dataIndex: 'symbol', width: 100 },
    { title: t('strategy.experimentWorkspace.experimentColumns.timeframe'), dataIndex: 'timeframe', width: 90 },
    {
      title: t('strategy.experimentWorkspace.experimentColumns.searchMethod'),
      dataIndex: 'searchMethod',
      render: (v: string) => localizeSearchMethodCell(String(v)),
    },
    { title: t('strategy.experimentWorkspace.experimentColumns.maxCandidates'), dataIndex: 'maxCandidates' },
    {
      title: t('strategy.experimentWorkspace.experimentColumns.objective'),
      dataIndex: 'objective',
      render: (v: string) => localizeObjectiveCell(String(v)),
    },
    { title: t('strategy.experimentWorkspace.experimentColumns.job'), dataIndex: 'jobId', ellipsis: true },
    {
      title: t('strategy.experimentWorkspace.experimentColumns.operations'),
      render: (_, row) => {
        const st = String(row.status || '').toUpperCase();
        const canCancel = st === 'QUEUED' || st === 'RUNNING';
        return (
          <Space size="small" wrap>
            <Button size="small" onClick={() => setSelectedExperimentId(row.id)}>
              {t('strategy.experimentWorkspace.experimentColumns.viewCandidates')}
            </Button>
            {canCancel ? (
              <Button
                size="small"
                danger
                loading={cancelingId === row.id}
                onClick={() => void cancelExperiment(row.id)}
              >
                {t('strategy.experimentWorkspace.experimentColumns.cancel')}
              </Button>
            ) : null}
            {deleteExperiment ? (
              <Popconfirm
                title={t('strategy.experimentWorkspace.messages.deleteExperimentConfirm')}
                onConfirm={() => void deleteExperiment(row.id)}
                okText={t('strategy.experimentWorkspace.messages.deleteOk')}
                cancelText={t('strategy.experimentWorkspace.messages.deleteCancel')}
                overlayStyle={{ maxWidth: 360 }}
                getPopupContainer={() => document.body}
              >
                <Button
                  size="small"
                  danger
                  icon={<DeleteOutlined />}
                  loading={deletingRunId === row.id}
                />
              </Popconfirm>
            ) : null}
          </Space>
        );
      },
    },
  ];
}

export function buildCandidateColumns(params: {
  t: TFunction;
  navigate: NavigateFunction;
  promote: (c: StrategyExperimentCandidate) => void | Promise<void>;
  selectedExperiment: StrategyExperiment | undefined;
  deleteCandidate?: (candidateId: string) => void | Promise<void>;
  deletingRunId?: string;
}): ColumnsType<StrategyExperimentCandidate> {
  const { t, navigate, promote, selectedExperiment, deleteCandidate, deletingRunId } = params;
  const tplId = String(selectedExperiment?.baseTemplateId || '').trim();

  const renderLongText = (text: string | undefined | null) => {
    if (!text) return <Text type="secondary">—</Text>;
    if (text.length <= 60) return <Text>{text}</Text>;
    return (
      <Popover
        content={<div style={{ maxWidth: 420, whiteSpace: 'pre-wrap', wordBreak: 'break-word' }}>{text}</div>}
        trigger="click"
        title={t('strategy.experimentWorkspace.candidateColumns.summary')}
      >
        <Paragraph
          ellipsis={{ rows: 2 }}
          style={{ marginBottom: 0, cursor: 'pointer', maxWidth: 200 }}
        >
          {text}
        </Paragraph>
      </Popover>
    );
  };

  return [
    { title: t('strategy.experimentWorkspace.candidateColumns.rank'), dataIndex: 'rank', width: 72 },
    {
      title: t('strategy.experimentWorkspace.candidateColumns.grade'),
      dataIndex: 'grade',
      width: 72,
      render: v => <Tag color={v === 'A' ? 'gold' : v === 'B' ? 'blue' : 'default'}>{v}</Tag>,
    },
    {
      title: t('strategy.experimentWorkspace.candidateColumns.score'),
      dataIndex: 'score',
      width: 88,
      render: v => Number(v).toFixed(1),
    },
    {
      title: t('strategy.experimentWorkspace.candidateColumns.backtestRun'),
      dataIndex: 'backtestRunId',
      width: 148,
      render: (id: string, _row) => {
        const runId = String(id || '');
        if (!runId) return <Text type="secondary">—</Text>;
        return (
          <Text code copyable={{ text: runId }} style={{ fontSize: 12 }}>{runId.slice(0, 12)}…</Text>
        );
      },
    },
    {
      title: t('strategy.experimentWorkspace.candidateColumns.regimeFit'),
      dataIndex: 'scoreComponents',
      width: 96,
      render: (v: Record<string, unknown> | undefined) => {
        const rf = v?.regime_fit;
        if (typeof rf === 'number') return <Tag color={rf > 50 ? 'green' : rf > 30 ? 'orange' : 'red'}>{rf.toFixed(0)}</Tag>;
        return <Tag>{t('strategy.experimentWorkspace.candidateColumns.dash')}</Tag>;
      },
    },
    {
      title: t('strategy.experimentWorkspace.candidateColumns.parameters'),
      dataIndex: 'parameters',
      render: v => <Text code>{JSON.stringify(v)}</Text>,
    },
    {
      title: t('strategy.experimentWorkspace.candidateColumns.summary'),
      dataIndex: 'summary',
      width: 180,
      render: (v: string) => renderLongText(v),
    },
    {
      title: t('strategy.experimentWorkspace.candidateColumns.recommendation'),
      dataIndex: 'recommendation',
      width: 180,
      render: (v: string) => renderLongText(v),
    },
    {
      title: t('strategy.experimentWorkspace.candidateColumns.operations'),
      width: 220,
      render: (_, row) => (
        <Space wrap size="small">
          <Button
            size="small"
            disabled={!row.backtestRunId || !tplId}
            onClick={() =>
              navigate(
                `/strategy/templates?templateId=${encodeURIComponent(tplId)}&runId=${encodeURIComponent(String(row.backtestRunId))}`,
              )
            }
          >
            {t('strategy.experimentWorkspace.viewBacktestRun')}
          </Button>
          <Button size="small" type="primary" onClick={() => void promote(row)}>
            {t('strategy.experimentWorkspace.candidateColumns.generateDraft')}
          </Button>
          {deleteCandidate ? (
            <Popconfirm
              title={t('strategy.experimentWorkspace.messages.deleteCandidateConfirm')}
              onConfirm={() => void deleteCandidate(row.id)}
              okText={t('strategy.experimentWorkspace.messages.deleteOk')}
              cancelText={t('strategy.experimentWorkspace.messages.deleteCancel')}
              overlayStyle={{ maxWidth: 360 }} getPopupContainer={() => document.body}
            >
              <Button
                size="small"
                danger
                icon={<DeleteOutlined />}
                loading={deletingRunId === row.id}
              />
            </Popconfirm>
          ) : null}
        </Space>
      ),
    },
  ];
}

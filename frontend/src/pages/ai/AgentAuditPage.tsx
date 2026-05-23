import { useCallback, useEffect, useMemo, useState } from 'react';
import { Button, Card, Select, Space, Table, Typography, message } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { useTranslation } from 'react-i18next';
import { agentGatewayApi, type AgentAuditEntry, type AgentToken } from '@/client/agentGateway';
import { formatDateTime } from '@/utils/date';
import { ProductComplianceBanner } from '@/components/product/ProductComplianceBanner';

export default function AgentAuditPage() {
  const { t } = useTranslation();
  const [tokens, setTokens] = useState<AgentToken[]>([]);
  const [filterId, setFilterId] = useState<string>('');
  const [rows, setRows] = useState<AgentAuditEntry[]>([]);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    let cancelled = false;
    agentGatewayApi
      .listTokens()
      .then((list) => {
        if (!cancelled) setTokens(list);
      })
      .catch(() => {
        /* ignore */
      });
    return () => {
      cancelled = true;
    };
  }, []);

  useEffect(() => {
    let cancelled = false;
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setLoading(true);
    agentGatewayApi
      .listAuditLogs({
        tokenId: filterId || undefined,
        limit: 100,
        offset: 0,
      })
      .then((list) => {
        if (!cancelled) setRows(list);
      })
      .catch((e: unknown) => {
        if (!cancelled) message.error(String((e as { message?: string })?.message || e));
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [filterId]);

  const loadAudit = useCallback(async () => {
    setLoading(true);
    try {
      const list = await agentGatewayApi.listAuditLogs({
        tokenId: filterId || undefined,
        limit: 100,
        offset: 0,
      });
      setRows(list);
    } catch (e: unknown) {
      message.error(String((e as { message?: string })?.message || e));
    } finally {
      setLoading(false);
    }
  }, [filterId]);

  const tokenOpts = useMemo(
    () => [
      { value: '', label: t('ai.agentAudit.filterAll') },
      ...tokens.map((x) => ({ value: x.id, label: `${x.name} (${x.tokenPrefix})` })),
    ],
    [tokens, t],
  );

  const columns: ColumnsType<AgentAuditEntry> = useMemo(
    () => [
      { title: t('ai.agentAudit.columns.createdAt'), key: 't', width: 180, render: (_: unknown, r) => formatDateTime(r.createdAt) },
      { title: t('ai.agentAudit.columns.toolName'), dataIndex: 'toolName', key: 'toolName', ellipsis: true, width: 200 },
      { title: t('ai.agentAudit.columns.status'), dataIndex: 'status', key: 'status', width: 90 },
      { title: t('ai.agentAudit.columns.errorCode'), dataIndex: 'errorCode', key: 'errorCode', width: 140, ellipsis: true },
      { title: t('ai.agentAudit.columns.scopeUsed'), dataIndex: 'scopeUsed', key: 'scopeUsed', width: 120, ellipsis: true },
      {
        title: t('ai.agentAudit.columns.requestHash'),
        dataIndex: 'requestHash',
        key: 'requestHash',
        ellipsis: true,
        render: (v: string) => (v && v.length > 18 ? `${v.slice(0, 10)}…${v.slice(-6)}` : v || '—'),
      },
      { title: t('ai.agentAudit.columns.durationMs'), dataIndex: 'durationMs', key: 'durationMs', width: 100 },
      { title: t('ai.agentAudit.columns.rpc'), key: 'rpc', ellipsis: true, render: (_: unknown, r) => `${r.rpcService}/${r.rpcMethod}` },
    ],
    [t],
  );

  return (
    <div style={{ padding: '0 0 16px', maxWidth: 1200 }}>
      <ProductComplianceBanner />
      <Typography.Title level={4} style={{ marginTop: 0 }}>
        {t('ai.agentAudit.title')}
      </Typography.Title>
      <Typography.Paragraph type="secondary">{t('ai.agentAudit.intro')}</Typography.Paragraph>
      <Card
        title={t('ai.agentAudit.cardTitle')}
        extra={
          <Space>
            <Select
              style={{ minWidth: 220 }}
              options={tokenOpts}
              value={filterId}
              onChange={(v) => setFilterId(String(v))}
              showSearch
              optionFilterProp="label"
            />
            <Button onClick={() => void loadAudit()} loading={loading}>
              {t('common.refresh')}
            </Button>
          </Space>
        }
      >
        <Table rowKey="id" loading={loading} dataSource={rows} columns={columns} pagination={{ pageSize: 20 }} />
      </Card>
    </div>
  );
}

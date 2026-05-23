import { useMemo } from 'react';
import { Alert, Card, Collapse, Space, Table, Tag, Typography } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { useTranslation } from 'react-i18next';
import { ProductComplianceBanner } from '@/components/product/ProductComplianceBanner';

type McpRow = {
  key: string;
  toolId: string;
  scopes: string;
  writes: string;
  longJob: string;
  trading: string;
  connectHint: string;
};

export default function McpToolsPage() {
  const { t } = useTranslation();

  const data: McpRow[] = useMemo(
    () => [
      {
        key: '1',
        toolId: 'market.get_kline',
        scopes: 'R',
        writes: 'no',
        longJob: 'no',
        trading: 'no',
        connectHint: 'MarketService (K 线类 Unary)',
      },
      {
        key: '2',
        toolId: 'market.detect_regime',
        scopes: 'R',
        writes: 'no',
        longJob: 'no',
        trading: 'no',
        connectHint: 'MarketRegimeService.DetectMarketRegime',
      },
      {
        key: '3',
        toolId: 'strategy.list_templates',
        scopes: 'R',
        writes: 'no',
        longJob: 'no',
        trading: 'no',
        connectHint: 'StrategyService 列表',
      },
      {
        key: '4',
        toolId: 'strategy.get_template',
        scopes: 'R',
        writes: 'no',
        longJob: 'no',
        trading: 'no',
        connectHint: 'StrategyService.Get',
      },
      {
        key: '5',
        toolId: 'strategy.validate_draft',
        scopes: 'W',
        writes: 'no',
        longJob: 'no',
        trading: 'no',
        connectHint: 'StrategyIdeService / CodeAssist.ValidateStrategyExtended',
      },
      {
        key: '6',
        toolId: 'backtest.start_run',
        scopes: 'B',
        writes: 'yes',
        longJob: 'yes',
        trading: 'no',
        connectHint: 'PythonStrategyService 提交 Job + SSE 订阅',
      },
      {
        key: '7',
        toolId: 'backtest.get_result',
        scopes: 'R',
        writes: 'no',
        longJob: 'no',
        trading: 'no',
        connectHint: 'PythonStrategyService 读取回测结果',
      },
      {
        key: '8',
        toolId: 'experiment.submit',
        scopes: 'B',
        writes: 'yes',
        longJob: 'yes',
        trading: 'no',
        connectHint: 'StrategyExperimentService + JobService.SubscribeJob (SSE)',
      },
      {
        key: '9',
        toolId: 'experiment.get_candidates',
        scopes: 'R',
        writes: 'no',
        longJob: 'no',
        trading: 'no',
        connectHint: 'StrategyExperimentService.ListExperimentCandidates',
      },
    ],
    [],
  );

  const userColumns: ColumnsType<McpRow> = useMemo(
    () => [
      { title: t('ai.agentMcp.columns.toolId'), dataIndex: 'toolId', key: 'toolId', render: (v: string) => <Tag color="blue">{v}</Tag> },
      { title: t('ai.agentMcp.columns.scopes'), dataIndex: 'scopes', key: 'scopes' },
      { title: t('ai.agentMcp.columns.writes'), dataIndex: 'writes', key: 'writes' },
      { title: t('ai.agentMcp.columns.longJob'), dataIndex: 'longJob', key: 'longJob' },
      { title: t('ai.agentMcp.columns.trading'), dataIndex: 'trading', key: 'trading' },
    ],
    [t],
  );

  const diagColumns: ColumnsType<McpRow> = useMemo(
    () => [
      { title: t('ai.agentMcp.columns.toolId'), dataIndex: 'toolId', key: 'toolId', render: (v: string) => <Tag>{v}</Tag> },
      { title: t('ai.agentMcp.columns.connectHint'), dataIndex: 'connectHint', key: 'connectHint', ellipsis: true },
    ],
    [t],
  );

  return (
    <div style={{ padding: '0 0 16px', maxWidth: 1200 }}>
      <ProductComplianceBanner />
      <Typography.Title level={4} style={{ marginTop: 0 }}>
        {t('ai.agentMcp.title')}
      </Typography.Title>
      <Typography.Paragraph type="secondary">{t('ai.agentMcp.intro')}</Typography.Paragraph>
      <Space orientation="vertical" size="middle" style={{ width: '100%' }}>
        <Alert type="warning" showIcon title={t('product.ai.notAdviceShort')} />
        <Alert type="info" showIcon title={t('ai.agentMcp.docHint')} />
        <Card title={t('ai.agentMcp.tableTitle')}>
          <Table rowKey="key" pagination={false} columns={userColumns} dataSource={data} size="small" />
          <Collapse
            className="mt-3"
            items={[
              {
                key: 'diag',
                label: t('product.mcp.diagnosticPanel'),
                children: (
                  <Space orientation="vertical" size="small" style={{ width: '100%' }}>
                    <Typography.Text type="secondary">{t('product.mcp.diagnosticHint')}</Typography.Text>
                    <Table rowKey="key" pagination={false} columns={diagColumns} dataSource={data} size="small" />
                  </Space>
                ),
              },
            ]}
          />
        </Card>
      </Space>
    </div>
  );
}

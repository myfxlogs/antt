import { useCallback, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Alert, Button, Card, Form, Input, Select, Space, Table, Tag, Typography } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { strategyApi, type StrategyTemplate } from '@/client/strategy';
import { strategyAssetApi, type StrategyAsset } from '@/client/strategyAsset';
import { usePageQuery } from '@/hooks/usePageQuery';
import { getErrorMessage } from '@/utils/error';
import { showError, showSuccess } from '@/utils/message';
import { ProductComplianceBanner } from '@/components/product/ProductComplianceBanner';

const { Text, Title } = Typography;

const ASSET_PLAYBOOK_LS = 'anttrader.strategy.assets.playbook.v1.dismissed';

type AssetPageData = { templates: StrategyTemplate[]; assets: StrategyAsset[] };

export default function StrategyAssetPage() {
  const { t } = useTranslation();
  const [form] = Form.useForm();
  const [playbookOpen, setPlaybookOpen] = useState(() => {
    if (typeof window === 'undefined') return true;
    try {
      return !localStorage.getItem(ASSET_PLAYBOOK_LS);
    } catch {
      return true;
    }
  });
  const [submitting, setSubmitting] = useState(false);

  const loadData = useCallback(
    (): Promise<AssetPageData> =>
      Promise.all([strategyApi.listTemplates(), strategyAssetApi.list()]).then(([templates, assets]) => ({
        templates,
        assets,
      })),
    [],
  );

  const { data, loading, error, refetch } = usePageQuery(loadData);
  const templates = data?.templates ?? [];
  const assets = data?.assets ?? [];

  const submit = async (values: { sourceTemplateId: string; name: string; description: string; visibility: string }) => {
    setSubmitting(true);
    try {
      await strategyAssetApi.submitReview(values);
      showSuccess(t('strategy.assetWorkspace.messages.submitSuccess'));
      form.resetFields();
      refetch();
    } catch (e) {
      showError(getErrorMessage(e, t('strategy.assetWorkspace.messages.submitFailed')));
    } finally {
      setSubmitting(false);
    }
  };

  const clone = useCallback(
    async (row: StrategyAsset) => {
      try {
        const cloneName = t('strategy.assetWorkspace.cloneDraftName', { name: row.name });
        const res = await strategyAssetApi.clone(row.id, cloneName);
        showSuccess(t('strategy.assetWorkspace.messages.cloneSuccess', { templateId: res.templateId }));
        refetch();
      } catch (e) {
        showError(getErrorMessage(e, t('strategy.assetWorkspace.messages.cloneFailed')));
      }
    },
    [t, refetch],
  );

  const columns: ColumnsType<StrategyAsset> = useMemo(
    () => [
      { title: t('strategy.assetWorkspace.columns.name'), dataIndex: 'name' },
      {
        title: t('strategy.assetWorkspace.columns.visibility'),
        dataIndex: 'visibility',
        render: (v: string) => <Tag>{v}</Tag>,
      },
      {
        title: t('strategy.assetWorkspace.columns.reviewStatus'),
        dataIndex: 'reviewStatus',
        render: (v: string) => <Tag color={v === 'approved' ? 'green' : 'blue'}>{v}</Tag>,
      },
      { title: t('strategy.assetWorkspace.columns.cloneCount'), dataIndex: 'cloneCount' },
      { title: t('strategy.assetWorkspace.columns.version'), dataIndex: 'latestVersion' },
      { title: t('strategy.assetWorkspace.columns.description'), dataIndex: 'description', ellipsis: true },
      {
        title: t('strategy.assetWorkspace.columns.actions'),
        render: (_, row) => (
          <Button size="small" onClick={() => void clone(row)}>
            {t('strategy.assetWorkspace.actions.cloneDraft')}
          </Button>
        ),
      },
    ],
    [t, clone],
  );

  return (
    <div className="space-y-4 max-w-[1400px] mx-auto px-2 sm:px-4">
      <ProductComplianceBanner />
      <div>
        <Title level={3}>{t('strategy.assetWorkspace.pageTitle')}</Title>
        <Text type="secondary">{t('strategy.assetWorkspace.pageSubtitle')}</Text>
      </div>
      {playbookOpen ? (
        <Alert
          type="info"
          showIcon
          closable
          message={t('strategy.assetWorkspace.playbook.title')}
          description={t('strategy.assetWorkspace.playbook.body')}
          onClose={() => {
            try {
              localStorage.setItem(ASSET_PLAYBOOK_LS, '1');
            } catch {
              /* ignore */
            }
            setPlaybookOpen(false);
          }}
        />
      ) : null}
      {error ? (
        <Alert
          type="error"
          showIcon
          message={getErrorMessage(error, t('strategy.assetWorkspace.messages.loadFailed'))}
          action={
            <Button size="small" onClick={() => refetch()}>
              {t('strategy.assetWorkspace.actions.retry')}
            </Button>
          }
        />
      ) : null}
      <Card title={t('strategy.assetWorkspace.cards.submitAsset')}>
        <Form form={form} layout="vertical" onFinish={submit} initialValues={{ visibility: 'private' }}>
          <Form.Item
            name="sourceTemplateId"
            label={t('strategy.assetWorkspace.fields.sourceTemplate')}
            rules={[{ required: true, message: t('strategy.assetWorkspace.validation.selectSourceTemplate') }]}
          >
            <Select
              loading={loading}
              disabled={loading}
              options={templates.map((tm) => ({ value: tm.id, label: tm.name || tm.id }))}
            />
          </Form.Item>
          <Form.Item
            name="name"
            label={t('strategy.assetWorkspace.fields.assetName')}
            rules={[{ required: true, message: t('strategy.assetWorkspace.validation.enterAssetName') }]}
          >
            <Input disabled={loading} />
          </Form.Item>
          <Form.Item name="description" label={t('strategy.assetWorkspace.fields.description')}>
            <Input.TextArea rows={3} disabled={loading} />
          </Form.Item>
          <Space wrap>
            <Form.Item name="visibility" label={t('strategy.assetWorkspace.fields.visibility')}>
              <Select
                style={{ width: 160 }}
                disabled={loading}
                options={[
                  { value: 'private', label: t('strategy.assetWorkspace.visibilityOption.private') },
                  { value: 'public', label: t('strategy.assetWorkspace.visibilityOption.public') },
                ]}
              />
            </Form.Item>
          </Space>
          <Form.Item>
            <Button type="primary" htmlType="submit" loading={submitting} disabled={loading}>
              {t('strategy.assetWorkspace.actions.submit')}
            </Button>
          </Form.Item>
        </Form>
      </Card>
      <Card title={t('strategy.assetWorkspace.cards.assetList')}>
        <Table
          rowKey="id"
          dataSource={assets}
          columns={columns}
          size="small"
          pagination={false}
          loading={loading}
        />
      </Card>
    </div>
  );
}

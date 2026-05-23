import { useCallback, useMemo, useState } from 'react';
import {
  Alert,
  Button,
  Card,
  Checkbox,
  DatePicker,
  Form,
  Input,
  InputNumber,
  Modal,
  Space,
  Switch,
  Table,
  Tag,
  Typography,
  message,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import type { Dayjs } from 'dayjs';
import { useTranslation } from 'react-i18next';
import { agentGatewayApi } from '@/client/agentGateway';
import { usePageQuery } from '@/hooks/usePageQuery';
import { formatDateTime } from '@/utils/date';
import { getErrorMessage } from '@/utils/error';
import type { AgentToken } from '@/gen/agent_gateway_pb';
import { ProductComplianceBanner } from '@/components/product/ProductComplianceBanner';
import { ProductEmptyHero } from '@/components/product/ProductEmptyHero';
import agentTokenEmptyArt from '@/assets/product/agent-token-empty.svg';

const { Text, Paragraph } = Typography;

type CreateForm = {
  name: string;
  scopes: string[];
  paperOnly: boolean;
  accountAllowlistText: string;
  symbolAllowlistText: string;
  rateLimitPerMin: number;
  expiresAt?: Dayjs | null;
};

export default function AgentTokensPage() {
  const { t } = useTranslation();
  const [createOpen, setCreateOpen] = useState(false);
  const [creating, setCreating] = useState(false);
  const [form] = Form.useForm<CreateForm>();
  const [issuedPlaintext, setIssuedPlaintext] = useState<string | null>(null);

  const load = useCallback(async () => {
    const tokens = await agentGatewayApi.listTokens();
    return { tokens };
  }, []);

  const { data, loading, error, refetch } = usePageQuery(load);
  const tokens = data?.tokens ?? [];

  const handleCreate = async () => {
    const v = await form.validateFields().catch(() => null);
    if (!v) return;
    const name = String(v.name || '').trim();
    if (!name) {
      message.warning(t('ai.agentTokens.form.nameRequired'));
      return;
    }
    setCreating(true);
    setIssuedPlaintext(null);
    try {
      const { plaintextToken } = await agentGatewayApi.createToken({
        name,
        scopes: (v.scopes && v.scopes.length ? v.scopes : ['R']) as string[],
        accountAllowlist: agentGatewayApi.splitAllowlist(v.accountAllowlistText || ''),
        symbolAllowlist: agentGatewayApi.splitAllowlist(v.symbolAllowlistText || ''),
        paperOnly: Boolean(v.paperOnly),
        rateLimitPerMin: Number(v.rateLimitPerMin) || 60,
        expiresAt: v.expiresAt ? v.expiresAt.toDate() : undefined,
      });
      message.success(t('ai.agentTokens.messages.created'));
      setIssuedPlaintext(plaintextToken);
      void refetch();
    } catch (e) {
      message.error(getErrorMessage(e, t('ai.agentTokens.messages.createFailed')));
    } finally {
      setCreating(false);
    }
  };

  const handleRevoke = useCallback(
    async (row: AgentToken) => {
      try {
        await agentGatewayApi.revokeToken(row.id);
        message.success(t('ai.agentTokens.messages.revoked'));
        void refetch();
      } catch (e) {
        message.error(getErrorMessage(e, t('ai.agentTokens.messages.revokeFailed')));
      }
    },
    [t, refetch],
  );

  const columns: ColumnsType<AgentToken> = useMemo(
    () => [
      { title: t('ai.agentTokens.table.name'), dataIndex: 'name', key: 'name', ellipsis: true },
      {
        title: t('ai.agentTokens.table.scopes'),
        dataIndex: 'scopes',
        key: 'scopes',
        render: (scopes: string[]) => (
          <Space wrap size={4}>
            {(scopes || []).map((s) => (
              <Tag key={s}>{s}</Tag>
            ))}
          </Space>
        ),
      },
      {
        title: t('ai.agentTokens.table.paperOnly'),
        dataIndex: 'paperOnly',
        key: 'paperOnly',
        width: 100,
        render: (v: boolean) => (v ? t('ai.agentTokens.paperOnlyYes') : t('ai.agentTokens.paperOnlyNo')),
      },
      {
        title: t('ai.agentTokens.table.status'),
        dataIndex: 'status',
        key: 'status',
        width: 100,
      },
      {
        title: t('ai.agentTokens.table.revokedAt'),
        dataIndex: 'revokedAt',
        key: 'revokedAt',
        width: 180,
        render: (v: AgentToken['revokedAt']) => (v ? formatDateTime(v) : '—'),
      },
      {
        title: t('ai.agentTokens.table.createdAt'),
        dataIndex: 'createdAt',
        key: 'createdAt',
        width: 180,
        render: (v: AgentToken['createdAt']) => formatDateTime(v),
      },
      {
        title: t('ai.agentTokens.table.actions'),
        key: 'actions',
        width: 120,
        render: (_: unknown, row: AgentToken) =>
          String(row.status || '').toLowerCase() === 'revoked' ? null : (
            <Button type="link" danger size="small" onClick={() => void handleRevoke(row)}>
              {t('ai.agentTokens.actions.revoke')}
            </Button>
          ),
      },
    ],
    [t, handleRevoke],
  );

  const empty = !loading && tokens.length === 0 && (
    <ProductEmptyHero
      imageSrc={agentTokenEmptyArt}
      title={t('ai.agentTokens.empty.title')}
      description={t('ai.agentTokens.empty.description')}
      primaryLabel={t('ai.agentTokens.empty.cta')}
      onPrimary={() => setCreateOpen(true)}
    />
  );

  return (
    <div style={{ padding: '0 0 16px', maxWidth: 1200 }}>
      <ProductComplianceBanner />
      <Alert type="warning" showIcon className="mb-3" title={t('product.ai.notAdviceShort')} />
      <Card
        title={t('ai.agentTokens.title')}
        extra={
          <Button type="primary" onClick={() => setCreateOpen(true)}>
            {t('ai.agentTokens.actions.create')}
          </Button>
        }
      >
        {error ? (
          <Typography.Paragraph type="danger">{getErrorMessage(error, t('ai.agentTokens.messages.loadFailed'))}</Typography.Paragraph>
        ) : null}
        <Table
          rowKey="id"
          loading={loading}
          dataSource={tokens}
          columns={columns}
          pagination={{ pageSize: 10 }}
          locale={empty ? { emptyText: empty } : undefined}
        />
      </Card>

      <Modal
        title={t('ai.agentTokens.modal.title')}
        open={createOpen}
        onCancel={() => {
          setCreateOpen(false);
          form.resetFields();
          setIssuedPlaintext(null);
        }}
        footer={null}
        destroyOnClose
        width={560}
      >
        <Paragraph type="secondary">{t('ai.agentTokens.modal.scopeHint')}</Paragraph>
        <Form
          form={form}
          layout="vertical"
          initialValues={{
            scopes: ['R'],
            paperOnly: true,
            rateLimitPerMin: 60,
            accountAllowlistText: '',
            symbolAllowlistText: '',
          }}
          onFinish={() => void handleCreate()}
        >
          <Form.Item name="name" label={t('ai.agentTokens.form.name')} rules={[{ required: true, message: t('ai.agentTokens.form.nameRequired') }]}>
            <Input placeholder={t('ai.agentTokens.form.namePlaceholder')} maxLength={120} />
          </Form.Item>
          <Form.Item name="scopes" label={t('ai.agentTokens.form.scopes')} rules={[{ required: true, message: t('ai.agentTokens.form.scopesRequired') }]}>
            <Checkbox.Group
              options={[
                { label: 'R — ' + t('ai.agentTokens.scope.r'), value: 'R' },
                { label: 'B — ' + t('ai.agentTokens.scope.b'), value: 'B' },
                { label: 'W — ' + t('ai.agentTokens.scope.w'), value: 'W' },
                { label: 'AI — ' + t('ai.agentTokens.scope.ai'), value: 'AI' },
              ]}
            />
          </Form.Item>
          <Form.Item name="paperOnly" label={t('ai.agentTokens.form.paperOnly')} valuePropName="checked">
            <Switch />
          </Form.Item>
          <Form.Item name="accountAllowlistText" label={t('ai.agentTokens.form.accountAllowlist')}>
            <Input.TextArea rows={2} placeholder={t('ai.agentTokens.form.allowlistPlaceholder')} />
          </Form.Item>
          <Form.Item name="symbolAllowlistText" label={t('ai.agentTokens.form.symbolAllowlist')}>
            <Input.TextArea rows={2} placeholder={t('ai.agentTokens.form.allowlistPlaceholder')} />
          </Form.Item>
          <Form.Item name="rateLimitPerMin" label={t('ai.agentTokens.form.rateLimit')}>
            <InputNumber min={1} max={6000} style={{ width: '100%' }} />
          </Form.Item>
          <Form.Item name="expiresAt" label={t('ai.agentTokens.form.expiresAt')}>
            <DatePicker showTime style={{ width: '100%' }} />
          </Form.Item>
          <Space>
            <Button type="primary" htmlType="submit" loading={creating}>
              {t('ai.agentTokens.modal.submit')}
            </Button>
            <Button
              onClick={() => {
                setCreateOpen(false);
                form.resetFields();
                setIssuedPlaintext(null);
              }}
            >
              {t('common.cancel')}
            </Button>
          </Space>
        </Form>
        {issuedPlaintext ? (
          <div className="mt-4 rounded border border-amber-200 bg-amber-50 p-3">
            <Text strong>{t('ai.agentTokens.modal.plaintextLabel')}</Text>
            <Paragraph copyable className="!mb-0 mt-2 break-all font-mono text-sm">
              {issuedPlaintext}
            </Paragraph>
            <Text type="secondary" className="text-xs">
              {t('ai.agentTokens.modal.plaintextWarn')}
            </Text>
          </div>
        ) : null}
      </Modal>
    </div>
  );
}

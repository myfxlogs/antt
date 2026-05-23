import { useCallback, useMemo, useState } from 'react';
import {
  Alert,
  Button,
  Card,
  Table,
  Input,
  Select,
  Space,
  Tag,
  Drawer,
  Descriptions,
  Popconfirm,
  Skeleton,
  Empty,
  Typography,
} from 'antd';
import { adminApi, type AccountWithUser, type AccountListParams } from '@/client/admin';
import { formatDateTime } from '@/utils/date';
import { useAdminAccountStore } from '@/stores/adminAccountStore';
import { getErrorMessage } from '@/utils/error';
import { useTranslation } from 'react-i18next';
import { usePageQuery } from '@/hooks/usePageQuery';
import { showError, showSuccess } from '@/utils/message';

const { Search } = Input;
const { Text } = Typography;

const getParamsKey = (params: AccountListParams) => {
  return JSON.stringify({
    page: params.page || 1,
    pageSize: params.pageSize || 20,
    search: params.search || '',
    status: params.status || '',
    mtType: params.mtType || '',
    userId: params.userId || '',
  });
};

export default function AccountManagement() {
  const { t } = useTranslation();
  const [params, setParams] = useState<AccountListParams>({ page: 1, pageSize: 20 });
  const [detailDrawerVisible, setDetailDrawerVisible] = useState(false);
  const [currentAccount, setCurrentAccount] = useState<AccountWithUser | null>(null);

  const getCachedData = useAdminAccountStore((state) => state.getCachedData);
  const setCachedData = useAdminAccountStore((state) => state.setCachedData);
  const invalidateCache = useAdminAccountStore((state) => state.invalidateCache);

  const loadAccounts = useCallback(async () => {
    const key = getParamsKey(params);
    try {
      const result = await adminApi.listAccounts(params);
      setCachedData(key, result.accounts, result.total);
      return result;
    } catch (e) {
      const cached = getCachedData(key);
      if (cached) {
        return { accounts: cached.accounts, total: cached.total };
      }
      throw e;
    }
  }, [params, getCachedData, setCachedData]);

  const { data, loading, error, refetch } = usePageQuery(loadAccounts);
  const accounts = data?.accounts ?? [];
  const total = data?.total ?? 0;

  const tableLocale =
    !loading && accounts.length === 0
      ? {
          emptyText: (
            <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={<Text type="secondary">{t('admin.accountMgmt.empty')}</Text>} />
          ),
        }
      : undefined;

  const accountStatusLabel = useCallback(
    (v: string) => {
      if (v === 'online') return t('admin.accountMgmt.statusOnline');
      if (v === 'offline') return t('admin.accountMgmt.statusOffline');
      if (v === 'frozen') return t('admin.accountMgmt.statusFrozen');
      return v;
    },
    [t],
  );

  const handleFreeze = useCallback(
    async (account: AccountWithUser) => {
      try {
        await adminApi.freezeAccount(account.id);
        showSuccess(t('admin.accountMgmt.freezeOk'));
        invalidateCache();
        refetch();
      } catch (err) {
        showError(getErrorMessage(err, t('admin.accountMgmt.freezeFailed')));
      }
    },
    [t, invalidateCache, refetch],
  );

  const handleUnfreeze = useCallback(
    async (account: AccountWithUser) => {
      try {
        await adminApi.unfreezeAccount(account.id);
        showSuccess(t('admin.accountMgmt.unfreezeOk'));
        invalidateCache();
        refetch();
      } catch (err) {
        showError(getErrorMessage(err, t('admin.accountMgmt.unfreezeFailed')));
      }
    },
    [t, invalidateCache, refetch],
  );

  const columns = useMemo(
    () => [
      { title: t('admin.accountMgmt.colId'), dataIndex: 'id', key: 'id', width: 100, ellipsis: true },
      { title: t('admin.accountMgmt.colUser'), dataIndex: 'userEmail', key: 'userEmail', width: 150 },
      { title: t('admin.accountMgmt.colLogin'), dataIndex: 'login', key: 'login', width: 100 },
      {
        title: t('admin.accountMgmt.colType'),
        dataIndex: 'mtType',
        key: 'mtType',
        width: 80,
        render: (v: string) => <Tag color={v === 'MT5' ? 'blue' : 'green'}>{v}</Tag>,
      },
      { title: t('admin.accountMgmt.colBroker'), dataIndex: 'brokerCompany', key: 'brokerCompany', width: 150 },
      {
        title: t('admin.accountMgmt.colStatus'),
        dataIndex: 'accountStatus',
        key: 'accountStatus',
        width: 100,
        render: (v: string) => {
          const color =
            v === 'online' ? 'success' : v === 'offline' ? 'error' : v === 'frozen' ? 'default' : 'warning';
          return <Tag color={color}>{accountStatusLabel(v)}</Tag>;
        },
      },
      {
        title: t('admin.accountMgmt.colBalance'),
        dataIndex: 'balance',
        key: 'balance',
        width: 100,
        render: (v: number) => v?.toFixed(2),
      },
      {
        title: t('admin.accountMgmt.colCreated'),
        dataIndex: 'createdAt',
        key: 'createdAt',
        width: 150,
        render: (_v: unknown, record: AccountWithUser) => formatDateTime(record.createdAt),
      },
      {
        title: t('admin.accountMgmt.colActions'),
        key: 'action',
        width: 150,
        render: (_: unknown, record: AccountWithUser) => (
          <Space>
            <Button
              size="small"
              onClick={() => {
                setCurrentAccount(record);
                setDetailDrawerVisible(true);
              }}
            >
              {t('admin.accountMgmt.detail')}
            </Button>
            {record.accountStatus === 'frozen' ? (
              <Button size="small" onClick={() => void handleUnfreeze(record)}>
                {t('admin.accountMgmt.unfreeze')}
              </Button>
            ) : (
              <Popconfirm title={t('admin.accountMgmt.freezeConfirm')} onConfirm={() => void handleFreeze(record)}>
                <Button size="small" danger>
                  {t('admin.accountMgmt.freeze')}
                </Button>
              </Popconfirm>
            )}
          </Space>
        ),
      },
    ],
    [t, accountStatusLabel, handleFreeze, handleUnfreeze],
  );

  return (
    <Card title={t('admin.accountMgmt.title')}>
      {error ? (
        <Alert
          type="error"
          showIcon
          className="mb-4"
          message={getErrorMessage(error, t('admin.accountMgmt.loadFailed'))}
          action={
            <Button size="small" onClick={() => refetch()}>
              {t('common.refresh')}
            </Button>
          }
        />
      ) : null}
      <div className="mb-4">
        <Space>
          <Search
            placeholder={t('admin.accountMgmt.searchPlaceholder')}
            onSearch={(value) => setParams({ ...params, search: value, page: 1 })}
            style={{ width: 200 }}
          />
          <Select
            placeholder={t('admin.accountMgmt.statusPlaceholder')}
            allowClear
            style={{ width: 120 }}
            onChange={(v) => setParams({ ...params, status: v, page: 1 })}
          >
            <Select.Option value="online">{t('admin.accountMgmt.statusOnline')}</Select.Option>
            <Select.Option value="offline">{t('admin.accountMgmt.statusOffline')}</Select.Option>
          </Select>
        </Space>
      </div>
      {loading && accounts.length === 0 ? (
        <Skeleton active paragraph={{ rows: 10 }} />
      ) : (
        <Table
          scroll={{ x: 'max-content' }}
          columns={columns}
          dataSource={accounts}
          rowKey="id"
          loading={loading}
          locale={tableLocale}
          pagination={{
            current: params.page,
            pageSize: params.pageSize,
            total,
            onChange: (page, pageSize) => setParams({ ...params, page, pageSize }),
          }}
        />
      )}
      <Drawer
        title={t('admin.accountMgmt.drawerTitle')}
        open={detailDrawerVisible}
        onClose={() => setDetailDrawerVisible(false)}
        width={500}
      >
        {currentAccount && (
          <Descriptions column={1}>
            <Descriptions.Item label={t('admin.accountMgmt.colId')}>{currentAccount.id}</Descriptions.Item>
            <Descriptions.Item label={t('admin.accountMgmt.colUser')}>{currentAccount.userEmail}</Descriptions.Item>
            <Descriptions.Item label={t('admin.accountMgmt.colLogin')}>{currentAccount.login}</Descriptions.Item>
            <Descriptions.Item label={t('admin.accountMgmt.colType')}>{currentAccount.mtType}</Descriptions.Item>
            <Descriptions.Item label={t('admin.accountMgmt.colBroker')}>{currentAccount.brokerCompany}</Descriptions.Item>
            <Descriptions.Item label={t('admin.accountMgmt.labelServer')}>{currentAccount.brokerServer}</Descriptions.Item>
            <Descriptions.Item label={t('admin.accountMgmt.colStatus')}>
              {accountStatusLabel(currentAccount.accountStatus)}
            </Descriptions.Item>
            <Descriptions.Item label={t('admin.accountMgmt.colBalance')}>{currentAccount.balance}</Descriptions.Item>
            <Descriptions.Item label={t('admin.accountMgmt.labelEquity')}>{currentAccount.equity}</Descriptions.Item>
            <Descriptions.Item label={t('admin.accountMgmt.labelMargin')}>{currentAccount.margin}</Descriptions.Item>
            <Descriptions.Item label={t('admin.accountMgmt.colCreated')}>
              {formatDateTime(currentAccount.createdAt)}
            </Descriptions.Item>
          </Descriptions>
        )}
      </Drawer>
    </Card>
  );
}

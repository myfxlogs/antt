import { useCallback, useState } from 'react';
import { Alert, Button, Card, DatePicker, message, Table, Select } from 'antd';
import { IconDownload } from '@tabler/icons-react';
import { adminApi, type AdminLog, type LogListParams } from '@/client/admin';
import { usePageQuery } from '@/hooks/usePageQuery';
import { formatDateTime } from '@/utils/date';
import { getErrorMessage } from '@/utils/error';

const { RangePicker } = DatePicker;

export default function OperationLogs() {
  const [params, setParams] = useState<LogListParams>({ page: 1, pageSize: 20 });

  const loadLogs = useCallback(() => adminApi.listLogs(params), [params]);
  const { data, loading, error, refetch } = usePageQuery(loadLogs);
  const logs = data?.logs ?? [];
  const total = data?.total ?? 0;

  const handleExport = async () => {
    try {
      const blob = await adminApi.exportLogs({
        userId: params.userId,
        action: params.action,
      });
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `admin_logs_${new Date().toISOString().split('T')[0]}.csv`;
      document.body.appendChild(a);
      a.click();
      window.URL.revokeObjectURL(url);
      document.body.removeChild(a);
      message.success('导出成功');
    } catch (err) {
      message.error(getErrorMessage(err, '导出失败'));
    }
  };

  const handleDateChange = (dates: [Date | null, Date | null] | null) => {
    if (dates && dates[0] && dates[1]) {
      const startDate = dates[0].toISOString().split('T')[0];
      const endDate = dates[1].toISOString().split('T')[0];
      setParams({ ...params, startDate, endDate, page: 1 });
    } else {
      setParams({ ...params, startDate: undefined, endDate: undefined, page: 1 });
    }
  };

  const moduleMap: Record<string, string> = {
    user_management: '用户管理',
    account_management: '账户管理',
    trading: '交易',
    system_config: '系统配置',
  };

  const columns = [
    {
      title: '时间',
      dataIndex: 'createdAt',
      key: 'createdAt',
      width: 180,
      render: (_text: any, record: AdminLog) => formatDateTime(record.createdAt),
    },
    {
      title: 'IP地址',
      dataIndex: 'ip',
      key: 'ip',
      width: 130,
    },
    {
      title: '操作',
      dataIndex: 'action',
      key: 'action',
      width: 140,
      render: (text: string) => moduleMap[text] || text,
    },
    {
      title: '详情',
      dataIndex: 'details',
      key: 'details',
      ellipsis: true,
    },
  ];

  return (
    <div className="space-y-4">
      <div className="flex justify-between items-center">
        <h1 className="text-2xl font-bold" style={{ color: '#141D22' }}>
          操作日志
        </h1>
        <Button icon={<IconDownload size={16} />} onClick={handleExport}>
          导出
        </Button>
      </div>

      {error ? (
        <Alert
          type="error"
          showIcon
          message={getErrorMessage(error, '加载日志失败')}
          action={
            <Button size="small" onClick={() => refetch()}>
              重试
            </Button>
          }
        />
      ) : null}

      <Card>
        <div className="mb-4 flex gap-4 flex-wrap">
          <RangePicker onChange={(dates) => handleDateChange(dates as [Date | null, Date | null] | null)} />
          <Select
            placeholder="模块筛选"
            allowClear
            style={{ width: 120 }}
            onChange={(value) => setParams({ ...params, module: value, page: 1 })}
            options={[
              { label: '用户管理', value: 'user_management' },
              { label: '账户管理', value: 'account_management' },
              { label: '交易', value: 'trading' },
              { label: '系统配置', value: 'system_config' },
            ]}
          />
          <Select
            placeholder="操作类型"
            allowClear
            style={{ width: 120 }}
            onChange={(value) => setParams({ ...params, actionType: value, page: 1 })}
            options={[
              { label: '创建', value: 'create' },
              { label: '更新', value: 'update' },
              { label: '删除', value: 'delete' },
              { label: '禁用', value: 'disable' },
              { label: '启用', value: 'enable' },
              { label: '冻结', value: 'freeze' },
              { label: '解冻', value: 'unfreeze' },
            ]}
          />
        </div>

        <Table
          scroll={{ x: 'max-content' }}
          columns={columns}
          dataSource={logs}
          rowKey="id"
          loading={loading}
          pagination={{
            current: params.page,
            pageSize: params.pageSize,
            total,
            showSizeChanger: true,
            showTotal: (n) => `共 ${n} 条`,
            onChange: (page, pageSize) => setParams({ ...params, page, pageSize }),
          }}
        />
      </Card>
    </div>
  );
}

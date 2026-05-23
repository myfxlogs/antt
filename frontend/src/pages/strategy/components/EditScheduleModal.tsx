import { useEffect } from 'react';
import {
  Alert,
  Button,
  Col,
  Collapse,
  Divider,
  Form,
  Input,
  InputNumber,
  Modal,
  Row,
  Select,
  Space,
  Switch,
  Tooltip,
} from 'antd';
import { ExclamationCircleOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { isTradingAccountEnabled } from '@/utils/accountStatus';

// ScheduleType 与 strategy/templates 页的"调度上线"表单保持一致：
//   interval     固定毫秒间隔
//   kline_close  按 K 线收盘稳定触发 (triggerMode=stable_kline)
//   hf_quote     逐笔报价高频触发 (triggerMode=hf_quote_stream)
//
// 后端 scheduleConfig 统一使用 intervalMs / hfCooldownMs (毫秒) + triggerMode。
// 这里不再暴露 cron / runPreset / intervalSeconds 等遗留字段。
type ScheduleType = 'interval' | 'kline_close' | 'hf_quote';

type ScheduleFormValues = {
  id?: string;
  templateId: string;
  accountId: string;
  name: string;
  symbol: string;
  timeframe: string;
  scheduleType: ScheduleType;
  intervalMs?: number;
  hfCooldownMs?: number;
  // 风控（可选）
  defaultVolume?: number;
  maxPositions?: number;
  stopLossPriceOffset?: number;
  takeProfitPriceOffset?: number;
  maxDrawdownPct?: number;
  // 工作流
  isActive?: boolean;
  parametersJson?: string;
};

type Props = {
  editing: any | null;
  open: boolean;
  loading: boolean;
  form: any;
  templates: any[];
  accounts: any[];
  symbols: { value: string; label: string }[];
  symbolsLoading: boolean;
  accountIdWatch: string | undefined;
  onCancel: () => void;
  onOk: () => void;
};

function buildAccountOptions(accounts: any[]) {
  return (accounts || []).filter(isTradingAccountEnabled).map((a: any) => ({
    value: a.id,
    label: a.login ? `${a.login} (${a.mtType || ''})` : a.id,
  }));
}

export default function EditScheduleModal({
  editing,
  open,
  loading,
  form,
  templates,
  accounts,
  symbols,
  symbolsLoading,
  accountIdWatch,
  onCancel,
  onOk,
}: Props) {
  const { t } = useTranslation();
  const scheduleTypeWatch = Form.useWatch('scheduleType', form) as ScheduleType | undefined;
  const isCreate = !editing?.id;
  const accountOptions = buildAccountOptions(accounts);
  const noAccount = isCreate && accountOptions.length === 0;
  const symbolDisabled = isCreate && (!accountIdWatch || symbolsLoading);
  const symbolPlaceholder = symbolDisabled
    ? t(
        symbolsLoading
          ? 'strategy.schedules.editModal.placeholders.symbolsLoading'
          : 'strategy.schedules.editModal.placeholders.selectAccountFirst',
      )
    : t('strategy.templates.scheduleLaunch.form.symbolPlaceholder');

  // 打开时兜底默认值，避免旧调度数据缺字段导致显示异常。
  useEffect(() => {
    if (!open) return;
    const cur = form.getFieldsValue(true) as Partial<ScheduleFormValues>;
    const patch: Partial<ScheduleFormValues> = {};
    if (!cur.scheduleType) patch.scheduleType = 'kline_close';
    if (cur.intervalMs === undefined) patch.intervalMs = 300_000;
    if (cur.hfCooldownMs === undefined) patch.hfCooldownMs = 1_000;
    if (Object.keys(patch).length > 0) {
      form.setFieldsValue(patch);
    }
  }, [open, form]);

  return (
    <Modal
      title={
        editing
          ? t('strategy.schedules.editModal.title.edit')
          : t('strategy.schedules.editModal.title.create')
      }
      open={open}
      onCancel={onCancel}
      onOk={onOk}
      confirmLoading={loading}
      okText={t('common.save')}
      cancelText={t('common.cancel')}
      width={720}
      destroyOnClose
    >
      {noAccount && (
        <Alert
          type="warning"
          showIcon
          icon={<ExclamationCircleOutlined />}
          className="mb-3"
          message={t('strategy.templates.scheduleLaunch.noAccountTitle')}
          description={
            <div>
              {t('strategy.templates.scheduleLaunch.noAccountBody')}
              <div className="mt-2">
                <Button
                  size="small"
                  type="primary"
                  onClick={() => window.open('/accounts/bind', '_blank')}
                >
                  {t('strategy.templates.scheduleLaunch.actions.addAccount')}
                </Button>
              </div>
            </div>
          }
        />
      )}

      <Form form={form} layout="vertical" disabled={noAccount}>
        {isCreate && (
          <Form.Item
            label={t('strategy.schedules.editModal.fields.template')}
            name="templateId"
            rules={[
              {
                required: true,
                message: t('strategy.schedules.editModal.validation.templateRequired'),
              },
            ]}
            extra={t('strategy.schedules.editModal.fields.templateExtra')}
          >
            <Select
              showSearch
              optionFilterProp="label"
              options={(templates || []).map((tpl: any) => ({
                value: tpl.id,
                label: tpl.name,
              }))}
            />
          </Form.Item>
        )}

        <Form.Item
          label={t('strategy.templates.scheduleLaunch.form.scheduleName')}
          name="name"
          rules={[
            { required: true, message: t('strategy.schedules.editModal.validation.nameRequired') },
            { max: 100 },
          ]}
        >
          <Input
            placeholder={t('strategy.templates.scheduleLaunch.form.scheduleNamePlaceholder')}
          />
        </Form.Item>

        <Row gutter={12}>
          <Col span={12}>
            <Form.Item
              label={t('strategy.templates.scheduleLaunch.form.account')}
              name="accountId"
              rules={[{ required: true, message: t('common.required') }]}
            >
              <Select
                showSearch
                optionFilterProp="label"
                options={accountOptions}
              />
            </Form.Item>
          </Col>
          <Col span={12}>
            <Form.Item
              label={t('strategy.templates.scheduleLaunch.form.symbol')}
              name="symbol"
              rules={[{ required: true, message: t('common.required') }]}
            >
              <Select
                showSearch
                allowClear
                loading={symbolsLoading}
                options={symbols}
                optionFilterProp="label"
                placeholder={symbolPlaceholder}
                disabled={symbolDisabled}
              />
            </Form.Item>
          </Col>
        </Row>

        <Row gutter={12}>
          <Col span={12}>
            <Form.Item
              label={t('strategy.templates.scheduleLaunch.form.timeframe')}
              name="timeframe"
              rules={[{ required: true, message: t('common.required') }]}
            >
              <Select
                options={['M1', 'M5', 'M15', 'M30', 'H1', 'H4', 'D1'].map((tf) => ({
                  value: tf,
                  label: tf,
                }))}
              />
            </Form.Item>
          </Col>
          <Col span={12}>
            <Form.Item
              label={t('strategy.templates.scheduleLaunch.form.scheduleType')}
              name="scheduleType"
              rules={[{ required: true }]}
            >
              <Select
                options={[
                  {
                    value: 'interval',
                    label: t('strategy.templates.scheduleLaunch.form.scheduleTypes.interval'),
                  },
                  {
                    value: 'kline_close',
                    label: t('strategy.templates.scheduleLaunch.form.scheduleTypes.klineClose'),
                  },
                  {
                    value: 'hf_quote',
                    label: t('strategy.templates.scheduleLaunch.form.scheduleTypes.hfQuote'),
                  },
                ]}
              />
            </Form.Item>
          </Col>
        </Row>

        {scheduleTypeWatch === 'interval' && (
          <Form.Item
            label={
              <Tooltip
                title={t('strategy.templates.scheduleLaunch.form.intervalMsTip')}
              >
                <span>
                  {t('strategy.templates.scheduleLaunch.form.intervalMs')}
                </span>
              </Tooltip>
            }
            name="intervalMs"
            rules={[{ required: true, type: 'number', min: 1000, message: t('strategy.templates.scheduleLaunch.form.intervalMsMin') }]}
            style={{ marginTop: -8 }}
          >
            <InputNumber style={{ width: '100%' }} min={1000} step={1000} />
          </Form.Item>
        )}

        {scheduleTypeWatch === 'hf_quote' && (
          <Form.Item
            label={
              <Tooltip
                title={t('strategy.templates.scheduleLaunch.form.hfCooldownMsTip')}
              >
                <span>
                  {t('strategy.templates.scheduleLaunch.form.hfCooldownMs')}
                </span>
              </Tooltip>
            }
            name="hfCooldownMs"
            rules={[{ required: true, type: 'number', min: 100, message: t('strategy.templates.scheduleLaunch.form.hfCooldownMsMin') }]}
            style={{ marginTop: -8 }}
          >
            <InputNumber style={{ width: '100%' }} min={100} step={100} />
          </Form.Item>
        )}

        <Divider orientation="left" plain style={{ margin: '8px 0 12px' }}>
          {t('strategy.templates.scheduleLaunch.form.riskSection')}
        </Divider>

        <Row gutter={12}>
          <Col span={12}>
            <Form.Item
              label={
                <Tooltip
                  title={t('strategy.templates.scheduleLaunch.form.defaultVolumeTip')}
                >
                  <span>
                    {t('strategy.templates.scheduleLaunch.form.defaultVolume')}
                  </span>
                </Tooltip>
              }
              name="defaultVolume"
            >
              <InputNumber
                style={{ width: '100%' }}
                min={0}
                step={0.01}
                placeholder={t('strategy.templates.scheduleLaunch.form.defaultVolumeExample')}
              />
            </Form.Item>
          </Col>
          <Col span={12}>
            <Form.Item
              label={
                <Tooltip
                  title={t('strategy.templates.scheduleLaunch.form.maxPositionsTip')}
                >
                  <span>
                    {t('strategy.templates.scheduleLaunch.form.maxPositions')}
                  </span>
                </Tooltip>
              }
              name="maxPositions"
            >
              <InputNumber
                style={{ width: '100%' }}
                min={1}
                step={1}
                placeholder={t('strategy.templates.scheduleLaunch.form.maxPositionsUnlimited')}
              />
            </Form.Item>
          </Col>
        </Row>

        <Form.Item
          label={
            <Tooltip
              title={t('strategy.templates.scheduleLaunch.form.maxDrawdownPctTip')}
            >
              <span>
                {t('strategy.templates.scheduleLaunch.form.maxDrawdownPct')}
              </span>
            </Tooltip>
          }
          name="maxDrawdownPct"
          rules={[{ type: 'number', min: 0, max: 1 }]}
        >
          <InputNumber
            style={{ width: '100%' }}
            min={0}
            max={1}
            step={0.01}
            placeholder={t('strategy.templates.scheduleLaunch.form.maxDrawdownExample')}
          />
        </Form.Item>

        <Space style={{ width: '100%' }} size="large">
          <Form.Item
            label={t('strategy.templates.scheduleLaunch.form.stopLossOffset')}
            name="stopLossPriceOffset"
            style={{ flex: 1 }}
          >
            <InputNumber
              style={{ width: '100%' }}
              min={0}
              step={0.0001}
              placeholder={t('strategy.templates.scheduleLaunch.form.stopLossExample')}
            />
          </Form.Item>
          <Form.Item
            label={t('strategy.templates.scheduleLaunch.form.takeProfitOffset')}
            name="takeProfitPriceOffset"
            style={{ flex: 1 }}
          >
            <InputNumber
              style={{ width: '100%' }}
              min={0}
              step={0.0001}
              placeholder={t('strategy.templates.scheduleLaunch.form.takeProfitExample')}
            />
          </Form.Item>
        </Space>

        {isCreate && (
          <Form.Item
            label={t('strategy.templates.scheduleLaunch.form.enableAfterCreate')}
            name="isActive"
            valuePropName="checked"
          >
            <Switch />
          </Form.Item>
        )}

        <Collapse
          items={[
            {
              key: 'advanced',
              label: t('strategy.schedules.editModal.advanced.title'),
              children: (
                <Form.Item
                  label={t('strategy.schedules.editModal.advanced.parametersJson')}
                  name="parametersJson"
                  extra={t('strategy.schedules.editModal.advanced.parametersJsonExtra')}
                >
                  <Input.TextArea
                    rows={4}
                    placeholder={`{\n  "fast": 10,\n  "slow": 20\n}`}
                  />
                </Form.Item>
              ),
            },
          ]}
          style={{ marginTop: 0 }}
        />
      </Form>
    </Modal>
  );
}

export type { ScheduleFormValues, ScheduleType };

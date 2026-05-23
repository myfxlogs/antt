import { MinusCircleOutlined, PlusOutlined } from '@ant-design/icons';
import {
  Alert,
  Button,
  Card,
  Col,
  Divider,
  Form,
  Input,
  InputNumber,
  Row,
  Select,
  Space,
  Switch,
  Typography,
} from 'antd';
import type { FormInstance } from 'antd/es/form';
import { useTranslation } from 'react-i18next';
import type { SymbolInfo } from '@/client/market';
import type { StrategyTemplate } from '@/client/strategy';
import type { TemplateParameter } from '@/gen/strategy_template_entity_pb';
import {
  EMPTY_PARAM_ROW,
  parameterSpaceToRows,
  rowsToParameterSpace,
  stringifyParameterSpace,
  type ParamSpaceRowForm,
} from '@/pages/strategy/strategyExperimentParamSpace';
import type { AccountRow, SubmitExperimentValues } from './experimentTypes';
import { ExperimentWatchParamKeyHint } from './ExperimentWatchParamKeyHint';

const { Text } = Typography;

export type ExperimentSubmitFormCardProps = {
  form: FormInstance<SubmitExperimentValues>;
  loading: boolean;
  submitting: boolean;
  templates: StrategyTemplate[];
  selectableAccounts: AccountRow[];
  accountIdWatch: string | undefined;
  symbolInfos: SymbolInfo[];
  symbolsLoading: boolean;
  symbolsError: string | null;
  onRetrySymbols: () => void;
  timeframeOptions: { value: string; label: string }[];
  paramSpaceAdvancedWatch: boolean | undefined;
  baseTemplateIdWatch: string | undefined;
  selectedTemplate: StrategyTemplate | undefined;
  templateParamByKey: Map<string, TemplateParameter>;
  getParamKeySelectOptions: (rowFieldIndex: number) => { value: string; label: string }[];
  applyTemplateParamDefaults: (rowIdx: number, paramName: string) => void;
  canAddMoreParamRows: boolean;
  onFinish: (values: SubmitExperimentValues) => void;
};

export function ExperimentSubmitFormCard({
  form,
  loading,
  submitting,
  templates,
  selectableAccounts,
  accountIdWatch,
  symbolInfos,
  symbolsLoading,
  symbolsError,
  onRetrySymbols,
  timeframeOptions,
  paramSpaceAdvancedWatch,
  baseTemplateIdWatch,
  selectedTemplate,
  templateParamByKey,
  getParamKeySelectOptions,
  applyTemplateParamDefaults,
  canAddMoreParamRows,
  onFinish,
}: ExperimentSubmitFormCardProps) {
  const { t } = useTranslation();

  return (
    <Card title={t('strategy.experimentWorkspace.cards.submitExperiment')}>
      <Form
        form={form}
        layout="vertical"
        initialValues={{
          paramRows: [{ ...EMPTY_PARAM_ROW }],
          parameterSpace: stringifyParameterSpace(rowsToParameterSpace([{ ...EMPTY_PARAM_ROW }])),
          paramSpaceAdvanced: false,
          searchMethod: 'grid',
          maxCandidates: 12,
          objective: 'balanced',
          timeframe: 'H1',
          initialCapital: 10000,
          rangeDays: 90,
          symbol: undefined,
        }}
        onFinish={onFinish}
      >
        <div className="max-w-2xl">
          <Form.Item
            name="baseTemplateId"
            label={t('strategy.experimentWorkspace.form.baseTemplateLabel')}
            rules={[{ required: true, message: t('strategy.experimentWorkspace.form.baseTemplateRequired') }]}
          >
            <Select
              showSearch
              className="w-full"
              loading={loading}
              disabled={loading}
              options={templates.map(tpl => ({ value: tpl.id, label: `${tpl.name || tpl.id} (${tpl.status || '-'})` }))}
              placeholder={t('strategy.experimentWorkspace.form.baseTemplatePlaceholder')}
            />
          </Form.Item>
        </div>
        <Space size="large" wrap align="start">
          <Form.Item
            name="accountId"
            label={t('strategy.experimentWorkspace.form.accountLabel')}
            rules={[{ required: true, message: t('strategy.experimentWorkspace.form.accountRequired') }]}
            help={selectableAccounts.length === 0 ? t('strategy.experimentWorkspace.form.noSelectableAccounts') : undefined}
          >
            <Select
              allowClear
              showSearch
              style={{ minWidth: 180, maxWidth: 260 }}
              loading={loading}
              disabled={loading || selectableAccounts.length === 0}
              options={selectableAccounts.map(a => {
                const id = String(a.id || '').trim();
                const bits = [a.login, a.brokerCompany].filter(Boolean);
                return { value: id, label: bits.length ? bits.join(' · ') : id };
              })}
              placeholder={
                selectableAccounts.length === 0
                  ? t('strategy.experimentWorkspace.form.noSelectableAccounts')
                  : t('strategy.experimentWorkspace.form.accountPlaceholder')
              }
            />
          </Form.Item>
          <Form.Item
            name="symbol"
            label={t('strategy.experimentWorkspace.form.symbolLabel')}
            rules={[{ required: true, message: t('strategy.experimentWorkspace.form.symbolRequired') }]}
            help={!String(accountIdWatch || '').trim() ? t('strategy.experimentWorkspace.form.symbolPickAccountFirst') : undefined}
          >
            {symbolsError ? (
              <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                <Alert type="error" message={symbolsError} style={{ flex: 1, padding: '4px 12px' }} />
                <Button size="small" onClick={onRetrySymbols} loading={symbolsLoading}>
                  {t('strategy.experimentWorkspace.actions.retry')}
                </Button>
              </div>
            ) : (
              <Select
                showSearch
                allowClear={false}
                style={{ minWidth: 220, maxWidth: 360 }}
                loading={symbolsLoading}
                disabled={!String(accountIdWatch || '').trim() || symbolsLoading}
                placeholder={t('strategy.experimentWorkspace.form.symbolPlaceholder')}
                optionFilterProp="label"
                options={symbolInfos.map(s => {
                  const sym = String(s.symbol || '').trim();
                  const desc = String(s.description || '').trim();
                  return {
                    value: sym,
                    label: desc ? `${sym} — ${desc}` : sym,
                  };
                })}
                notFoundContent={
                  symbolsLoading ? undefined : t('strategy.experimentWorkspace.form.symbolEmptyForAccount')
                }
              />
            )}
          </Form.Item>
          <Form.Item
            name="timeframe"
            label={t('strategy.experimentWorkspace.form.timeframeLabel')}
            rules={[{ required: true, message: t('strategy.experimentWorkspace.form.timeframeRequired') }]}
          >
            <Select style={{ width: 160 }} options={timeframeOptions} />
          </Form.Item>
          <Form.Item
            name="initialCapital"
            label={t('strategy.experimentWorkspace.form.initialCapitalLabel')}
            rules={[{ required: true, message: t('strategy.experimentWorkspace.form.initialCapitalRequired') }]}
          >
            <InputNumber min={1} step={100} style={{ width: 160 }} />
          </Form.Item>
          <Form.Item
            name="rangeDays"
            label={t('strategy.experimentWorkspace.form.rangeDaysLabel')}
            help={t('strategy.experimentWorkspace.form.rangeDaysHelp')}
            rules={[{ required: true, message: t('strategy.experimentWorkspace.form.rangeDaysRequired') }]}
          >
            <InputNumber min={1} max={3650} style={{ width: 120 }} />
          </Form.Item>
        </Space>
        <Divider orientation="left">{t('strategy.experimentWorkspace.form.paramSpaceSection')}</Divider>
        <Form.Item label={t('strategy.experimentWorkspace.form.paramSpaceAdvanced')}>
          <Space align="center">
            <Form.Item name="paramSpaceAdvanced" valuePropName="checked" noStyle>
              <Switch
                onChange={checked => {
                  if (checked) {
                    const rows = (form.getFieldValue('paramRows') as ParamSpaceRowForm[] | undefined) || [{ ...EMPTY_PARAM_ROW }];
                    const space = rowsToParameterSpace(rows);
                    form.setFieldsValue({ parameterSpace: stringifyParameterSpace(space) });
                  } else {
                    try {
                      const raw = form.getFieldValue('parameterSpace') as string;
                      const parsed = JSON.parse(String(raw || '{}')) as Record<string, unknown>;
                      form.setFieldsValue({ paramRows: parameterSpaceToRows(parsed) });
                    } catch {
                      form.setFieldsValue({ paramRows: [{ ...EMPTY_PARAM_ROW }] });
                    }
                  }
                }}
              />
            </Form.Item>
            <Text type="secondary">{t('strategy.experimentWorkspace.form.paramSpaceAdvancedHelp')}</Text>
          </Space>
        </Form.Item>
        {paramSpaceAdvancedWatch ? (
          <Form.Item
            name="parameterSpace"
            label={t('strategy.experimentWorkspace.form.parameterSpaceJsonLabel')}
            rules={[{ required: true, message: t('strategy.experimentWorkspace.form.parameterSpaceRequired') }]}
          >
            <Input.TextArea rows={10} className="font-mono text-sm" />
          </Form.Item>
        ) : (
          <>
            <Form.List name="paramRows">
              {(fields, { add, remove }) => (
                <div className="space-y-3">
                  <Text type="secondary" className="block text-sm">
                    {t('strategy.experimentWorkspace.form.paramSpaceBuilderHint')}
                  </Text>
                  {selectedTemplate && (selectedTemplate.parameters?.length ?? 0) === 0 ? (
                    <Alert type="warning" showIcon className="mb-2" message={t('strategy.experimentWorkspace.form.noTemplateParameters')} />
                  ) : null}
                  {fields.map(({ key, name, ...rest }) => (
                    <Card key={key} size="small" type="inner" styles={{ body: { paddingBottom: 12 } }}>
                      <Row gutter={[12, 12]} wrap align="bottom">
                        <Col xs={24} md={8} lg={7} className="text-left">
                          <Form.Item
                            {...rest}
                            name={[name, 'paramKey']}
                            label={t('strategy.experimentWorkspace.form.paramKeyFromTemplate')}
                            className="mb-0"
                            rules={[
                              { required: true, message: t('strategy.experimentWorkspace.form.paramKeyRequired') },
                              ...(selectedTemplate?.parameters?.length
                                ? [
                                    {
                                      validator(_: unknown, value: unknown) {
                                        const v = String(value ?? '').trim();
                                        if (!v) return Promise.resolve();
                                        if (!templateParamByKey.has(v)) {
                                          return Promise.reject(
                                            new Error(t('strategy.experimentWorkspace.form.paramKeyNotFromTemplate')),
                                          );
                                        }
                                        return Promise.resolve();
                                      },
                                    },
                                  ]
                                : []),
                            ]}
                            help={
                              !String(baseTemplateIdWatch || '').trim()
                                ? t('strategy.experimentWorkspace.form.paramKeyPickTemplateFirst')
                                : undefined
                            }
                          >
                            <Select
                              showSearch
                              optionFilterProp="label"
                              allowClear
                              className="w-full max-w-md"
                              placeholder={t('strategy.experimentWorkspace.form.paramKeyPlaceholder')}
                              disabled={
                                !String(baseTemplateIdWatch || '').trim() ||
                                (selectedTemplate?.parameters?.length ?? 0) === 0
                              }
                              options={getParamKeySelectOptions(name)}
                              onChange={val => {
                                const s = String(val ?? '').trim();
                                if (s) applyTemplateParamDefaults(name, s);
                              }}
                              notFoundContent={t('strategy.experimentWorkspace.form.paramKeyNoOptions')}
                            />
                          </Form.Item>
                          <ExperimentWatchParamKeyHint rowIndex={name} templateParamByKey={templateParamByKey} />
                        </Col>
                        <Col xs={24} md={16} lg={17}>
                          <Space wrap align="end" size="middle" className="w-full !flex-wrap justify-start lg:justify-end">
                            <Form.Item {...rest} name={[name, 'mode']} label={t('strategy.experimentWorkspace.form.paramValueMode')} initialValue="list">
                              <Select
                                className="min-w-[7rem]"
                                style={{ width: 112 }}
                                options={[
                                  { value: 'list', label: t('strategy.experimentWorkspace.form.valueModeList') },
                                  { value: 'range', label: t('strategy.experimentWorkspace.form.valueModeRange') },
                                ]}
                              />
                            </Form.Item>
                            <Form.Item
                              {...rest}
                              name={[name, 'listCsv']}
                              label={t('strategy.experimentWorkspace.form.listCsvLabel')}
                              className="min-w-0 w-full max-w-full sm:max-w-xs md:max-w-sm"
                            >
                              <Input className="w-full" placeholder={t('strategy.experimentWorkspace.form.listCsvPlaceholder')} />
                            </Form.Item>
                            <Form.Item {...rest} name={[name, 'min']} label={t('strategy.experimentWorkspace.form.rangeMin')}>
                              <InputNumber style={{ width: 88 }} />
                            </Form.Item>
                            <Form.Item {...rest} name={[name, 'max']} label={t('strategy.experimentWorkspace.form.rangeMax')}>
                              <InputNumber style={{ width: 88 }} />
                            </Form.Item>
                            <MinusCircleOutlined
                              className={
                                fields.length <= 1
                                  ? 'text-gray-300 cursor-not-allowed mb-2 shrink-0'
                                  : 'text-red-500 cursor-pointer mb-2 shrink-0'
                              }
                              onClick={() => {
                                if (fields.length <= 1) return;
                                remove(name);
                              }}
                            />
                          </Space>
                        </Col>
                      </Row>
                    </Card>
                  ))}
                  <Button
                    type="dashed"
                    disabled={!canAddMoreParamRows}
                    onClick={() => add({ ...EMPTY_PARAM_ROW })}
                    icon={<PlusOutlined />}
                  >
                    {t('strategy.experimentWorkspace.form.addParamRow')}
                  </Button>
                </div>
              )}
            </Form.List>
            <Form.Item name="parameterSpace" hidden preserve noStyle>
              <Input />
            </Form.Item>
          </>
        )}
        <Row gutter={[12, 8]} align="bottom">
          <Col xs={24} sm={12} md={8} lg={5}>
            <Form.Item
              name="searchMethod"
              label={t('strategy.experimentWorkspace.form.searchMethod')}
              tooltip={t('strategy.experimentWorkspace.form.searchMethodHelp')}
            >
              <Select
                className="w-full min-w-0"
                options={[
                  { value: 'grid', label: t('strategy.experimentWorkspace.form.searchMethodGrid') },
                  { value: 'random', label: t('strategy.experimentWorkspace.form.searchMethodRandom') },
                ]}
              />
            </Form.Item>
          </Col>
          <Col xs={24} sm={12} md={8} lg={4}>
            <Form.Item
              name="maxCandidates"
              label={t('strategy.experimentWorkspace.form.maxCandidates')}
              tooltip={t('strategy.experimentWorkspace.form.maxCandidatesHelp')}
            >
              <InputNumber min={1} max={50} className="w-full" style={{ width: '100%' }} />
            </Form.Item>
          </Col>
          <Col xs={24} sm={12} md={8} lg={5}>
            <Form.Item
              name="objective"
              label={t('strategy.experimentWorkspace.form.objective')}
              tooltip={t('strategy.experimentWorkspace.form.objectiveHelp')}
            >
              <Select
                className="w-full min-w-0"
                options={[
                  { value: 'balanced', label: t('strategy.experimentWorkspace.form.objectiveOption_balanced') },
                  { value: 'return', label: t('strategy.experimentWorkspace.form.objectiveOption_return') },
                  { value: 'risk', label: t('strategy.experimentWorkspace.form.objectiveOption_risk') },
                  { value: 'stability', label: t('strategy.experimentWorkspace.form.objectiveOption_stability') },
                ]}
              />
            </Form.Item>
          </Col>
        </Row>
        <Form.Item>
          <Button type="primary" htmlType="submit" loading={submitting} disabled={loading}>
            {t('strategy.experimentWorkspace.form.submit')}
          </Button>
        </Form.Item>
      </Form>
    </Card>
  );
}

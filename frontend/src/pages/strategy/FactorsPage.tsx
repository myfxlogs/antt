import React, { useCallback, useEffect, useState } from 'react';
import { Table, Tag, Typography, Button, Space, Select, Card, Form, Input, message, Steps, Alert, Tooltip, Collapse } from 'antd';
import {
  ReloadOutlined, PlayCircleOutlined, PlusOutlined,
  RobotOutlined, FormOutlined, CodeOutlined,
  CheckCircleOutlined, InfoCircleOutlined, EditOutlined,
  SendOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { researchClient } from '@/modules/research/client/research';
import { FactorKind, FactorStatus, FactorSource } from '@/gen/research_factor_pb';
import { deferEffect } from '@/pages/strategy/lib/deferEffect';

const { Text, Title, Paragraph } = Typography;
const { TextArea } = Input;

// ── Constants ──

const KIND_LABELS: Record<number, string> = {
  [FactorKind.UNSPECIFIED]: '', [FactorKind.TIME_SERIES]: 'kindTimeSeries', [FactorKind.CROSS_SECTION]: 'kindCrossSection',
};
const STATUS_LABELS: Record<number, string> = {
  [FactorStatus.UNSPECIFIED]: '', [FactorStatus.DRAFT]: 'statusDraft', [FactorStatus.TESTED]: 'statusTested',
  [FactorStatus.REVIEWED]: 'statusReviewed', [FactorStatus.APPROVED]: 'statusApproved',
  [FactorStatus.PAPER_PENDING]: 'statusPaperPending', [FactorStatus.PRODUCTION_APPROVED]: 'statusProductionApproved',
  [FactorStatus.DEPRECATED]: 'statusDeprecated',
};
const STATUS_COLORS: Record<number, string> = {
  [FactorStatus.DRAFT]: 'default', [FactorStatus.TESTED]: 'blue', [FactorStatus.REVIEWED]: 'gold',
  [FactorStatus.APPROVED]: 'green', [FactorStatus.PAPER_PENDING]: 'orange',
  [FactorStatus.PRODUCTION_APPROVED]: 'green', [FactorStatus.DEPRECATED]: 'red',
};
const SOURCE_LABELS: Record<number, string> = {
  [FactorSource.UNSPECIFIED]: '', [FactorSource.MANUAL]: 'sourceManual', [FactorSource.TEMPLATE]: 'sourceTemplate',
  [FactorSource.AI_GENERATED]: 'sourceAIGenerated', [FactorSource.AI_MODIFIED]: 'sourceAIModified',
};
const CATEGORY_OPTIONS = ['momentum', 'volatility', 'technical', 'value', 'cross_sectional', 'fundamental', 'sentiment', 'macro', 'other'];
const CATEGORY_I18N: Record<string, string> = {
  momentum: 'categoryMomentum', volatility: 'categoryVolatility', technical: 'categoryTechnical',
  value: 'categoryValue', cross_sectional: 'categoryCrossSectional', fundamental: 'categoryFundamental',
  sentiment: 'categorySentiment', macro: 'categoryMacro', other: 'categoryOther',
};

const BUILTIN_TEMPLATES = [
  { id: 'mom_20', i18nName: 'research.factor.template.mom20.name', i18nDesc: 'research.factor.template.mom20.desc', formula: 'return(close, 20)', kind: FactorKind.TIME_SERIES, category: 'momentum', horizon: '20BARS', params: { window: 20, field: 'close' } },
  { id: 'rev_5', i18nName: 'research.factor.template.rev5.name', i18nDesc: 'research.factor.template.rev5.desc', formula: '-return(close, 5)', kind: FactorKind.TIME_SERIES, category: 'momentum', horizon: '5BARS', params: { window: 5, field: 'close' } },
  { id: 'vol_20', i18nName: 'research.factor.template.vol20.name', i18nDesc: 'research.factor.template.vol20.desc', formula: 'std(return(close, 1), 20)', kind: FactorKind.TIME_SERIES, category: 'volatility', horizon: '20BARS', params: { window: 20, field: 'close' } },
  { id: 'atr_pct_14', i18nName: 'research.factor.template.atrPct.name', i18nDesc: 'research.factor.template.atrPct.desc', formula: 'atr(14) / close', kind: FactorKind.TIME_SERIES, category: 'volatility', horizon: '14BARS', params: { window: 14 } },
  { id: 'rsi_dev_14', i18nName: 'research.factor.template.rsiDev.name', i18nDesc: 'research.factor.template.rsiDev.desc', formula: 'rsi(14) - 50', kind: FactorKind.TIME_SERIES, category: 'technical', horizon: '14BARS', params: { window: 14 } },
  { id: 'ma_dev_20', i18nName: 'research.factor.template.maDev.name', i18nDesc: 'research.factor.template.maDev.desc', formula: 'close / sma(close, 20) - 1', kind: FactorKind.TIME_SERIES, category: 'technical', horizon: '20BARS', params: { window: 20, field: 'close' } },
  { id: 'xs_mom_20', i18nName: 'research.factor.template.xsMom.name', i18nDesc: 'research.factor.template.xsMom.desc', formula: 'rank(return(close, 20))', kind: FactorKind.CROSS_SECTION, category: 'cross_sectional', horizon: '20BARS', params: { window: 20, field: 'close' } },
];

const WIZARD_STEPS = ['wizardStep1', 'wizardStep2', 'wizardStep3', 'wizardStep4', 'wizardStep5'];

// 步骤常量（避免硬编码数字冲突）
const STEP_IDEA = 0;
const STEP_AI_REVIEW = 1;
const STEP_TYPE = 1;
const STEP_AI_TYPE = 2;
const STEP_FORMULA = 2;
const STEP_AI_FORMULA = 3;
const STEP_REVIEW = 3;
const STEP_AI_REVIEW_SAVE = 4;
const STEP_DONE = 4;
const STEP_AI_DONE = 5;

// ── Helpers ──

function sseStream(idea: string, conversationId: string, onChunk: (t: string) => void, onDone: (d: any) => void, onError: (e: string, hasContent: boolean) => void) {
  const token = localStorage.getItem('access_token') || '';
  const params = new URLSearchParams({ idea, lang: 'zh-CN', access_token: token });
  if (conversationId) params.set('conversation_id', conversationId);
  const url = `/antrader/sse/research/factors/assist?${params.toString()}`;
  const es = new EventSource(url);
  let full = '';
  es.onmessage = (ev: MessageEvent) => {
    try {
      const d = JSON.parse(ev.data);
      if (d.type === 'chunk') { full += d.text; onChunk(full); }
      else if (d.type === 'done') { es.close(); onDone(d); }
      else if (d.type === 'error') { es.close(); onError(d.error, full.trim().length > 0); }
    } catch { /* skip */ }
  };
  es.onerror = () => {
    es.close();
    onError(full.trim().length > 0 ? 'AI输出中断，已保留已生成内容，请重试或根据当前内容继续。' : 'AI 服务暂时不可用', full.trim().length > 0);
  };
  return es;
}

// ── Component ──

const FactorsPage: React.FC = () => {
  const { t } = useTranslation();
  const [form] = Form.useForm();
  const kindValue = Form.useWatch('kind', form);
  const categoryValue = Form.useWatch('category', form);
  const formulaValue = Form.useWatch('formula', form);
  const factorIDValue = Form.useWatch('factorId', form);

  const [factors, setFactors] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [kindFilter, setKindFilter] = useState<number | undefined>();
  const [statusFilter, setStatusFilter] = useState<number | undefined>();

  // Wizard
  const [createMode, setCreateMode] = useState<'none' | 'ai' | 'template' | 'advanced'>('none');
  const [wizardStep, setWizardStep] = useState(0);

  // AI
  const [aiLoading, setAiLoading] = useState(false);
  const [aiStreamText, setAiStreamText] = useState('');
  const [aiConvId, setAiConvId] = useState('');
  const [aiDraft, setAiDraft] = useState<any>(null);
  const [aiQuestions, setAiQuestions] = useState<string[]>([]);
  const [aiWarnings, setAiWarnings] = useState<string[]>([]);
  const [aiTraceId, setAiTraceId] = useState('');
  const [aiReplyText, setAiReplyText] = useState('');
  const [aiFinalizing, setAiFinalizing] = useState(false);
  const [acceptedFields, setAcceptedFields] = useState<Record<string, boolean>>({});

  // Validation
  const [validating, setValidating] = useState(false);
  const [validationResult, setValidationResult] = useState<any>(null);
  const [creating, setCreating] = useState(false);
  const [savedFactor, setSavedFactor] = useState<any>(null);

  const fetchFactors = useCallback(async () => {
    setLoading(true);
    try {
      const r = await researchClient.factor.listFactors({ kind: kindFilter ?? 0, status: statusFilter ?? 0, limit: 50 });
      setFactors(r.factors);
    } catch { /* */ }
    setLoading(false);
  }, [kindFilter, statusFilter]);
  useEffect(() => { deferEffect(fetchFactors); }, [fetchFactors]);

  // ── Reset ──

  const resetWizard = () => {
    setCreateMode('none'); setWizardStep(STEP_IDEA);
    setAiDraft(null); setAiConvId(''); setAiQuestions([]); setAiWarnings([]);
    setAiTraceId(''); setAiStreamText(''); setAiLoading(false); setAiReplyText(''); setAiFinalizing(false);
    setAcceptedFields({}); setValidationResult(null); setSavedFactor(null);
    form.resetFields();
  };

  // ── AI: Generate ──

  const applyAIDone = (done: any) => {
    setAiConvId(done.conversation_id); setAiDraft(done.draft);
    setAiQuestions(done.questions || []); setAiWarnings(done.warnings || []);
    setAiTraceId(done.assistant_trace_id);
    if (done.draft) {
      form.setFieldsValue({
        displayName: done.draft.displayName, factorId: done.draft.factorIdSuggestion,
        kind: done.draft.kind, category: done.draft.category,
        formula: done.draft.formula, horizon: done.draft.horizon,
        rationale: done.draft.rationale,
      });
      setValidationResult(null);
    }
  };

  const runAIStream = (idea: string, conversationId: string, afterDone: () => void) => {
    setAiLoading(true); setAiStreamText('');
    sseStream(idea, conversationId,
      (txt) => setAiStreamText(txt),
      (done) => {
        applyAIDone(done);
        setAiLoading(false);
        afterDone();
      },
      (err, hasContent) => {
        setAiLoading(false);
        if (hasContent) {
          message.warning(err);
          return;
        }
        message.error(err);
        setCreateMode('template');
      },
    );
  };

  const handleAIGenerate = (idea: string) => {
    if (aiLoading) return;
    setAiDraft(null);
    runAIStream(idea, '', () => setWizardStep(STEP_AI_REVIEW));
  };

  // ── AI: Continue conversation ──

  const handleContinueConversation = async () => {
    if (aiLoading) return;
    if (!aiReplyText.trim()) return;
    if (!aiConvId) { message.warning('请先生成 AI 草稿'); return; }
    const reply = aiReplyText.trim();
    runAIStream(reply, aiConvId, () => setAiReplyText(''));
  };

  const handleFinalizeDraft = async () => {
    if (!aiConvId) return;
    setAiFinalizing(true);
    try {
      const resp = await (researchClient.factor as any).finalizeFactorDraft({ conversationId: aiConvId });
      setAiDraft(resp.draft);
      setAiTraceId(resp.assistantTraceId);
      setAiQuestions([]);
      if (resp.draft) {
        form.setFieldsValue({
          displayName: resp.draft.displayName, factorId: resp.draft.factorIdSuggestion,
          kind: resp.draft.kind, category: resp.draft.category,
          formula: resp.draft.formula, horizon: resp.draft.horizon,
          rationale: resp.draft.rationale,
        });
        setValidationResult(null);
      }
      message.success(t('research.factor.aiFinalize'));
    } catch (e: any) {
      message.error(e?.message || '确认最终草稿失败');
    }
    setAiFinalizing(false);
  };

  // ── Validate ──

  const handleValidateFormula = async () => {
    const formula = form.getFieldValue('formula');
    const kind = form.getFieldValue('kind');
    if (!formula) { message.warning('请先输入公式'); return; }
    setValidating(true);
    try {
      const resp = await (researchClient.factor as any).validateFactorFormula({ formula, kind: kind ?? 0 });
      setValidationResult(resp);
      if (resp.valid) message.success(t('research.factor.validationSuccess'));
    } catch (e: any) {
      setValidationResult({ valid: false, errors: [e?.message || '校验失败'] });
    }
    setValidating(false);
  };

  // ── Save ──

  const handleSave = async () => {
    const vals = form.getFieldsValue();
    if (!vals.factorId) {
      message.warning(t('research.factor.factorId') + ' ' + t('common.required'));
      return;
    }
    setCreating(true);
    try {
      const acceptedList = Object.entries(acceptedFields).filter(([, v]) => v).map(([k]) => k);
      const resp = await researchClient.factor.createFactor({
        factorId: vals.factorId, kind: vals.kind, category: vals.category,
        formula: vals.formula, horizon: vals.horizon || undefined,
        rationale: vals.rationale || undefined,
        displayName: vals.displayName || vals.factorId,
        source: aiDraft ? FactorSource.AI_GENERATED :
          createMode === 'template' ? FactorSource.TEMPLATE : FactorSource.MANUAL,
        assistantTraceId: aiTraceId || undefined,
        acceptedFields: acceptedList.length > 0 ? acceptedList : undefined,
      } as any);
      setSavedFactor(resp.factor);
      message.success(t('research.factor.createSuccess'));
      setWizardStep(createMode === 'ai' ? STEP_AI_DONE : STEP_DONE);
      fetchFactors();
    } catch (e: any) {
      message.error(e?.message || t('research.factor.createFailed'));
    }
    setCreating(false);
  };

  // ── Adopt field ──

  const toggleFieldAccept = (field: string) => {
    setAcceptedFields(prev => ({ ...prev, [field]: !prev[field] }));
  };

  // ── Step helpers ──

  const formulaStep = () => createMode === 'ai' ? STEP_AI_FORMULA : STEP_FORMULA;
  const typeStep = () => createMode === 'ai' ? STEP_AI_TYPE : STEP_TYPE;
  const reviewStep = () => createMode === 'ai' ? STEP_AI_REVIEW_SAVE : STEP_REVIEW;
  const previousStepFromType = () => {
    if (createMode === 'ai') return STEP_AI_REVIEW;
    if (createMode === 'template') return STEP_IDEA;
    return STEP_IDEA;
  };

  const currentStepIndex = () => {
    if (createMode === 'ai') {
      if (wizardStep === STEP_AI_REVIEW || wizardStep === STEP_AI_TYPE) return 1;
      if (wizardStep === STEP_AI_FORMULA) return 2;
      if (wizardStep === STEP_AI_REVIEW_SAVE) return 4;
      if (wizardStep === STEP_AI_DONE) return 4;
      return 0;
    }
    return Math.min(wizardStep, stepTitles.length - 1);
  };

  const canProceed = (target: 'aiDraft' | 'type' | 'review') => {
    if (target === 'aiDraft') return !!aiDraft;
    if (target === 'type') return kindValue !== undefined && kindValue !== FactorKind.UNSPECIFIED && !!categoryValue;
    if (target === 'review') {
      if (createMode === 'ai' && !validationResult?.valid) return false;
      return !!formulaValue && !!factorIDValue;
    }
    return true;
  };

  const handleProceedToFormula = async () => {
    try {
      await form.validateFields(['kind', 'category']);
      setValidationResult(null);
      setWizardStep(formulaStep());
    } catch { /* form shows field errors */ }
  };

  const handleProceedToReview = async () => {
    try {
      await form.validateFields(['factorId', 'formula']);
      setWizardStep(reviewStep());
    } catch { /* form shows field errors */ }
  };

  // ═══════════════════════════════════════════
  // Render sections
  // ═══════════════════════════════════════════

  const renderModeSelection = () => (
    <div style={{ textAlign: 'center', padding: '24px 0' }}>
      <Title level={4}>{t('research.factor.title')}</Title>
      <Paragraph type="secondary">{t('research.factor.subtitle')}</Paragraph>
      <Space size="large" style={{ marginTop: 16 }}>
        <Button type="primary" size="large" icon={<RobotOutlined />} onClick={() => { setCreateMode('ai'); setWizardStep(STEP_IDEA); }}>
          {t('research.factor.createWithAI')}
        </Button>
        <Button size="large" icon={<FormOutlined />} onClick={() => { setCreateMode('template'); setWizardStep(STEP_IDEA); }}>
          {t('research.factor.createFromTemplate')}
        </Button>
        <Button size="large" icon={<CodeOutlined />} onClick={() => { setCreateMode('advanced'); setWizardStep(STEP_IDEA); }}>
          {t('research.factor.advancedCreate')}
        </Button>
      </Space>
    </div>
  );

  // ── Step 0: Input idea (AI) ──

  const renderAIStep0 = () => (
    <Card title={<><RobotOutlined /> {t('research.factor.aiAssistant')}</>} size="small">
      <Form onFinish={(v: any) => handleAIGenerate(v.userIdea)} layout="vertical">
        <Form.Item name="userIdea" label={`${t('research.factor.wizardStep1')} — ${t('research.factor.wizardStep1')}`} rules={[{ required: true }]}>
          <TextArea rows={3} placeholder={t('research.factor.aiPlaceholder')} disabled={aiLoading} />
        </Form.Item>
        <Space>
          <Button type="primary" htmlType="submit" icon={<RobotOutlined />} loading={aiLoading}>{t('research.factor.aiGenerate')}</Button>
          <Button onClick={resetWizard}>{t('common.cancel')}</Button>
        </Space>
      </Form>
      {aiLoading && (
        <Alert type="info" style={{ marginTop: 12 }} message={t('research.factor.aiThinking')}
          description={<pre style={{ maxHeight: 180, overflow: 'auto', fontSize: 12, whiteSpace: 'pre-wrap', margin: 0 }}>{aiStreamText || '...'}</pre>} />
      )}
    </Card>
  );

  // ── Step 1: Review AI draft ──

  const renderAIStep1 = () => (
    <Card title={<><RobotOutlined /> {t('research.factor.aiAssistant')} — {t('research.factor.wizardStep2')}</>} size="small">
      {aiDraft && (
        <>
          {/* Field adoption cards */}
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(280px, 1fr))', gap: 8, marginBottom: 12 }}>
            {[
              ['displayName', t('research.factor.displayName'), aiDraft.displayName],
              ['factorIdSuggestion', t('research.factor.factorId'), aiDraft.factorIdSuggestion],
              ['kind', t('research.factor.kind'), aiDraft.kind === FactorKind.TIME_SERIES ? t('research.factor.kindTimeSeries') : t('research.factor.kindCrossSection')],
              ['category', t('research.factor.category'), t(`research.factor.${CATEGORY_I18N[aiDraft.category] || 'categoryOther'}`)],
              ['formula', t('research.factor.formula'), <Text code>{aiDraft.formula}</Text>],
              ['horizon', t('research.factor.horizon'), aiDraft.horizon],
              ['rationale', t('research.factor.rationale'), aiDraft.rationale],
            ].map(([key, label, value]) => (
              <Card key={key} size="small" style={{ borderColor: acceptedFields[key] ? '#52c41a' : undefined }}
                actions={[
                  <Button size="small" type={acceptedFields[key] ? 'primary' : 'default'} icon={acceptedFields[key] ? <CheckCircleOutlined /> : <EditOutlined />}
                    onClick={() => toggleFieldAccept(key)}>
                    {acceptedFields[key] ? t('common.confirm') : t('common.edit')}
                  </Button>,
                ]}>
                <div style={{ fontSize: 12, color: '#888' }}>{label}</div>
                <div style={{ fontWeight: 500 }}>{value}</div>
              </Card>
            ))}
          </div>

          {/* AI questions — multi-turn */}
          {aiConvId && (
            <Alert type={aiQuestions.length > 0 ? 'warning' : 'info'} style={{ marginBottom: 12 }}
              message={aiQuestions.length > 0 ? 'AI 需要更多信息' : t('research.factor.aiContinue')}
              description={
                <div>
                  {aiQuestions.map((q: string, i: number) => <div key={i}>• {q}</div>)}
                  <Space.Compact style={{ marginTop: 8, width: '100%' }}>
                    <Input placeholder="补充信息、修改要求或继续让 AI 优化草稿..." value={aiReplyText}
                      onChange={e => setAiReplyText(e.target.value)}
                      onPressEnter={handleContinueConversation} />
                    <Button icon={<SendOutlined />} loading={aiLoading} onClick={handleContinueConversation}>
                      {t('common.send')}
                    </Button>
                  </Space.Compact>
                </div>
              } />
          )}
          {aiWarnings.length > 0 && (
            <Alert type="info" message={aiWarnings.join('; ')} style={{ marginBottom: 12 }} closable />
          )}
          {aiLoading && (
            <Alert type="info" style={{ marginBottom: 12 }} message={t('research.factor.aiThinking')}
              description={<pre style={{ maxHeight: 120, overflow: 'auto', fontSize: 12, margin: 0 }}>{aiStreamText || '...'}</pre>} />
          )}
        </>
      )}
      <Space style={{ marginTop: 8 }}>
        <Button type="primary" onClick={() => setWizardStep(STEP_AI_TYPE)} disabled={!canProceed('aiDraft')}>
          {t('common.next')} — {t('research.factor.wizardStep3')}
        </Button>
        <Button onClick={handleFinalizeDraft} loading={aiFinalizing} disabled={!aiConvId || aiLoading}>
          {t('research.factor.aiFinalize')}
        </Button>
        <Button onClick={() => setWizardStep(STEP_IDEA)}>{t('common.previous')}</Button>
        <Button onClick={resetWizard}>{t('common.cancel')}</Button>
      </Space>
    </Card>
  );

  // ── Step 0: Template select ──

  const renderTemplateStep0 = () => (
    <Card title={t('research.factor.createFromTemplate')} size="small">
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(260px, 1fr))', gap: 12 }}>
        {BUILTIN_TEMPLATES.map(tmpl => (
          <Card key={tmpl.id} size="small" hoverable style={{ cursor: 'pointer' }}
            onClick={() => {
              form.setFieldsValue({
                displayName: t(tmpl.i18nName), factorId: tmpl.id, kind: tmpl.kind,
                category: tmpl.category, formula: tmpl.formula, horizon: tmpl.horizon,
              });
              setWizardStep(STEP_TYPE);
            }}>
            <div><strong>{t(tmpl.i18nName)}</strong></div>
            <div style={{ fontSize: 12, color: '#666', marginTop: 4 }}>{t(tmpl.i18nDesc)}</div>
            <div style={{ marginTop: 4 }}><Text code style={{ fontSize: 12 }}>{tmpl.formula}</Text></div>
          </Card>
        ))}
      </div>
      <div style={{ marginTop: 12 }}><Button onClick={resetWizard}>{t('common.cancel')}</Button></div>
    </Card>
  );

  // ── Step 1: Type & category (template/advanced) ──

  const renderTypeCategoryStep = () => (
    <Card title={`${t('research.factor.wizardStep2')} — ${t('research.factor.kind')} & ${t('research.factor.category')}`} size="small">
      <Space wrap>
        <Form.Item name="kind" label={t('research.factor.kind')} rules={[{ required: true }]}>
          <Select style={{ width: 200 }} onChange={() => setValidationResult(null)} options={[
            { value: FactorKind.TIME_SERIES, label: `${t('research.factor.kindTimeSeries')} — ${t('research.factor.kindTimeSeriesDesc')}` },
            { value: FactorKind.CROSS_SECTION, label: `${t('research.factor.kindCrossSection')} — ${t('research.factor.kindCrossSectionDesc')}` },
          ]} />
        </Form.Item>
        <Form.Item name="category" label={t('research.factor.category')} rules={[{ required: true }]}>
          <Select style={{ width: 180 }} onChange={() => setValidationResult(null)} options={
            CATEGORY_OPTIONS.map(c => ({ value: c, label: t(`research.factor.${CATEGORY_I18N[c]}`) }))
          } />
        </Form.Item>
      </Space>
      <Space style={{ marginTop: 8 }}>
        <Button type="primary" onClick={handleProceedToFormula} disabled={!canProceed('type')}>
          {t('common.next')} — {t('research.factor.wizardStep3')}
        </Button>
        <Button onClick={() => setWizardStep(previousStepFromType())}>{t('common.previous')}</Button>
        <Button onClick={resetWizard}>{t('common.cancel')}</Button>
      </Space>
    </Card>
  );

  // ── Step 2-3: Formula editing + validation ──

  const renderFormulaStep = () => (
    <Card title={`${t('research.factor.wizardStep3')} & ${t('research.factor.wizardStep4')} — ${t('research.factor.formula')}`} size="small">
      <Space wrap align="start">
        <Form.Item name="displayName" label={t('research.factor.displayName')}>
          <Input placeholder={t('research.factor.displayNameHint')} style={{ width: 200 }} />
        </Form.Item>
        <Form.Item name="factorId" label={t('research.factor.factorId')} rules={[{ required: true }]}>
          <Input placeholder={t('research.factor.factorIdHint')} style={{ width: 150 }} />
        </Form.Item>
        <Form.Item name="horizon" label={t('research.factor.horizon')}>
          <Input placeholder="20D" style={{ width: 90 }} />
        </Form.Item>
      </Space>
      <Form.Item name="formula" label={t('research.factor.formula')} rules={[{ required: true }]}>
        <Input placeholder="return(close, 20)" style={{ fontFamily: 'monospace' }} onChange={() => setValidationResult(null)} />
      </Form.Item>
      <Form.Item name="rationale" label={t('research.factor.rationale')}>
        <TextArea placeholder={t('research.factor.rationaleHint')} rows={2} />
      </Form.Item>

      <Space style={{ marginBottom: 8 }}>
        <Button icon={<CheckCircleOutlined />} onClick={handleValidateFormula} loading={validating}>
          {t('research.factor.validateFormula')}
        </Button>
      </Space>

      {/* Validation result */}
      {validationResult && (
        <Alert type={validationResult.valid ? 'success' : 'error'}
          message={validationResult.valid ? t('research.factor.formulaValid') : t('research.factor.formulaInvalid')}
          description={
            <div>
              {validationResult.errors?.map((e: string, i: number) => <div key={i} style={{ color: '#ff4d4f' }}>• {e}</div>)}
              {validationResult.suggestions?.map((s: string, i: number) => <div key={i} style={{ color: '#1677ff' }}>💡 {s}</div>)}
              {validationResult.warnings?.map((w: string, i: number) => <div key={i} style={{ color: '#faad14' }}>⚠️ {w}</div>)}
              {validationResult.explanation && <div style={{ marginTop: 4 }}>{validationResult.explanation}</div>}
              {validationResult.requiredFields?.length > 0 && <div style={{ marginTop: 4 }}>{t('research.factor.formulaFields')}: {validationResult.requiredFields.join(', ')}</div>}
            </div>
          } />
      )}

      {/* Field dictionary */}
      <Collapse size="small" style={{ marginTop: 8 }} ghost items={[{
        key: 'fields', label: `${t('research.factor.formulaFields')} & ${t('research.factor.funcs.return')}`,
        children: (
          <div style={{ fontSize: 12 }}>
            <div style={{ marginBottom: 4 }}><strong>{t('research.factor.formulaFields')}:</strong>{' '}
              {Object.entries({ open: t('research.factor.fields.open'), high: t('research.factor.fields.high'), low: t('research.factor.fields.low'), close: t('research.factor.fields.close'), volume: t('research.factor.fields.volume') }).map(([k, v]) => <Tag key={k}>{k} ({v})</Tag>)}</div>
            <div><strong>{t('research.factor.funcs.return')}:</strong>{' '}
              {['return','sma','ema','std','rank','zscore','rsi','atr','lag','delta','abs','log','min','max'].map(fn => <Tag key={fn}>{fn}</Tag>)}</div>
          </div>
        ),
      }]} />

      <Space style={{ marginTop: 12 }}>
        <Button type="primary" onClick={handleProceedToReview}
          disabled={!canProceed('review')}>
          {t('common.next')} — {t('research.factor.wizardStep5')}
        </Button>
        <Button onClick={() => setWizardStep(typeStep())}>
          {t('common.previous')}
        </Button>
        <Button onClick={resetWizard}>{t('common.cancel')}</Button>
      </Space>
    </Card>
  );

  // ── Step 3-4: Review + Save (advanced: step 3 is combined formula+review) ──

  const renderReviewStep = () => {
    const vals = form.getFieldsValue();
    const items = [
      [t('research.factor.displayName'), vals.displayName],
      [t('research.factor.factorId'), <Text code>{vals.factorId}</Text>],
      [t('research.factor.kind'), vals.kind === FactorKind.TIME_SERIES ? t('research.factor.kindTimeSeries') : t('research.factor.kindCrossSection')],
      [t('research.factor.category'), t(`research.factor.${CATEGORY_I18N[vals.category] || 'categoryOther'}`)],
      [t('research.factor.formula'), <Text code>{vals.formula}</Text>],
      [t('research.factor.horizon'), vals.horizon || '-'],
      [t('research.factor.rationale'), vals.rationale || '-'],
      [t('research.factor.source'), aiDraft ? t('research.factor.sourceAIGenerated') : createMode === 'template' ? t('research.factor.sourceTemplate') : t('research.factor.sourceManual')],
    ];
    return (
      <Card title={`${t('research.factor.wizardStep5')} — ${t('common.confirm')}`} size="small">
        <table style={{ width: '100%', fontSize: 13 }}>
          <tbody>
            {items.map(([label, val], i) => (
              <tr key={i}><td style={{ padding: '4px 12px 4px 0', color: '#888', whiteSpace: 'nowrap' }}>{label}</td><td>{val}</td></tr>
            ))}
          </tbody>
        </table>
        {validationResult && !validationResult.valid && (
          <Alert type="error" style={{ marginTop: 8 }} message={t('research.factor.validationFailed')}
            description={validationResult.errors?.map((e: string, i: number) => <div key={i}>• {e}</div>)} />
        )}
        <Space style={{ marginTop: 12 }}>
          <Button type="primary" icon={<PlusOutlined />} loading={creating} onClick={handleSave}
            disabled={!!validationResult && !validationResult.valid}>
            {t('research.factor.saveDraft')}
          </Button>
          <Button onClick={() => setWizardStep(formulaStep())}>{t('common.previous')}</Button>
          <Button onClick={resetWizard}>{t('common.cancel')}</Button>
        </Space>
      </Card>
    );
  };

  // ── Step 4: Done ──

  const renderDoneStep = () => (
    <Card title="✅ 因子已保存" size="small">
      <Alert type="success" message={t('research.factor.createSuccess')}
        description={savedFactor ? `${t('research.factor.displayName')}: ${savedFactor.displayName || savedFactor.factorId}` : ''} />
      <Space style={{ marginTop: 12 }}>
        <Button type="primary" icon={<PlayCircleOutlined />}
          onClick={() => message.info('单因子检验功能开发中')}>
          {t('research.factor.runTest')}
        </Button>
        <Button onClick={() => { resetWizard(); }}>{t('research.factor.createFromTemplate')}</Button>
      </Space>
    </Card>
  );

  // ── Advanced mode: all-in-one form ──

  const renderAdvancedForm = () => (
    <>
      {wizardStep < STEP_FORMULA && renderTypeCategoryStep()}
      {wizardStep === STEP_FORMULA && renderFormulaStep()}
      {wizardStep === STEP_REVIEW && renderReviewStep()}
      {wizardStep === STEP_DONE && renderDoneStep()}
    </>
  );

  // ── Factor list ──

  const columns = [
    { title: t('research.factor.displayName'), dataIndex: 'displayName', render: (v: string, r: any) => v || <Text code>{r.factorId}</Text> },
    { title: t('research.factor.kind'), dataIndex: 'kind', render: (v: number) => t(`research.factor.${KIND_LABELS[v] || ''}`) },
    { title: t('research.factor.category'), dataIndex: 'category', render: (v: string) => v ? t(`research.factor.${CATEGORY_I18N[v] || 'categoryOther'}`) : '' },
    { title: t('research.factor.formula'), dataIndex: 'formula', render: (v: string) => v ? <Text code style={{ fontSize: 12 }}>{v}</Text> : '-' },
    { title: t('research.factor.horizon'), dataIndex: 'horizon', render: (v: string) => v || '-' },
    { title: 'Status', dataIndex: 'status', render: (v: number) => <Tag color={STATUS_COLORS[v] || 'default'}>{t(`research.factor.${STATUS_LABELS[v] || ''}`) || v}</Tag> },
    { title: t('research.factor.source'), dataIndex: 'source', render: (v: number) => t(`research.factor.${SOURCE_LABELS[v] || ''}`) },
    { title: 'Actions', render: () => <Button size="small" type="link" icon={<PlayCircleOutlined />}>{t('research.factor.runTest')}</Button> },
  ];

  const renderFactorList = () => (
    <>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 12 }}>
        <Space>
          <Select placeholder={t('research.factor.kind')} allowClear style={{ width: 140 }} value={kindFilter} onChange={v => setKindFilter(v)}
            options={[{ value: FactorKind.TIME_SERIES, label: t('research.factor.kindTimeSeries') }, { value: FactorKind.CROSS_SECTION, label: t('research.factor.kindCrossSection') }]} />
          <Select placeholder="Status" allowClear style={{ width: 130 }} value={statusFilter} onChange={v => setStatusFilter(v)}
            options={Object.entries(STATUS_LABELS).filter(([k]) => k !== '0').map(([k, v]) => ({ value: Number(k), label: t(`research.factor.${v}`) }))} />
        </Space>
        <Space>
          <Tooltip title={t('research.factor.helpFormula')}><InfoCircleOutlined style={{ color: '#1677ff' }} /></Tooltip>
          <Button icon={<ReloadOutlined />} onClick={fetchFactors} loading={loading}>{t('common.refresh')}</Button>
        </Space>
      </div>
      <Table size="small" dataSource={factors} rowKey="factorId" loading={loading} columns={columns} pagination={{ pageSize: 20, size: 'small' }} />
    </>
  );

  // ═══════════════════════════════════════════
  // Main render
  // ═══════════════════════════════════════════

  if (createMode === 'none') {
    return <div>{renderModeSelection()}{renderFactorList()}</div>;
  }

  const stepTitles = WIZARD_STEPS.map(k => t(`research.factor.${k}`));
  const currentStepIdx = currentStepIndex();

  return (
    <div>
      {createMode !== 'none' && (
        <Steps current={currentStepIdx} size="small" style={{ marginBottom: 16 }}
          items={stepTitles.map(title => ({ title }))} />
      )}

      <Form form={form} preserve={true} layout="vertical">
        {createMode === 'ai' && wizardStep === STEP_IDEA && renderAIStep0()}
        {createMode === 'ai' && wizardStep === STEP_AI_REVIEW && renderAIStep1()}
        {createMode === 'ai' && wizardStep === STEP_AI_TYPE && renderTypeCategoryStep()}
        {createMode === 'ai' && wizardStep === STEP_AI_FORMULA && renderFormulaStep()}
        {createMode === 'ai' && wizardStep === STEP_AI_REVIEW_SAVE && renderReviewStep()}
        {createMode === 'ai' && wizardStep === STEP_AI_DONE && renderDoneStep()}

        {createMode === 'template' && wizardStep === STEP_IDEA && renderTemplateStep0()}
        {createMode === 'template' && wizardStep === STEP_TYPE && renderTypeCategoryStep()}
        {createMode === 'template' && wizardStep === STEP_FORMULA && renderFormulaStep()}
        {createMode === 'template' && wizardStep === STEP_REVIEW && renderReviewStep()}
        {createMode === 'template' && wizardStep === STEP_DONE && renderDoneStep()}

        {createMode === 'advanced' && renderAdvancedForm()}
      </Form>

      <div style={{ marginTop: 16 }}>{renderFactorList()}</div>
    </div>
  );
};

export default FactorsPage;
import React, { useState, useEffect, useCallback } from 'react';
import {
  Table, Tag, Typography, Button, Card, Form, Input, Space, message, Popconfirm,
  Select, Collapse, Divider, Alert, Tooltip, Modal, Radio, Spin
} from 'antd';
import {
  ReloadOutlined, PlusOutlined, DeleteOutlined, RobotOutlined,
  CheckOutlined, CloseOutlined, QuestionCircleOutlined, ArrowRightOutlined
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { researchClient } from '@/modules/research/client/research';
import type {
  ResearchHypothesis, AssistHypothesisResponse,
  ExplainHorizonResponse, ExplainDirectionResponse
} from '@/gen/research_hypothesis_pb';
import { deferEffect } from '@/pages/strategy/lib/deferEffect';

const { Text, Paragraph } = Typography;
const { TextArea } = Input;
const { Panel } = Collapse;

// ── Horizon & Direction presets (doc §9, §10) ──

const HORIZON_OPTIONS = [
  { value: 'intraday',    label: '日内',   desc: '几分钟到数小时，适合短周期交易观察' },
  { value: 'short_term',  label: '短线',   desc: '1-3 天，适合事件或短期趋势验证' },
  { value: 'swing',       label: '波段',   desc: '1-4 周，适合日线或 4H 级别研究' },
  { value: 'medium_term', label: '中期',   desc: '1-3 个月，适合宏观或基本面影响验证' },
  { value: 'long_term',   label: '长期',   desc: '3 个月以上，适合慢变量和周期性研究' },
  { value: 'custom',      label: '自定义', desc: '专业用户手动输入' },
] as const;

const DIRECTION_OPTIONS = [
  { value: 'bullish',            label: '看涨',      desc: '条件出现后，目标资产更可能上涨' },
  { value: 'bearish',            label: '看跌',      desc: '条件出现后，目标资产更可能下跌' },
  { value: 'mean_reversion',     label: '均值回归',  desc: '极端上涨后可能回落，极端下跌后可能反弹' },
  { value: 'trend_following',    label: '趋势延续',  desc: '上涨后继续上涨，下跌后继续下跌' },
  { value: 'relationship_only',  label: '只验证相关性', desc: '先验证是否存在显著关系，不预设方向' },
] as const;

// ── Horizon display mapping (doc §9.2) ──

function horizonLabel(preset: string): string {
  const m = HORIZON_OPTIONS.find(o => o.value === preset);
  return m?.label ?? '自定义';
}

function directionLabel(preset: string): string {
  const m = DIRECTION_OPTIONS.find(o => o.value === preset);
  return m?.label ?? '自定义';
}

// ── Legacy compatibility mapping ──

function displayDirection(v: string): string {
  const legacyMap: Record<string, string> = {
    'long': '看涨', 'short': '看跌',
    'bullish': '看涨', 'bearish': '看跌',
    'mean_reversion': '均值回归', 'trend_following': '趋势延续',
    'relationship_only': '只验证相关性',
  };
  return legacyMap[v] ?? (v || '-');
}

function displayHorizon(v: string): string {
  const m: Record<string, string> = {
    'intraday': '日内', 'short_term': '短线', 'swing': '波段',
    'medium_term': '中期', 'long_term': '长期',
    'intraday:4H': '日内', 'short_term:3D': '短线', 'swing:20D': '波段',
    'medium_term:60D': '中期', 'long_term:120D': '长期',
    '20D': '约20个交易日', '5H': '约5小时',
  };
  return m[v] ?? v;
}

const HypothesesPage: React.FC = () => {
  const { t } = useTranslation();
  const [form] = Form.useForm();

  // ── Data ──
  const [data, setData] = useState<ResearchHypothesis[]>([]);
  const [loading, setLoading] = useState(false);
  const [creating, setCreating] = useState(false);

  // ── AI assistant ──
  const [aiIdea, setAiIdea] = useState('');
  const [aiLoading, setAiLoading] = useState(false);
  const [aiDraft, setAiDraft] = useState<AssistHypothesisResponse | null>(null);
  const [aiError, setAiError] = useState('');
  const [conversationId, setConversationId] = useState('');
  const [chatHistory, setChatHistory] = useState<{ role: string; text: string }[]>([]);
  const [continueMsg, setContinueMsg] = useState('');
  const [finalized, setFinalized] = useState(false);

  // ── Horizon / Direction explainers ──
  const [horizonExplanation, setHorizonExplanation] = useState('');
  const [directionExplanation, setDirectionExplanation] = useState('');

  // ── Create form local state for semantic selectors ──
  const [selectedHorizon, setSelectedHorizon] = useState('');
  const [selectedDirection, setSelectedDirection] = useState('');

  // ── Advanced panel ──
  const [showAdvanced, setShowAdvanced] = useState(false);

  // ── Confirmation modal ──
  const [confirmModal, setConfirmModal] = useState(false);
  const [pendingValues, setPendingValues] = useState<any>(null);

  const fetchData = useCallback(async () => {
    setLoading(true);
    try {
      const r = await researchClient.hypothesis.listHypotheses({ limit: 50 });
      setData(r.hypotheses || []);
    } catch { setData([]); }
    setLoading(false);
  }, []);
  useEffect(() => { deferEffect(fetchData); }, [fetchData]);

  // ── AI: AssistHypothesis ──

  const handleAssistHypothesis = async () => {
    if (!aiIdea.trim()) {
      message.warning(t('research.hypothesis.aiIdeaRequired', '请输入研究想法'));
      return;
    }
    setAiLoading(true);
    setAiError('');
    setAiDraft(null);
    setFinalized(false);
    try {
      const resp = await researchClient.hypothesis.assistHypothesis({
        userIdea: aiIdea,
        conversationId: conversationId || undefined,
        language: 'zh-CN',
      });
      setAiDraft(resp);
      if (resp.conversationId) setConversationId(resp.conversationId);
      // Append to chat history
      setChatHistory(prev => [
        ...prev,
        { role: 'user', text: aiIdea },
        { role: 'assistant', text: [resp.title, resp.economicRationale].filter(Boolean).join(' | ') || '(草稿已生成)' },
      ]);
      setAiIdea('');
    } catch (e: any) {
      setAiError(e?.message || t('research.hypothesis.aiUnavailable', 'AI 暂不可用'));
    }
    setAiLoading(false);
  };

  // ── AI: Continue conversation ──

  const handleContinueConversation = async () => {
    if (!continueMsg.trim() || !conversationId) return;
    setAiLoading(true);
    try {
      const resp = await researchClient.hypothesis.continueHypothesisConversation({
        conversationId,
        userMessage: continueMsg,
        language: 'zh-CN',
      });
      setChatHistory(prev => [
        ...prev,
        { role: 'user', text: continueMsg },
        { role: 'assistant', text: resp.assistantMessage || '(已回复)' },
      ]);
      setContinueMsg('');
      // If questions exist, show them
      if (resp.questions?.length) {
        setChatHistory(prev => [
          ...prev,
          { role: 'assistant', text: '❓ ' + resp.questions!.join(' | ') },
        ]);
      }
    } catch (e: any) {
      setAiError(e?.message || '继续对话失败');
    }
    setAiLoading(false);
  };

  // ── AI: Finalize draft ──

  const handleFinalizeDraft = async () => {
    if (!conversationId) return;
    setAiLoading(true);
    try {
      const resp = await researchClient.hypothesis.finalizeHypothesisDraft({
        conversationId,
        draftId: aiDraft?.draftId || '',
        language: 'zh-CN',
      });
      // Reuse assist hypothesis response shape
      setAiDraft(resp as any);
      setFinalized(true);
      if (resp.conversationId) setConversationId(resp.conversationId);
      message.success(t('research.hypothesis.draftFinalized', '最终草稿已生成'));
    } catch (e: any) {
      setAiError(e?.message || '生成最终草稿失败');
    }
    setAiLoading(false);
  };

  // ── Reset conversation ──

  const resetConversation = () => {
    setConversationId('');
    setChatHistory([]);
    setAiDraft(null);
    setAiIdea('');
    setContinueMsg('');
    setFinalized(false);
  };

  // ── AI: ExplainHorizon (automatic when user types) ──

  const handleExplainHorizon = useCallback(async (idea: string) => {
    if (!idea.trim()) return;
    try {
      const resp = await researchClient.hypothesis.explainHorizon({
        userIdea: idea,
        language: 'zh-CN',
      });
      setHorizonExplanation(resp.explanation || '');
      if (resp.recommendedHorizonPreset) {
        setSelectedHorizon(resp.recommendedHorizonPreset);
      }
    } catch { /* non-critical */ }
  }, []);

  const handleExplainDirection = useCallback(async (idea: string) => {
    if (!idea.trim()) return;
    try {
      const resp = await researchClient.hypothesis.explainDirection({
        userIdea: idea,
        language: 'zh-CN',
      });
      setDirectionExplanation(resp.explanation || '');
      if (resp.recommendedDirectionPreset) {
        setSelectedDirection(resp.recommendedDirectionPreset);
      }
    } catch { /* non-critical */ }
  }, []);

  // ── AI draft acceptance ──

  const applyDraftToForm = (fields?: string[]) => {
    if (!aiDraft) return;
    const vals: any = {};
    const apply = (f: string) => {
      switch (f) {
        case 'title': vals.title = aiDraft.title; break;
        case 'description': vals.description = aiDraft.description; break;
        case 'economic_rationale': vals.economicRationale = aiDraft.economicRationale; break;
        case 'target_horizon':
          setSelectedHorizon(aiDraft.horizonPreset);
          vals.targetHorizon = aiDraft.targetHorizon;
          break;
        case 'expected_direction':
          setSelectedDirection(aiDraft.directionPreset);
          vals.expectedDirection = aiDraft.expectedDirection;
          break;
        case 'success_criteria_json': vals.successCriteriaJson = aiDraft.successCriteriaJson; break;
      }
    };

    if (!fields || fields.length === 0) {
      // All fields
      apply('title');
      apply('description');
      apply('economic_rationale');
      apply('target_horizon');
      apply('expected_direction');
      apply('success_criteria_json');
    } else {
      fields.forEach(apply);
    }
    form.setFieldsValue(vals);
    message.success(t('research.hypothesis.aiDraftApplied', 'AI 草稿已填入'));
  };

  // ── Create hypothesis (after confirmation) ──

  const doCreate = async (values: any) => {
    setCreating(true);
    try {
      const payload: any = {
        title: values.title,
        description: values.description || '',
        economicRationale: values.economicRationale,
        targetUniverseJson: values.targetUniverseJson || '{}',
        targetHorizon: values.targetHorizon || '',
        expectedDirection: values.expectedDirection || '',
        successCriteriaJson: values.successCriteriaJson || '{}',
        horizonPreset: selectedHorizon || '',
        directionPreset: selectedDirection || '',
      };
      // Attach AI trace if available
      if (aiDraft?.assistantTraceId) {
        payload.assistantTraceId = aiDraft.assistantTraceId;
        payload.acceptedFields = values._acceptedFields || [];
      }
      await researchClient.hypothesis.createHypothesis(payload);
      message.success(t('research.hypothesis.createSuccess', '创建成功'));
      form.resetFields();
      setAiDraft(null);
      setAiIdea('');
      setContinueMsg('');
      setConversationId('');
      setChatHistory([]);
      setFinalized(false);
      setSelectedHorizon('');
      setSelectedDirection('');
      fetchData();
    } catch (e: any) {
      message.error(e?.message || t('research.hypothesis.createFailed', '创建失败'));
    }
    setCreating(false);
  };

  const handleConfirmCreate = (values: any) => {
    // Derive horizon/direction from selectors
    const hPreset = selectedHorizon;
    const hTarget = HORIZON_OPTIONS.find(o => o.value === hPreset)?.value
      ? `${hPreset}:${hPreset === 'intraday' ? '4H' : hPreset === 'short_term' ? '3D' : hPreset === 'swing' ? '20D' : hPreset === 'medium_term' ? '60D' : hPreset === 'long_term' ? '120D' : ''}`
      : values.targetHorizon;

    const acceptedFields = aiDraft ? [] : undefined;
    if (aiDraft) {
      if (values.title === aiDraft.title) acceptedFields!.push('title');
      if (values.description === aiDraft.description) acceptedFields!.push('description');
      if (values.economicRationale === aiDraft.economicRationale) acceptedFields!.push('economic_rationale');
      if (values.targetHorizon === aiDraft.targetHorizon) acceptedFields!.push('target_horizon');
      if (values.expectedDirection === aiDraft.expectedDirection) acceptedFields!.push('expected_direction');
      if (values.successCriteriaJson === aiDraft.successCriteriaJson) acceptedFields!.push('success_criteria_json');
    }

    const finalValues = {
      ...values,
      targetHorizon: values.targetHorizon || hTarget || '',
      expectedDirection: values.expectedDirection || selectedDirection || '',
      _acceptedFields: acceptedFields,
    };
    setPendingValues(finalValues);
    setConfirmModal(true);
  };

  const handleArchive = async (id: string) => {
    try {
      await researchClient.hypothesis.archiveHypothesis({ hypothesisId: id });
      message.success(t('research.hypothesis.archiveSuccess', '归档成功'));
      fetchData();
    } catch (e: any) {
      message.error(e?.message || t('research.hypothesis.archiveFailed', '归档失败'));
    }
  };

  // ── Columns ──

  const columns = [
    {
      title: 'ID', dataIndex: 'hypothesisId', width: 100,
      render: (v: string) => <Text code copyable>{v?.slice(0, 8)}</Text>,
    },
    {
      title: t('research.hypothesis.title', '标题'), dataIndex: 'title', width: 260, ellipsis: true,
      render: (v: string, record: any) => (
        <Space>
          {v}
          {record.aiAssisted && (
            <Tooltip title={t('research.hypothesis.aiAssisted', 'AI 辅助')}>
              <Tag color="purple" style={{ margin: 0 }}><RobotOutlined /></Tag>
            </Tooltip>
          )}
        </Space>
      ),
    },
    {
      title: t('research.hypothesis.horizon', '周期'), dataIndex: 'horizonPreset', width: 80,
      render: (v: string, record: any) => {
        const label = v ? horizonLabel(v) : displayHorizon(record.targetHorizon);
        return <Tag>{label}</Tag>;
      },
    },
    {
      title: t('research.hypothesis.direction', '方向'), dataIndex: 'directionPreset', width: 100,
      render: (v: string, record: any) => {
        const label = v ? directionLabel(v) : (record.expectedDirection ? displayDirection(record.expectedDirection) : '-');
        const color =
          v === 'bullish' || record.expectedDirection === 'long' ? 'green' :
          v === 'bearish' || record.expectedDirection === 'short' ? 'red' :
          v === 'mean_reversion' ? 'orange' :
          v === 'trend_following' ? 'blue' :
          v === 'relationship_only' ? 'default' : undefined;
        return <Tag color={color}>{label}</Tag>;
      },
    },
    {
      title: t('research.hypothesis.rationale', '依据'), dataIndex: 'economicRationale',
      ellipsis: true, width: 200,
    },
    {
      title: '', width: 50,
      render: (_: any, record: any) => (
        <Popconfirm
          title={t('research.hypothesis.confirmArchive', '确定归档此假设？')}
          onConfirm={() => handleArchive(record.hypothesisId)}
        >
          <Button size="small" danger icon={<DeleteOutlined />} />
        </Popconfirm>
      ),
    },
  ];

  return (
    <div>
      {/* ── AI Assistant (doc §6) ── */}
      <Card
        size="small"
        style={{ marginBottom: 12, background: '#fafafa' }}
        title={
          <Space>
            <RobotOutlined />
            <span>{t('research.hypothesis.aiAssistant', 'AI 研究助手')}</span>
          </Space>
        }
      >
        <Space.Compact style={{ width: '100%', marginBottom: 12 }}>
          <Input.TextArea
            value={aiIdea}
            onChange={e => setAiIdea(e.target.value)}
            placeholder={t('research.hypothesis.aiIdeaHint', '用一句话描述你的交易想法，例如：美元走弱时黄金是否更容易上涨？')}
            autoSize={{ minRows: 2, maxRows: 4 }}
            style={{ flex: 1 }}
            onPressEnter={e => { e.preventDefault(); handleAssistHypothesis(); }}
          />
          <Button
            type="primary"
            icon={<RobotOutlined />}
            loading={aiLoading}
            onClick={handleAssistHypothesis}
            style={{ height: 'auto' }}
          >
            {t('research.hypothesis.aiGenerate', '让 AI 帮我整理研究假设')}
          </Button>
        </Space.Compact>

        {/* ── Chat history ── */}
        {chatHistory.length > 0 && (
          <div style={{ maxHeight: 200, overflowY: 'auto', marginBottom: 12, padding: 8, background: '#fff', borderRadius: 4 }}>
            {chatHistory.map((msg, i) => (
              <div key={i} style={{ marginBottom: 4 }}>
                <Text type={msg.role === 'user' ? 'success' : 'secondary'} strong>
                  {msg.role === 'user' ? '👤' : '🤖'}:
                </Text>{' '}
                <Text style={{ fontSize: 12 }}>{msg.text}</Text>
              </div>
            ))}
          </div>
        )}

        {/* ── Continue conversation input ── */}
        {conversationId && !finalized && (
          <Space.Compact style={{ width: '100%', marginBottom: 12 }}>
            <Input
              value={continueMsg}
              onChange={e => setContinueMsg(e.target.value)}
              placeholder={t('research.hypothesis.continueHint', '继续追问 AI，补充研究对象、方向、周期等信息...')}
              onPressEnter={() => handleContinueConversation()}
            />
            <Button
              type="default"
              icon={<ArrowRightOutlined />}
              loading={aiLoading}
              onClick={handleContinueConversation}
            >
              {t('research.hypothesis.continue', '继续追问')}
            </Button>
          </Space.Compact>
        )}

        {conversationId && !finalized && (
          <Space wrap style={{ marginBottom: 12 }}>
            <Button
              type="primary"
              onClick={handleFinalizeDraft}
              loading={aiLoading}
            >
              {t('research.hypothesis.finalizeDraft', '生成最终草稿')}
            </Button>
            <Button onClick={resetConversation} danger size="small">
              {t('research.hypothesis.abandonConversation', '放弃本次对话')}
            </Button>
          </Space>
        )}

        {aiLoading && <Spin tip={t('research.hypothesis.aiGenerating', 'AI 正在生成假设草稿...')}><div style={{ height: 100 }} /></Spin>}

        {aiError && (
          <Alert
            type="warning"
            message={t('research.hypothesis.aiUnavailable', 'AI 暂不可用，你仍可使用模板填写')}
            description={aiError}
            closable
            style={{ marginBottom: 12 }}
          />
        )}

        {aiDraft && (
          <Card size="small" style={{ marginBottom: 0 }}>
            <Alert
              type="info"
              message={aiDraft.disclaimer || t('research.hypothesis.disclaimer', '以上内容仅为研究假设参考，不构成交易建议，需通过数据验证。')}
              showIcon
              style={{ marginBottom: 8 }}
            />

            <div style={{ marginBottom: 8 }}>
              <Text strong>{t('research.hypothesis.aiTitle', '标题')}: </Text>
              <Text>{aiDraft.title}</Text>
            </div>
            <div style={{ marginBottom: 8 }}>
              <Text strong>{t('research.hypothesis.aiRationale', '经济学依据')}: </Text>
              <Paragraph ellipsis={{ rows: 2, expandable: true, symbol: '展开' }} style={{ margin: 0 }}>
                {aiDraft.economicRationale}
              </Paragraph>
            </div>
            <div style={{ marginBottom: 8 }}>
              <Text strong>{t('research.hypothesis.aiHorizon', '推荐周期')}: </Text>
              <Tag>{horizonLabel(aiDraft.horizonPreset)} ({aiDraft.targetHorizon})</Tag>
            </div>
            <div style={{ marginBottom: 8 }}>
              <Text strong>{t('research.hypothesis.aiDirection', '推荐方向')}: </Text>
              <Tag>{directionLabel(aiDraft.directionPreset)}</Tag>
            </div>
            {aiDraft.questions && aiDraft.questions.length > 0 && (
              <div style={{ marginBottom: 8 }}>
                <Text strong>{t('research.hypothesis.aiQuestions', '待明确问题')}: </Text>
                <ul style={{ margin: '4px 0', paddingLeft: 20 }}>
                  {aiDraft.questions.map((q, i) => <li key={i}><Text type="secondary">{q}</Text></li>)}
                </ul>
              </div>
            )}
            {aiDraft.warnings && aiDraft.warnings.length > 0 && (
              <div style={{ marginBottom: 8 }}>
                <Text strong type="warning">{t('research.hypothesis.aiWarnings', '注意事项')}: </Text>
                <ul style={{ margin: '4px 0', paddingLeft: 20 }}>
                  {aiDraft.warnings.map((w, i) => <li key={i}><Text type="warning">{w}</Text></li>)}
                </ul>
              </div>
            )}

            <Divider style={{ margin: '8px 0' }} />

            <Space wrap>
              <Button type="primary" icon={<CheckOutlined />} onClick={() => applyDraftToForm()}>
                {t('research.hypothesis.aiApplyAll', '全部填入')}
              </Button>
              <Button onClick={() => applyDraftToForm(['title'])}>
                {t('research.hypothesis.aiApplyTitle', '使用标题')}
              </Button>
              <Button onClick={() => applyDraftToForm(['target_horizon'])}>
                {t('research.hypothesis.aiApplyHorizon', '使用周期')}
              </Button>
              <Button onClick={() => applyDraftToForm(['expected_direction'])}>
                {t('research.hypothesis.aiApplyDirection', '使用方向')}
              </Button>
              <Button onClick={() => applyDraftToForm(['economic_rationale'])}>
                {t('research.hypothesis.aiApplyRationale', '使用依据')}
              </Button>
              <Button onClick={() => applyDraftToForm(['success_criteria_json'])}>
                {t('research.hypothesis.aiApplyCriteria', '使用验证标准')}
              </Button>
              <Button icon={<CloseOutlined />} onClick={() => setAiDraft(null)} danger>
                {t('research.hypothesis.aiIgnore', '忽略')}
              </Button>
            </Space>
          </Card>
        )}
      </Card>

      {/* ── Hypothesis Create Form (doc §7) ── */}
      <Card size="small" style={{ marginBottom: 12 }}>
        <Form form={form} layout="vertical" onFinish={handleConfirmCreate}>
          <Space size="large" wrap align="start">
            <Form.Item
              name="title"
              label={t('research.hypothesis.title', '标题')}
              rules={[{ required: true, message: t('research.hypothesis.titleRequired', '请输入标题') }]}
            >
              <Input
                placeholder={t('research.hypothesis.titleHint', '如：美元走弱环境下黄金上涨倾向研究')}
                style={{ width: 320 }}
              />
            </Form.Item>

            <Form.Item
              name="economicRationale"
              label={
                <Tooltip title={t('research.hypothesis.rationaleHint', '说明这个想法背后的市场机制、可观察变量、可能成立的原因，以及什么情况下可能失效。')}>
                  <Space>
                    {t('research.hypothesis.whyLabel', '为什么你认为它会发生？')}
                    <QuestionCircleOutlined />
                  </Space>
                </Tooltip>
              }
              rules={[{ required: true, min: 30, message: t('research.hypothesis.rationaleRequired', '≥30字') }]}
            >
              <TextArea
                placeholder={t('research.hypothesis.rationalePlaceholder', '解释为何该因子应存在预测力...')}
                style={{ width: 320 }}
                rows={2}
              />
            </Form.Item>

            <Form.Item label={t('research.hypothesis.horizon', '观察周期')}>
              <Radio.Group
                value={selectedHorizon}
                onChange={e => {
                  setSelectedHorizon(e.target.value);
                  handleExplainHorizon(aiIdea || form.getFieldValue('title') || '');
                }}
                optionType="button"
                buttonStyle="solid"
                size="small"
              >
                {HORIZON_OPTIONS.map(o => (
                  <Tooltip key={o.value} title={o.desc}>
                    <Radio.Button value={o.value}>{o.label}</Radio.Button>
                  </Tooltip>
                ))}
              </Radio.Group>
              {horizonExplanation && (
                <div style={{ marginTop: 4 }}>
                  <Text type="secondary" style={{ fontSize: 12 }}>{horizonExplanation}</Text>
                </div>
              )}
            </Form.Item>

            <Form.Item label={t('research.hypothesis.direction', '预期方向')}>
              <Radio.Group
                value={selectedDirection}
                onChange={e => {
                  setSelectedDirection(e.target.value);
                  handleExplainDirection(aiIdea || form.getFieldValue('title') || '');
                }}
                optionType="button"
                buttonStyle="solid"
                size="small"
              >
                {DIRECTION_OPTIONS.map(o => (
                  <Tooltip key={o.value} title={o.desc}>
                    <Radio.Button value={o.value}>{o.label}</Radio.Button>
                  </Tooltip>
                ))}
              </Radio.Group>
              {directionExplanation && (
                <div style={{ marginTop: 4 }}>
                  <Text type="secondary" style={{ fontSize: 12 }}>{directionExplanation}</Text>
                </div>
              )}
            </Form.Item>

            <Form.Item label=" ">
              <Button type="primary" htmlType="submit" icon={<PlusOutlined />} loading={creating}>
                {t('research.hypothesis.create', '登记假设')}
              </Button>
            </Form.Item>
          </Space>

          {/* ── Advanced Fields (doc §7.2) ── */}
          <Collapse
            activeKey={showAdvanced ? ['advanced'] : []}
            onChange={keys => setShowAdvanced(keys.includes('advanced'))}
            style={{ marginTop: 8 }}
            size="small"
            ghost
          >
            <Panel header={t('research.hypothesis.advancedFields', '高级字段')} key="advanced">
              <Space size="large" wrap align="start">
                <Form.Item name="description" label={t('research.hypothesis.description', '描述')}>
                  <TextArea placeholder={t('research.hypothesis.descriptionHint', '补充研究对象的详细说明')} style={{ width: 320 }} rows={2} />
                </Form.Item>
                <Form.Item name="targetHorizon" label={t('research.hypothesis.targetHorizon', '目标周期 (原始值)')}>
                  <Input placeholder="swing:20D" style={{ width: 160 }} />
                </Form.Item>
                <Form.Item name="expectedDirection" label={t('research.hypothesis.expectedDirection', '预期方向 (原始值)')}>
                  <Input placeholder="bullish" style={{ width: 160 }} />
                </Form.Item>
                <Form.Item name="targetUniverseJson" label={t('research.hypothesis.targetUniverse', '研究对象')}>
                  <TextArea placeholder='{"symbols": ["XAUUSD"]}' style={{ width: 280 }} rows={2} />
                </Form.Item>
                <Form.Item name="successCriteriaJson" label={t('research.hypothesis.successCriteria', '验证标准')}>
                  <TextArea placeholder='{"metric": "sharpe_ratio", "threshold": 0.5}' style={{ width: 280 }} rows={2} />
                </Form.Item>
              </Space>
            </Panel>
          </Collapse>
        </Form>
      </Card>

      {/* ── Hypothesis List (doc §14.3) ── */}
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 12 }}>
        <Text strong>{t('research.tabs.hypotheses')}</Text>
        <Button icon={<ReloadOutlined />} onClick={fetchData} loading={loading}>
          {t('research.hypothesis.refresh', '刷新')}
        </Button>
      </div>
      <Table size="small" dataSource={data} rowKey="hypothesisId" loading={loading} columns={columns} />

      {/* ── Confirmation Modal (doc §7.3) ── */}
      <Modal
        title={t('research.hypothesis.confirmTitle', '确认创建研究假设')}
        open={confirmModal}
        onOk={() => {
          setConfirmModal(false);
          doCreate(pendingValues);
        }}
        onCancel={() => setConfirmModal(false)}
        okText={t('research.hypothesis.confirm', '确认创建')}
        cancelText={t('research.hypothesis.cancel', '取消')}
      >
        {pendingValues && (
          <div>
            <p><Text strong>{t('research.hypothesis.title', '标题')}: </Text>{pendingValues.title}</p>
            <p><Text strong>{t('research.hypothesis.horizon', '周期')}: </Text>{displayHorizon(pendingValues.targetHorizon || selectedHorizon)}</p>
            <p><Text strong>{t('research.hypothesis.direction', '方向')}: </Text>{displayDirection(pendingValues.expectedDirection || selectedDirection)}</p>
            <p><Text strong>{t('research.hypothesis.rationale', '依据')}: </Text>
              <Paragraph ellipsis={{ rows: 2 }} style={{ margin: 0 }}>
                {pendingValues.economicRationale}
              </Paragraph>
            </p>
            {aiDraft && (
              <p><Text strong>{t('research.hypothesis.aiSource', 'AI 辅助来源')}: </Text>
                <Tag color="purple"><RobotOutlined /> {aiDraft.assistantTraceId?.slice(0, 8)}</Tag>
              </p>
            )}
          </div>
        )}
      </Modal>
    </div>
  );
};
export default HypothesesPage;

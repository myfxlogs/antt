import React, { useCallback, useEffect, useMemo, useState } from "react";
import {
  Alert,
  Button,
  Card,
  Col,
  Descriptions,
  Form,
  Input,
  message,
  Row,
  Select,
  Space,
  Spin,
  Tag,
  Typography,
} from "antd";
import { RobotOutlined } from "@ant-design/icons";
import { useNavigate, useParams, useSearchParams } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { accountApi } from "@/client/account";
import { strategyIdeApi } from "@/client/strategyIde";
import { strategyTemplateApi } from "@/client/strategy";
import { pythonStrategyApi } from "@/client/pythonStrategy";
import { marketApi } from "@/client/market";
import { codeAssistApi } from "@/client/codeAssist";
import { getErrorMessage } from "@/utils/error";
import { marketRegimeApi, type MarketRegimeModel } from "@/client/marketRegime";
import { DEFAULT_TEMPLATES } from "./StrategyTemplatePage.defaults";
import type { StrategyMetadata } from "@/gen/strategy_ide_pb";
import type { MarketRegime } from "@/gen/market_regime_pb";
import { isFeatureEnabled } from "@/config/features";
import BacktestRunDrawer from "@/components/strategy/BacktestRunDrawer";
import { ProductComplianceBanner } from "@/components/product/ProductComplianceBanner";
import {
  loadMarketRegimeWorkspaceSnapshot,
  type MarketRegimeWorkspaceSnapshot,
} from "@/utils/marketRegimeWorkspace";
import { usePageQuery } from "@/hooks/usePageQuery";
import { usePrefillRegimeModelField } from "@/hooks/usePrefillRegimeModelField";

const { Title, Paragraph, Text } = Typography;

const DEFAULT_CODE = `# @strategyType SignalStrategy
# @name NewStrategy
# @description 在 IDE 中编辑后保存或回测

def run(context):
    close = context.get("close") or []
    sym = context.get("symbol", "EURUSD")
    if len(close) < 5:
        return {"signal": "hold", "symbol": sym, "confidence": 0.3, "risk_level": "low", "reason": "warmup"}
    return {"signal": "hold", "symbol": sym, "confidence": 0.5, "risk_level": "low", "reason": "edit_me"}
`;

export default function StrategyIdePage() {
  const { t, i18n } = useTranslation();
  const { templateId } = useParams();
  const [searchParams] = useSearchParams();
  const navigate = useNavigate();
  const focus = searchParams.get("focus") || "";

  const [loading, setLoading] = useState(true);
  const [code, setCode] = useState(DEFAULT_CODE);
  const [meta, setMeta] = useState<StrategyMetadata | null>(null);
  const [validating, setValidating] = useState(false);
  const [previewing, setPreviewing] = useState(false);
  const [accounts, setAccounts] = useState<any[]>([]);
  const [symbols, setSymbols] = useState<{ value: string; label: string }[]>([]);
  const [ctxTf, setCtxTf] = useState<string[]>(["M15", "H1", "H4", "D1"]);
  const [backtestMsg, setBacktestMsg] = useState<string>("");
  const [runDrawerOpen, setRunDrawerOpen] = useState(false);
  const [activeRunId, setActiveRunId] = useState<string>("");
  const [cancelingRun, setCancelingRun] = useState(false);
  const [aiInstruction, setAiInstruction] = useState("");
  const [aiReviseLoading, setAiReviseLoading] = useState(false);
  const [ideRegime, setIdeRegime] = useState<MarketRegime | null>(null);
  const [ideRegimeLoading, setIdeRegimeLoading] = useState(false);
  const [ideRegimeErr, setIdeRegimeErr] = useState("");
  const [workspaceSnap, setWorkspaceSnap] = useState<MarketRegimeWorkspaceSnapshot | null>(null);
  const [workspaceBannerDismissed, setWorkspaceBannerDismissed] = useState(false);

  const [form] = Form.useForm();
  const accountIdW = Form.useWatch("accountId", form);
  const symbolW = Form.useWatch("symbol", form);
  const timeframeW = Form.useWatch("timeframe", form);
  const regimeModelIdW = Form.useWatch("regimeModelId", form);

  const loadRegimeModels = useCallback(
    () =>
      isFeatureEnabled("market_regime")
        ? marketRegimeApi.listModels(100, 0).then((res) => (res.models || []) as MarketRegimeModel[])
        : Promise.resolve([] as MarketRegimeModel[]),
    [],
  );
  const { data: regimeModels = [], loading: regimeModelsLoading } = usePageQuery(loadRegimeModels);

  const routeTplId = String(templateId || "").trim();

  const loadAccounts = useCallback(async () => {
    const list = ((await accountApi.list()) as any[]) || [];
    setAccounts(list.filter((a) => !a?.isDisabled && a?.status === "connected"));
  }, []);

  const resolveInitialCode = useCallback(async () => {
    if (!routeTplId) {
      return DEFAULT_CODE;
    }
    if (routeTplId.startsWith("default-")) {
      const hit = (DEFAULT_TEMPLATES || []).find((x: any) => String(x?.id) === routeTplId);
      if (hit?.code) return String(hit.code);
      return DEFAULT_CODE;
    }
    try {
      const tpl: any = await strategyTemplateApi.get(routeTplId);
      return String(tpl?.code || DEFAULT_CODE);
    } catch {
      message.error(t("strategy.ide.loadTemplateFailed", "无法加载模板"));
      return DEFAULT_CODE;
    }
  }, [routeTplId, t]);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      setLoading(true);
      try {
        await loadAccounts();
        let nextCode = await resolveInitialCode();
        const ctx = await strategyIdeApi.getIdeContext({
          templateId: routeTplId || undefined,
        });
        if (!cancelled && ctx.timeframes?.length) setCtxTf(ctx.timeframes);
        if (!cancelled && ctx.template?.code) nextCode = ctx.template.code;
        if (!cancelled) setCode(nextCode);
      } catch {
        /* ignore */
      } finally {
        if (!cancelled) setLoading(false);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [loadAccounts, resolveInitialCode, routeTplId]);

  useEffect(() => {
    const tmr = window.setTimeout(() => {
      void (async () => {
        try {
          const r = await strategyIdeApi.extractMetadata(code);
          setMeta(r.metadata || null);
        } catch {
          setMeta(null);
        }
      })();
    }, 500);
    return () => window.clearTimeout(tmr);
  }, [code]);

  usePrefillRegimeModelField(form, "regimeModelId", regimeModels);

  useEffect(() => {
    if (!isFeatureEnabled("market_regime") || loading) return;
    const aid = accountIdW != null && accountIdW !== "" ? String(accountIdW) : "";
    const sym = symbolW != null && symbolW !== "" ? String(symbolW) : "";
    const tf = timeframeW != null && timeframeW !== "" ? String(timeframeW) : "";
    const mid =
      regimeModelIdW != null && regimeModelIdW !== "" ? String(regimeModelIdW).trim() : "";
    if (!aid || !sym || !tf || !mid) {
      queueMicrotask(() => {
        setIdeRegime(null);
        setIdeRegimeErr("");
      });
      return;
    }
    const timer = window.setTimeout(() => {
      void (async () => {
        setIdeRegimeLoading(true);
        setIdeRegimeErr("");
        try {
          const row = await marketRegimeApi.detect({
            accountId: aid,
            symbol: sym,
            timeframe: tf,
            count: 120,
            modelId: mid,
          });
          setIdeRegime(row);
        } catch (e: unknown) {
          setIdeRegime(null);
          setIdeRegimeErr(String((e as { message?: string })?.message || e || "detect failed"));
        } finally {
          setIdeRegimeLoading(false);
        }
      })();
    }, 500);
    return () => window.clearTimeout(timer);
  }, [accountIdW, symbolW, timeframeW, regimeModelIdW, loading]);

  const accountOptions = useMemo(
    () =>
      (accounts || []).map((a) => ({
        value: String(a.id),
        label: `${a.name || a.login || a.id} (${a.platform || ""})`,
      })),
    [accounts],
  );

  const onAccountChange = useCallback(async (aid: string) => {
    if (!aid) {
      setSymbols([]);
      return;
    }
    try {
      const list = await marketApi.getSymbols(aid);
      const seen = new Set<string>();
      const opts = (list || [])
        .map((s: any) => String(s?.symbol || "").trim())
        .filter((v: string) => v && !seen.has(v) && (seen.add(v), true))
        .map((v: string) => ({ value: v, label: v }));
      setSymbols(opts);
    } catch {
      setSymbols([]);
    }
  }, []);

  const onValidate = async () => {
    setValidating(true);
    try {
      const r = await strategyIdeApi.validateDraft(code);
      if (r.valid) message.success(t("strategy.ide.validateOk", "质检通过"));
      else message.error(r.errors?.[0] || t("strategy.ide.validateFail", "质检未通过"));
      if (r.warnings?.length) {
        message.warning(r.warnings.slice(0, 2).join(" · "));
      }
      if (r.metadata) setMeta(r.metadata);
    } catch (e: any) {
      message.error(String(e?.message || e));
    } finally {
      setValidating(false);
    }
  };

  const onPreview = async () => {
    const v = await form.validateFields().catch(() => null);
    if (!v) return;
    setPreviewing(true);
    try {
      const r = await strategyIdeApi.previewSignals({
        code,
        accountId: String(v.accountId),
        symbol: String(v.symbol),
        timeframe: String(v.timeframe),
      });
      if (!r.success) {
        message.error(r.error || t("strategy.ide.previewFailed", "预览失败"));
        return;
      }
      message.success(
        `${t("strategy.ide.previewOk", "最新信号")}: ${r.signal?.signalType || "-"}`,
      );
    } catch (e: any) {
      message.error(String(e?.message || e));
    } finally {
      setPreviewing(false);
    }
  };

  const onSaveDraft = async () => {
    setValidating(true);
    try {
      const r = await strategyIdeApi.validateDraft(code);
      if (!r.valid) {
        message.error(r.errors?.[0] || t("strategy.ide.saveBlocked", "请先通过质检"));
        return;
      }
      let tid = routeTplId;
      if (!tid || tid.startsWith("default-")) {
        const draft = await strategyTemplateApi.createTemplateDraft({
          name: meta?.name || "IDE Draft",
        });
        tid = String((draft as any)?.id || "");
        if (!tid) throw new Error("no id");
        await strategyTemplateApi.updateTemplateDraft({
          id: tid,
          code,
          description: meta?.description || "",
        });
        navigate(`/strategy/ide/${encodeURIComponent(tid)}`, { replace: true });
        message.success(t("strategy.ide.draftCreated", "草稿已创建"));
        return;
      }
      const st = String((await strategyTemplateApi.get(tid) as any)?.status || "").toLowerCase();
      if (st === "draft") {
        await strategyTemplateApi.updateTemplateDraft({ id: tid, code });
      } else {
        await strategyTemplateApi.update({ id: tid, code });
      }
      message.success(t("common.saved", "已保存"));
    } catch (e: any) {
      message.error(String(e?.message || e));
    } finally {
      setValidating(false);
    }
  };

  const onOpenExperiments = () => {
    const tid = routeTplId && !routeTplId.startsWith("default-") ? routeTplId : "";
    if (tid) {
      navigate(`/strategy/experiments?templateId=${encodeURIComponent(tid)}`);
      return;
    }
    navigate("/strategy/experiments");
  };

  const onOpenBacktest = () => {
    const tid = routeTplId && !routeTplId.startsWith("default-") ? routeTplId : "";
    if (tid) {
      navigate(`/strategy/templates?templateId=${encodeURIComponent(tid)}&focus=backtest`);
      return;
    }
    navigate("/strategy/templates");
  };

  const ideReturnPath = useMemo(() => {
    const p = `/strategy/ide${routeTplId ? `/${encodeURIComponent(routeTplId)}` : ""}`;
    const q = focus ? `?focus=${encodeURIComponent(focus)}` : "";
    return `${p}${q}`;
  }, [routeTplId, focus]);

  const onOpenDebate = () => {
    try {
      sessionStorage.setItem("ant.ide.strategyCodeDraft", code);
    } catch {
      /* ignore */
    }
    navigate(`/ai/debate?returnTo=${encodeURIComponent(ideReturnPath)}`);
  };

  const onAiRevise = async () => {
    if (!code.trim()) {
      message.warning(t("strategy.ide.ai.noCode", "请先编写策略代码"));
      return;
    }
    setAiReviseLoading(true);
    try {
      let regimePrefix = "";
      if (ideRegime?.regime) {
        regimePrefix =
          "\n\n[Read-only market regime context — informational only; do not trade, schedule, or publish from this text alone]\n" +
          JSON.stringify({
            regime: ideRegime.regime,
            confidence: ideRegime.confidence,
            modelVersion: ideRegime.modelVersion,
            strategyFamilies: ideRegime.strategyFamilies || [],
          }) +
          "\n\n";
      }
      const inst =
        regimePrefix +
        (aiInstruction.trim() ||
          t(
            "strategy.ide.ai.defaultInstruction",
            "在保持 run(context) 与 @strategyType 注释的前提下优化策略逻辑与可读性。",
          ));
      const out = await codeAssistApi.revise({ code, instruction: inst, locale: i18n.language });
      const next = String(out.python || "").trim();
      if (!next) {
        message.error(t("strategy.ide.ai.emptyResult", "模型未返回可替换代码"));
        return;
      }
      setCode(next);
      message.success(t("strategy.ide.ai.revised", "已应用 AI 修订"));
    } catch (e: unknown) {
      message.error(
        getErrorMessage(
          e,
          t("strategy.ide.ai.reviseFailed", { defaultValue: "AI revision failed." }),
        ),
      );
    } finally {
      setAiReviseLoading(false);
    }
  };

  useEffect(() => {
    const aid = form.getFieldValue("accountId");
    if (aid) queueMicrotask(() => void onAccountChange(String(aid)));
  }, [accounts, form, onAccountChange]);

  useEffect(() => {
    if (loading || !isFeatureEnabled("market_regime")) {
      return;
    }
    const snap = loadMarketRegimeWorkspaceSnapshot();
    if (!snap) {
      queueMicrotask(() => setWorkspaceSnap(null));
      return;
    }
    const ok = (accounts || []).some((a) => String(a?.id) === snap.accountId);
    queueMicrotask(() => setWorkspaceSnap(ok ? snap : null));
  }, [loading, accounts]);

  const applyWorkspaceRegime = useCallback(() => {
    if (!workspaceSnap) return;
    const mid =
      workspaceSnap.modelId &&
      regimeModels.some((m) => m.id === workspaceSnap.modelId)
        ? workspaceSnap.modelId
        : form.getFieldValue("regimeModelId");
    form.setFieldsValue({
      accountId: workspaceSnap.accountId,
      symbol: workspaceSnap.symbol,
      timeframe: workspaceSnap.timeframe,
      regimeModelId: mid,
    });
    void onAccountChange(workspaceSnap.accountId);
    setWorkspaceBannerDismissed(true);
    message.success(t("strategy.ide.workspaceRegimeApplied"));
  }, [workspaceSnap, form, onAccountChange, regimeModels, t]);

  if (loading) {
    return (
      <div className="flex justify-center py-16">
        <Spin size="large" />
      </div>
    );
  }

  return (
    <div style={{ padding: 16, maxWidth: 1400, margin: "0 auto" }}>
      <ProductComplianceBanner />
      <Space orientation="vertical" size="middle" style={{ width: "100%" }}>
        <Row justify="space-between" align="middle" gutter={[8, 8]}>
          <Col>
            <Title level={4} style={{ margin: 0 }}>
              {t("strategy.ide.title", "Strategy IDE")}
            </Title>
            <Paragraph type="secondary" style={{ marginBottom: 0 }}>
              {t("strategy.ide.subtitle", "单页编辑、元数据、预览与保存草稿")}
            </Paragraph>
          </Col>
          <Col>
            <Space wrap>
              <Button onClick={() => navigate("/strategy/templates")}>
                {t("strategy.ide.backToList", "模板列表")}
              </Button>
              {isFeatureEnabled("strategy_experiment") ? (
                <Button onClick={onOpenExperiments}>{t("strategy.ide.experiments", "实验")}</Button>
              ) : null}
              <Button onClick={onOpenBacktest}>{t("strategy.ide.fullBacktest", "完整回测…")}</Button>
            </Space>
          </Col>
        </Row>

        {focus === "backtest" ? (
          <Alert type="info" showIcon message={t("strategy.ide.backtestHint", "完整区间回测请在模板页提交（Job+SSE）。")} />
        ) : null}

        {workspaceSnap && !workspaceBannerDismissed ? (
          <Alert
            type="info"
            showIcon
            message={t("strategy.ide.workspaceRegimeTitle")}
            description={t("strategy.ide.workspaceRegimeBody", {
              regime: workspaceSnap.regime,
              symbol: workspaceSnap.symbol,
              timeframe: workspaceSnap.timeframe,
            })}
            action={
              <Space>
                <Button size="small" type="primary" onClick={() => applyWorkspaceRegime()}>
                  {t("strategy.ide.workspaceRegimeApply")}
                </Button>
                <Button size="small" onClick={() => setWorkspaceBannerDismissed(true)}>
                  {t("strategy.ide.workspaceRegimeDismiss")}
                </Button>
              </Space>
            }
          />
        ) : null}

        <Card size="small" title={t("strategy.ide.contextCard", "回测上下文")}>
          <Form
            form={form}
            layout="vertical"
            initialValues={{
              accountId: accounts[0]?.id ? String(accounts[0].id) : undefined,
              symbol: "EURUSD",
              timeframe: "H1",
            }}
            onValuesChange={(changed) => {
              if (changed.accountId) void onAccountChange(String(changed.accountId));
            }}
          >
            <Row gutter={12}>
              <Col xs={24} md={6}>
                <Form.Item name="accountId" label={t("strategy.ide.account", "账户")} rules={[{ required: true }]}>
                  <Select options={accountOptions} showSearch optionFilterProp="label" />
                </Form.Item>
              </Col>
              <Col xs={24} md={6}>
                <Form.Item name="symbol" label={t("strategy.ide.symbol", "品种")} rules={[{ required: true }]}>
                  <Select options={symbols} showSearch optionFilterProp="label" />
                </Form.Item>
              </Col>
              <Col xs={24} md={6}>
                <Form.Item name="timeframe" label={t("strategy.ide.timeframe", "周期")} rules={[{ required: true }]}>
                  <Select options={ctxTf.map((x) => ({ value: x, label: x }))} />
                </Form.Item>
              </Col>
              {isFeatureEnabled("market_regime") ? (
                <Col xs={24} md={6}>
                  <Form.Item
                    name="regimeModelId"
                    label={t("strategy.ide.regimeModel", "体制模型")}
                    rules={[{ required: true, message: t("strategy.ide.regimeModelRequired", "请选择体制模型") }]}
                  >
                    <Select
                      showSearch
                      optionFilterProp="label"
                      loading={regimeModelsLoading}
                      placeholder={t("strategy.ide.regimeModelPlaceholder", "选择已保存的规则模型")}
                      options={regimeModels.map((m) => ({ value: m.id, label: `${m.name} · ${m.version}` }))}
                      disabled={regimeModels.length === 0}
                    />
                  </Form.Item>
                </Col>
              ) : null}
            </Row>
          </Form>
        </Card>

        {(isFeatureEnabled("ai") || isFeatureEnabled("debate_v2")) && (
          <Card
            size="small"
            title={
              <Space>
                <RobotOutlined />
                {t("strategy.ide.ai.title", "AI 辅助")}
              </Space>
            }
          >
            <Paragraph type="secondary" style={{ marginTop: 0 }}>
              {t(
                "strategy.ide.ai.intro",
                "生成走多智能体辩论；修订走 CodeAssist Unary（不替代发布/调度风控）。",
              )}
            </Paragraph>
            <Alert type="info" showIcon className="mb-2" title={t("product.ai.notAdviceShort")} />
            <Alert
              type="warning"
              showIcon
              style={{ marginBottom: 8 }}
              message={t("strategy.ide.ai.tierAlertTitle", "L1 同步修订 vs L3+ 多轮")}
              description={t(
                "strategy.ide.ai.tierAlertBody",
                "本页「AI 修订」为 L1（Unary）：仅改写策略代码，不会发布模板、启用调度或下实盘单。多轮与长任务请走辩论台（Job + SSE）。",
              )}
            />
            <Space wrap orientation="vertical" style={{ width: "100%" }}>
              {isFeatureEnabled("debate_v2") ? (
                <Button type="primary" onClick={onOpenDebate}>
                  {t("strategy.ide.ai.openDebate", "多智能体生成策略")}
                </Button>
              ) : null}
              {isFeatureEnabled("ai") ? (
                <>
                  <Input.TextArea
                    rows={3}
                    value={aiInstruction}
                    onChange={(e) => setAiInstruction(e.target.value)}
                    placeholder={t(
                      "strategy.ide.ai.instructionPh",
                      "可选：描述希望如何修改当前代码（留空则使用默认优化指令）",
                    )}
                  />
                  <Button loading={aiReviseLoading} onClick={onAiRevise}>
                    {t("strategy.ide.ai.revise", "AI 修订当前代码")}
                  </Button>
                </>
              ) : null}
            </Space>
          </Card>
        )}

        <Row gutter={12}>
          <Col xs={24} lg={14}>
            <Card
              size="small"
              title={t("strategy.ide.code", "Python 策略")}
              extra={
                <Space>
                  <Button loading={validating} onClick={onValidate}>
                    {t("strategy.ide.validate", "代码质检")}
                  </Button>
                  <Button type="primary" loading={previewing} onClick={onPreview}>
                    {t("strategy.ide.preview", "预览信号")}
                  </Button>
                  <Button onClick={onSaveDraft}>{t("strategy.ide.save", "保存")}</Button>
                </Space>
              }
            >
              <Input.TextArea
                value={code}
                onChange={(e) => setCode(e.target.value)}
                rows={22}
                style={{ fontFamily: "ui-monospace, monospace", fontSize: 13 }}
              />
            </Card>
          </Col>
          <Col xs={24} lg={10}>
            <Card size="small" title={t("strategy.ide.metadata", "StrategyMetadata")}>
              {meta ? (
                <Descriptions column={1} size="small" bordered>
                  <Descriptions.Item label="strategy_type">
                    <Text strong>{meta.strategyType || "—"}</Text>
                  </Descriptions.Item>
                  <Descriptions.Item label="name">{meta.name || "—"}</Descriptions.Item>
                  <Descriptions.Item label="description">
                    <span style={{ whiteSpace: "pre-wrap" }}>{meta.description || "—"}</span>
                  </Descriptions.Item>
                  <Descriptions.Item label="parameters">
                    {(meta.parameters || []).length === 0 ? (
                      "—"
                    ) : (
                      <ul style={{ margin: 0, paddingLeft: 18 }}>
                        {(meta.parameters || []).map((p) => (
                          <li key={p.key}>
                            <Text code>{p.key}</Text> ({p.valueType}) = {p.defaultValue || "?"}{" "}
                            {p.description ? <Text type="secondary">{p.description}</Text> : null}
                          </li>
                        ))}
                      </ul>
                    )}
                  </Descriptions.Item>
                  <Descriptions.Item label="risk_defaults">
                    {Object.keys(meta.riskDefaults || {}).length === 0
                      ? "—"
                      : JSON.stringify(meta.riskDefaults)}
                  </Descriptions.Item>
                  <Descriptions.Item label="warnings">
                    {(meta.warnings || []).length ? (meta.warnings || []).join(" · ") : "—"}
                  </Descriptions.Item>
                </Descriptions>
              ) : (
                <Text type="secondary">{t("strategy.ide.noMetadata", "等待解析…")}</Text>
              )}
            </Card>
            <Card
              size="small"
              style={{ marginTop: 12 }}
              title={t("strategy.ide.regimeCardTitle", "市场 Regime（只读）")}
              extra={
                <Button type="link" size="small" style={{ padding: 0 }} onClick={() => navigate("/strategy/market-regime")}>
                  {t("strategy.ide.regimeFullPage", "完整检测页")}
                </Button>
              }
            >
              {!isFeatureEnabled("market_regime") ? (
                <Text type="secondary">
                  {t("strategy.ide.regimeDisabled", "当前构建未启用 market_regime 能力。")}
                </Text>
              ) : ideRegimeLoading ? (
                <Spin size="small" />
              ) : ideRegimeErr ? (
                <Text type="danger">{ideRegimeErr}</Text>
              ) : ideRegime ? (
                <Descriptions column={1} size="small" bordered>
                  <Descriptions.Item label={t("strategy.marketRegimeDetect.descriptions.regime")}>
                    <Tag color="blue">{ideRegime.regime}</Tag>
                  </Descriptions.Item>
                  <Descriptions.Item label={t("strategy.marketRegimeDetect.descriptions.confidence")}>
                    {(ideRegime.confidence * 100).toFixed(1)}%
                  </Descriptions.Item>
                  <Descriptions.Item label={t("strategy.marketRegimeDetect.descriptions.modelVersion")}>
                    {ideRegime.modelVersion || "—"}
                  </Descriptions.Item>
                  <Descriptions.Item label={t("strategy.marketRegimeDetect.descriptions.strategyFamilies")}>
                    {(ideRegime.strategyFamilies || []).length ? (ideRegime.strategyFamilies || []).join(", ") : "—"}
                  </Descriptions.Item>
                </Descriptions>
              ) : (
                <Text type="secondary">
                  {t(
                    "strategy.ide.regimeNeedContext",
                    "请选择账户、品种、周期与体制模型；将按当前选择自动探测市场状态。",
                  )}
                </Text>
              )}
            </Card>
          </Col>
        </Row>

        <Card size="small" title={t("strategy.ide.bottomTitle", "回测与任务")}>
          <Space wrap>
            {activeRunId ? (
              <Button onClick={() => setRunDrawerOpen(true)}>
                {t("strategy.ide.openRunDrawer", "查看回测指标与明细")}
              </Button>
            ) : null}
            <Button
              onClick={async () => {
                const v = await form.validateFields().catch(() => null);
                if (!v) return;
                setBacktestMsg("");
                try {
                  const resp = await pythonStrategyApi.startBacktestRun({
                    code,
                    accountId: String(v.accountId),
                    symbol: String(v.symbol),
                    timeframe: String(v.timeframe),
                    initialCapital: 10000,
                    mode: "KLINE_RANGE",
                    from: new Date(Date.now() - 7 * 86400000),
                    to: new Date(),
                    templateId:
                      routeTplId && !routeTplId.startsWith("default-")
                        ? routeTplId
                        : undefined,
                  });
                  const rid = String(resp?.runId || "");
                  setBacktestMsg(rid);
                  if (rid) {
                    setActiveRunId(rid);
                    setRunDrawerOpen(true);
                  }
                  message.success(t("strategy.ide.backtestQueued", "回测任务已提交"));
                } catch (e: any) {
                  message.error(String(e?.message || e));
                }
              }}
            >
              {t("strategy.ide.quickBacktest", "快速回测（7 天）")}
            </Button>
            {backtestMsg ? <Text code>run: {backtestMsg}</Text> : null}
          </Space>
        </Card>

        <BacktestRunDrawer
          open={runDrawerOpen && !!activeRunId}
          runId={activeRunId}
          onClose={() => setRunDrawerOpen(false)}
          onCancel={async () => {
            if (!activeRunId) return;
            setCancelingRun(true);
            try {
              await pythonStrategyApi.cancelBacktestRun(activeRunId);
              message.info(t("strategy.ide.runCancelRequested", "已请求取消该回测任务"));
            } catch (e: any) {
              message.error(String(e?.message || e));
            } finally {
              setCancelingRun(false);
            }
          }}
          canceling={cancelingRun}
        />
      </Space>
    </div>
  );
}

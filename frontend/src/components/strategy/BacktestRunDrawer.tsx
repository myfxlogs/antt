import React, { useEffect, useMemo, useState } from "react";
import { Alert, Button, Collapse, Descriptions, Modal, Space, Table, Tag, Typography } from "antd";
import type { ColumnsType } from "antd/es/table";
import dayjs from "dayjs";
import { useTranslation } from "react-i18next";
import { Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";

import { useWatchBacktestRun } from "@/hooks/useWatchBacktestRun";
import { backtestRunsApi, type BacktestTrade, type BacktestTradeSummary } from "@/client/backtestRuns";
import { isSucceededRun } from "@/pages/strategy/StrategyTemplatePage.utils";
import { BacktestFailureCategory, BacktestRunStatus } from "@/gen/backtest_run_pb";
import { RiskDecisionSource, RiskDecisionLevel } from "@/gen/risk_decision_pb";
import { ProductComplianceBanner } from "@/components/product/ProductComplianceBanner";

type Props = {
	open: boolean;
	runId: string;
	onClose: () => void;
	onCancel: () => void;
	canceling?: boolean;
};

const fmt = (n: number | null | undefined, digits = 4): string =>
	n === null || n === undefined || Number.isNaN(n) ? "-" : Number(n).toFixed(digits);

const fmtTs = (ms: number | undefined): string =>
	!ms || ms <= 0 ? "-" : dayjs(ms).format("YYYY-MM-DD HH:mm:ss");

function parseJsonObject(s?: string | null): Record<string, unknown> | null {
	if (!s || !String(s).trim()) return null;
	try {
		const v = JSON.parse(String(s)) as unknown;
		if (v && typeof v === "object" && !Array.isArray(v)) return v as Record<string, unknown>;
		return null;
	} catch {
		return null;
	}
}

function parseRiskWire(s?: string | null): { engine?: Record<string, unknown> | null; decisions: any[] } {
	const root = parseJsonObject(s);
	if (!root) return { decisions: [] };
	const decisions = Array.isArray((root as any).decisions) ? ((root as any).decisions as any[]) : [];
	const eng = (root as any).engine;
	const engine = eng && typeof eng === "object" ? (eng as Record<string, unknown>) : null;
	return { engine, decisions };
}

function failureCategoryLabel(cat: number, t: (k: string) => string): string {
	switch (cat) {
		case BacktestFailureCategory.NONE:
			return t("strategy.backtestRun.failureCategory.none");
		case BacktestFailureCategory.CODE_ERROR:
			return t("strategy.backtestRun.failureCategory.codeError");
		case BacktestFailureCategory.DATA_ERROR:
			return t("strategy.backtestRun.failureCategory.dataError");
		case BacktestFailureCategory.ACCOUNT_SYMBOL_ERROR:
			return t("strategy.backtestRun.failureCategory.accountSymbol");
		case BacktestFailureCategory.ENGINE_ERROR:
			return t("strategy.backtestRun.failureCategory.engineError");
		case BacktestFailureCategory.UNKNOWN:
			return t("strategy.backtestRun.failureCategory.unknown");
		default:
			return t("strategy.backtestRun.failureCategory.unspecified");
	}
}

// Use proto RiskDecisionSource/RiskDecisionLevel enums (Sprint A: unified risk decision).
function riskSourceLabel(n: number, t: (k: string) => string): string {
	switch (n) {
		case RiskDecisionSource.TEMPLATE:
			return t("strategy.backtestRun.risk.sourceTemplate");
		case RiskDecisionSource.BACKTEST:
			return t("strategy.backtestRun.risk.sourceBacktest");
		case RiskDecisionSource.SCHEDULE:
			return t("strategy.backtestRun.risk.sourceSchedule");
		case RiskDecisionSource.MANUAL:
			return t("strategy.backtestRun.risk.sourceManual");
		case RiskDecisionSource.AUTO:
			return t("strategy.backtestRun.risk.sourceAuto");
		case RiskDecisionSource.EXECUTION:
			return t("strategy.backtestRun.risk.sourceExecution");
		default:
			return "-";
	}
}

function riskLevelLabel(n: number, t: (k: string) => string): string {
	switch (n) {
		case RiskDecisionLevel.INFO:
			return t("strategy.backtestRun.risk.levelInfo");
		case RiskDecisionLevel.WARNING:
			return t("strategy.backtestRun.risk.levelWarning");
		case RiskDecisionLevel.REJECT:
			return t("strategy.backtestRun.risk.levelReject");
		default:
			return "-";
	}
}

const BacktestRunDrawer: React.FC<Props> = ({ open, runId, onClose, onCancel, canceling }) => {
	const { t } = useTranslation();
	const watched = useWatchBacktestRun(runId || null);
	const [trades, setTrades] = useState<BacktestTrade[]>([]);
	const [tradeSummary, setTradeSummary] = useState<BacktestTradeSummary | null>(null);
	const [tradesLoading, setTradesLoading] = useState(false);
	const [tradesError, setTradesError] = useState<string | null>(null);

	const isCompleted = isSucceededRun(watched.run);
	const run = watched.run as any;

	const costSnap = useMemo(() => parseJsonObject(run?.costModelSnapshotJson as string | undefined), [run]);
	const paramSnap = useMemo(() => parseJsonObject(run?.parameterSnapshotJson as string | undefined), [run]);
	const marketSnap = useMemo(() => parseJsonObject(run?.marketWindowSnapshotJson as string | undefined), [run]);
	const metaSnap = useMemo(() => parseJsonObject(run?.strategyMetadataJson as string | undefined), [run]);
	const riskWire = useMemo(() => parseRiskWire(run?.riskAssessmentJson as string | undefined), [run]);

	useEffect(() => {
		if (!open || !runId || !isCompleted) return;
		let cancelled = false;
		// eslint-disable-next-line react-hooks/set-state-in-effect
		setTradesLoading(true);
		setTradesError(null);
		backtestRunsApi
			.getTrades(runId)
			.then((result) => {
				if (cancelled) return;
				setTrades(result.trades);
				setTradeSummary(result.summary);
			})
			.catch((e: any) => {
				if (cancelled) return;
				setTradesError(e?.message || String(e));
			})
			.finally(() => {
				if (cancelled) return;
				setTradesLoading(false);
			});
		return () => {
			cancelled = true;
		};
	}, [open, runId, isCompleted]);

	const tradesActive = open && !!runId && isCompleted;
	const visibleTrades = tradesActive ? trades : [];
	const visibleTradeSummary = tradesActive ? tradeSummary : null;
	const visibleTradesError = tradesActive ? tradesError : null;

	const statusText = (() => {
		switch (watched.run?.status) {
			case 1:
				return t("strategy.backtestRun.status.queued");
			case 2:
				return t("strategy.backtestRun.status.running");
			case 3:
				return t("strategy.backtestRun.status.completed");
			case 4:
				return t("strategy.backtestRun.status.failed");
			case 5:
				return t("strategy.backtestRun.status.canceling");
			case 6:
				return t("strategy.backtestRun.status.canceled");
			default:
				return watched.run?.status != null ? String(watched.run.status) : "-";
		}
	})();

	const summary = useMemo(() => {
		if (!visibleTradeSummary || !visibleTradeSummary.count) return null;
		return t("strategy.backtestRun.trades.summary", {
			count: visibleTradeSummary.count,
			wins: visibleTradeSummary.wins,
			losses: visibleTradeSummary.losses,
			pnl: visibleTradeSummary.netPnl.toFixed(2),
		});
	}, [visibleTradeSummary, t]);

	const columns = useMemo<ColumnsType<BacktestTrade>>(
		() => [
			{ title: t("strategy.backtestRun.trades.ticket"), dataIndex: "ticket", key: "ticket", width: 70 },
			{
				title: t("strategy.backtestRun.trades.side"),
				dataIndex: "side",
				key: "side",
				width: 70,
				render: (v: string) => {
					const isBuy = String(v).toLowerCase() === "buy";
					return (
						<Tag color={isBuy ? "green" : "red"}>
							{isBuy ? t("strategy.backtestRun.trades.sideBuy") : t("strategy.backtestRun.trades.sideSell")}
						</Tag>
					);
				},
			},
			{
				title: t("strategy.backtestRun.trades.volume"),
				dataIndex: "volume",
				key: "volume",
				width: 80,
				render: (v: number) => fmt(v, 2),
			},
			{
				title: t("strategy.backtestRun.trades.openTime"),
				dataIndex: "open_ts",
				key: "open_ts",
				render: (v: number) => fmtTs(v),
			},
			{
				title: t("strategy.backtestRun.trades.openPrice"),
				dataIndex: "open_price",
				key: "open_price",
				width: 100,
				render: (v: number) => fmt(v, 5),
			},
			{
				title: t("strategy.backtestRun.trades.closeTime"),
				dataIndex: "close_ts",
				key: "close_ts",
				render: (v: number) => fmtTs(v),
			},
			{
				title: t("strategy.backtestRun.trades.closePrice"),
				dataIndex: "close_price",
				key: "close_price",
				width: 100,
				render: (v: number) => fmt(v, 5),
			},
			{
				title: t("strategy.backtestRun.trades.pnl"),
				dataIndex: "pnl",
				key: "pnl",
				width: 100,
				align: "right",
				render: (v: number) => (
					<Typography.Text type={v > 0 ? "success" : v < 0 ? "danger" : undefined}>{fmt(v, 2)}</Typography.Text>
				),
				sorter: (a, b) => a.pnl - b.pnl,
			},
			{
				title: t("strategy.backtestRun.trades.commission"),
				dataIndex: "commission",
				key: "commission",
				width: 100,
				render: (v: number) => fmt(v, 2),
			},
			{
				title: t("strategy.backtestRun.trades.reason"),
				dataIndex: "reason",
				key: "reason",
				width: 110,
				render: (v: string) => t(`strategy.backtestRun.trades.reasons.${v}`, { defaultValue: v || "-" }),
			},
		],
		[t],
	);

	const equityChartData = useMemo(
		() => (Array.isArray(watched.equityCurve) ? watched.equityCurve.map((v, i) => ({ i, equity: v })) : []),
		[watched.equityCurve],
	);

	const decisionColumns = useMemo<ColumnsType<any>>(
		() => [
			{ title: t("strategy.backtestRun.risk.colCode"), dataIndex: "code", key: "code", width: 200 },
			{
				title: t("strategy.backtestRun.risk.colLevel"),
				dataIndex: "level",
				key: "level",
				width: 100,
				render: (v: number) => riskLevelLabel(Number(v), t),
			},
			{
				title: t("strategy.backtestRun.risk.colSource"),
				dataIndex: "source",
				key: "source",
				width: 120,
				render: (v: number) => riskSourceLabel(Number(v), t),
			},
			{ title: t("strategy.backtestRun.risk.colMessage"), dataIndex: "message", key: "message" },
			{
				title: t("strategy.backtestRun.risk.colSuggested"),
				dataIndex: "suggested_action",
				key: "suggested_action",
				width: 200,
				render: (_: unknown, row: any) => row.suggested_action || row.suggestedAction || "-",
			},
		],
		[t],
	);

	const configKv = useMemo(() => {
		const rows: { k: string; v: string }[] = [];
		const addObj = (prefix: string, o: Record<string, unknown> | null) => {
			if (!o) return;
			for (const [k, v] of Object.entries(o)) {
				if (v === null || v === undefined) continue;
				const val = typeof v === "object" ? JSON.stringify(v) : String(v);
				rows.push({ k: prefix ? `${prefix}.${k}` : k, v: val });
			}
		};
		addObj("", paramSnap);
		addObj("cost", costSnap);
		addObj("meta", metaSnap);
		addObj("market", marketSnap);
		return rows;
	}, [paramSnap, costSnap, metaSnap, marketSnap]);

	const showExplain = watched.isTerminal && run;
	const isFailed = run?.status === BacktestRunStatus.FAILED;

	return (
		<Modal
			title={t("strategy.backtestRun.title")}
			open={open}
			onCancel={onClose}
			destroyOnClose
			width={1100}
			styles={{ body: { maxHeight: "calc(100vh - 200px)", overflowY: "auto" } }}
			footer={
				<Space>
					{watched.isTerminal ? (
						<Button disabled>{statusText || t("strategy.backtestRun.status.ended")}</Button>
					) : (
						<Button onClick={onCancel} loading={!!canceling} disabled={!runId || watched.isTerminal}>
							{t("strategy.backtestRun.actions.cancel")}
						</Button>
					)}
					<Button type="primary" onClick={onClose}>
						{t("common.close", { defaultValue: "Close" })}
					</Button>
				</Space>
			}
		>
			{watched.loading ? (
				<Alert type="info" title={t("common.loading")} />
			) : watched.error ? (
				<Alert type="error" title={watched.error} />
			) : (
				<>
					<ProductComplianceBanner />
					{watched.run?.status === 1 ? (
						<Alert type="info" title={t("strategy.backtestRun.hints.queued")} />
					) : watched.run?.status === 2 ? (
						<Alert type="info" title={t("strategy.backtestRun.hints.running")} />
					) : watched.run?.status === 5 ? (
						<Alert type="warning" title={t("strategy.backtestRun.hints.canceling")} />
					) : null}
					<Descriptions size="small" column={1} bordered>
						<Descriptions.Item label={t("strategy.backtestRun.fields.status")}>{statusText}</Descriptions.Item>
						<Descriptions.Item label={t("strategy.backtestRun.fields.error")}>{watched.run?.error || "-"}</Descriptions.Item>
						{isFailed ? (
							<Descriptions.Item label={t("strategy.backtestRun.fields.failureCategory")}>
								{failureCategoryLabel(Number(run?.failureCategory ?? 0), t)}
							</Descriptions.Item>
						) : null}
					</Descriptions>

					{showExplain ? (
						<>
							<div className="mt-4" />
							<Collapse
								defaultActiveKey={["config", "overview"]}
								items={[
									{
										key: "config",
										label: t("strategy.backtestRun.layers.config"),
										children:
											configKv.length > 0 ? (
												<Descriptions size="small" column={1} bordered>
													{configKv.map((r) => (
														<Descriptions.Item key={r.k} label={r.k}>
															{r.v}
														</Descriptions.Item>
													))}
												</Descriptions>
											) : (
												<Typography.Text type="secondary">{t("strategy.backtestRun.layers.emptyConfig")}</Typography.Text>
											),
									},
									{
										key: "overview",
										label: t("strategy.backtestRun.layers.overview"),
										children: (
											<Descriptions size="small" column={2} bordered>
												<Descriptions.Item label={t("strategy.backtestRun.metrics.totalReturn")}>
													{isCompleted ? watched.metrics?.totalReturn ?? "-" : "-"}
												</Descriptions.Item>
												<Descriptions.Item label={t("strategy.backtestRun.metrics.annualReturn")}>
													{isCompleted ? watched.metrics?.annualReturn ?? "-" : "-"}
												</Descriptions.Item>
												<Descriptions.Item label={t("strategy.backtestRun.metrics.maxDrawdown")}>
													{isCompleted ? watched.metrics?.maxDrawdown ?? "-" : "-"}
												</Descriptions.Item>
												<Descriptions.Item label={t("strategy.backtestRun.metrics.sharpe")}>
													{isCompleted ? watched.metrics?.sharpeRatio ?? "-" : "-"}
												</Descriptions.Item>
												<Descriptions.Item label={t("strategy.backtestRun.metrics.winRate")}>
													{isCompleted ? watched.metrics?.winRate ?? "-" : "-"}
												</Descriptions.Item>
												<Descriptions.Item label={t("strategy.backtestRun.metrics.profitFactor")}>
													{isCompleted ? watched.metrics?.profitFactor ?? "-" : "-"}
												</Descriptions.Item>
												<Descriptions.Item label={t("strategy.backtestRun.metrics.totalTrades")}>
													{isCompleted ? watched.metrics?.totalTrades ?? "-" : "-"}
												</Descriptions.Item>
											</Descriptions>
										),
									},
									{
										key: "equity",
										label: t("strategy.backtestRun.layers.equity"),
										children:
											isCompleted && equityChartData.length > 1 ? (
												<div style={{ width: "100%", height: 220 }}>
													<ResponsiveContainer>
														<LineChart data={equityChartData} margin={{ top: 8, right: 16, left: 0, bottom: 0 }}>
															<XAxis dataKey="i" tick={{ fontSize: 11 }} />
															<YAxis width={56} tick={{ fontSize: 11 }} domain={["auto", "auto"]} />
															<Tooltip />
															<Line type="monotone" dataKey="equity" dot={false} strokeWidth={1.5} />
														</LineChart>
													</ResponsiveContainer>
												</div>
											) : (
												<Typography.Text type="secondary">
													{t("strategy.backtestRun.layers.equityEmpty", {
														n: Array.isArray(watched.equityCurve) ? watched.equityCurve.length : 0,
													})}
												</Typography.Text>
											),
									},
									{
										key: "trades",
										label: t("strategy.backtestRun.layers.trades"),
										children: isCompleted ? (
											visibleTradesError ? (
												<Alert type="error" message={t("strategy.backtestRun.trades.loadFailed")} description={visibleTradesError} />
											) : (
												<>
													{summary && (
														<Typography.Paragraph type="secondary" style={{ marginBottom: 8 }}>
															{summary}
														</Typography.Paragraph>
													)}
													<Table<BacktestTrade>
														size="small"
														rowKey="ticket"
														loading={tradesLoading}
														columns={columns}
														dataSource={visibleTrades}
														locale={{ emptyText: t("strategy.backtestRun.trades.empty") }}
														pagination={{ pageSize: 20, showSizeChanger: true, pageSizeOptions: ["10", "20", "50", "100"] }}
														scroll={{ x: "max-content" }}
													/>
												</>
											)
										) : (
											<Typography.Text type="secondary">{t("strategy.backtestRun.layers.tradesOnlySuccess")}</Typography.Text>
										),
									},
									{
										key: "risk",
										label: t("strategy.backtestRun.layers.risk"),
										children: isCompleted ? (
											<>
												{riskWire.engine ? (
													<Descriptions size="small" column={2} bordered style={{ marginBottom: 12 }}>
														<Descriptions.Item label={t("strategy.backtestRun.risk.engineScore")}>
															{String(riskWire.engine.score ?? "-")}
														</Descriptions.Item>
														<Descriptions.Item label={t("strategy.backtestRun.risk.engineLevel")}>
															{String(riskWire.engine.level ?? "-")}
														</Descriptions.Item>
														<Descriptions.Item label={t("strategy.backtestRun.risk.engineReliable")} span={2}>
															{String(riskWire.engine.is_reliable ?? riskWire.engine.isReliable ?? "-")}
														</Descriptions.Item>
														<Descriptions.Item label={t("strategy.backtestRun.risk.engineReasons")} span={2}>
															{Array.isArray(riskWire.engine.reasons) ? (riskWire.engine.reasons as any[]).join("；") : "-"}
														</Descriptions.Item>
														<Descriptions.Item label={t("strategy.backtestRun.risk.engineWarnings")} span={2}>
															{Array.isArray(riskWire.engine.warnings) ? (riskWire.engine.warnings as any[]).join("；") : "-"}
														</Descriptions.Item>
													</Descriptions>
												) : (
													<Typography.Paragraph type="secondary">{t("strategy.backtestRun.risk.noEngine")}</Typography.Paragraph>
												)}
												{riskWire.decisions.length > 0 ? (
													<Table<any>
														size="small"
														rowKey={(_, i) => String(i)}
														columns={decisionColumns}
														dataSource={riskWire.decisions}
														pagination={false}
													/>
												) : (
													<Typography.Text type="secondary">{t("strategy.backtestRun.risk.noDecisions")}</Typography.Text>
												)}
											</>
										) : (
											<Typography.Text type="secondary">{t("strategy.backtestRun.layers.riskOnlySuccess")}</Typography.Text>
										),
									},
									{
										key: "repro",
										label: t("strategy.backtestRun.layers.repro"),
										children: (
											<Descriptions size="small" column={1} bordered>
												<Descriptions.Item label={t("strategy.backtestRun.repro.engineVersion")}>
													{run?.engineVersion || "-"}
												</Descriptions.Item>
												<Descriptions.Item label={t("strategy.backtestRun.repro.key")}>
													{run?.reproducibilityKey || "-"}
												</Descriptions.Item>
											</Descriptions>
										),
									},
									{
										key: "diagnostic",
										label: t("strategy.backtestRun.diagnostic.panelTitle"),
										children: (
											<Descriptions size="small" column={1} bordered>
												<Descriptions.Item label={t("product.diagnostic.runIdLabel")}>
													<Typography.Text code>{runId || "-"}</Typography.Text>
												</Descriptions.Item>
												<Descriptions.Item label={t("product.diagnostic.supportNote")}>
													<Typography.Text type="secondary">{t("product.diagnostic.hint")}</Typography.Text>
												</Descriptions.Item>
											</Descriptions>
										),
									},
								]}
							/>
						</>
					) : null}

					{isCompleted && watched.run?.regimeAnalysis && (
						<>
							<div className="mt-4" />
							<Typography.Title level={5} style={{ marginBottom: 8 }}>
								市场状态分析
							</Typography.Title>
							<Descriptions size="small" column={2} bordered>
								<Descriptions.Item label="模型版本">
									{(watched.run.regimeAnalysis as any)?.model_version || "-"}
								</Descriptions.Item>
								<Descriptions.Item label="模型 ID">{(watched.run.regimeAnalysis as any)?.model_id || "-"}</Descriptions.Item>
							</Descriptions>
							{(watched.run.regimeAnalysis as any)?.performance_by_regime && (
								<>
									<div className="mt-2" />
									<Typography.Text strong>按市场状态拆分表现</Typography.Text>
									<Table
										size="small"
										style={{ marginTop: 8 }}
										rowKey="regime"
										dataSource={Object.entries((watched.run.regimeAnalysis as any).performance_by_regime || {}).map(
											([regime, data]: [string, any]) => ({
												regime,
												...data,
											}),
										)}
										columns={[
											{ title: "市场状态", dataIndex: "regime", key: "regime", width: 130 },
											{ title: "交易笔数", dataIndex: "trade_count", key: "trade_count", width: 90 },
											{
												title: "净收益",
												dataIndex: "net_profit",
												key: "net_profit",
												width: 100,
												render: (v: number) => v?.toFixed(2) ?? "-",
											},
											{
												title: "胜率",
												dataIndex: "win_rate",
												key: "win_rate",
												width: 80,
												render: (v: number) => (v != null ? `${(v * 100).toFixed(1)}%` : "-"),
											},
											{
												title: "最大回撤",
												dataIndex: "max_drawdown",
												key: "max_drawdown",
												width: 100,
												render: (v: number) => v?.toFixed(2) ?? "-",
											},
											{ title: "Sharpe", dataIndex: "sharpe", key: "sharpe", width: 90, render: (v: number) => v?.toFixed(2) ?? "-" },
										]}
										pagination={false}
									/>
								</>
							)}
						</>
					)}

				</>
			)}
		</Modal>
	);
};

export default BacktestRunDrawer;

/**
 * 浏览器侧「市场状态工作台」快照：供策略 IDE、模型页扫描默认值等复用探测上下文。
 * 服务端事实仍以 Connect Detect/Get 为准；此处仅为 UI 连贯性，不替代鉴权与审计。
 */
const WS_KEY = 'anttrader.marketRegime.workspaceSnapshot.v1';

export type MarketRegimeWorkspaceSnapshot = {
  savedAt: string;
  accountId: string;
  symbol: string;
  timeframe: string;
  count: number;
  regimeId: string;
  regime: string;
  confidence: number;
  modelId?: string;
  modelVersion?: string;
};

export function saveMarketRegimeWorkspaceSnapshot(params: {
  accountId: string;
  symbol: string;
  timeframe: string;
  count: number;
  regimeId: string;
  regime: string;
  confidence: number;
  modelId?: string;
  modelVersion?: string;
}): void {
  try {
    const snap: MarketRegimeWorkspaceSnapshot = {
      savedAt: new Date().toISOString(),
      accountId: params.accountId,
      symbol: params.symbol,
      timeframe: params.timeframe,
      count: params.count,
      regimeId: params.regimeId,
      regime: params.regime,
      confidence: params.confidence,
      modelId: params.modelId,
      modelVersion: params.modelVersion,
    };
    localStorage.setItem(WS_KEY, JSON.stringify(snap));
  } catch {
    /* ignore quota / private mode */
  }
}

export function loadMarketRegimeWorkspaceSnapshot(): MarketRegimeWorkspaceSnapshot | null {
  try {
    const raw = localStorage.getItem(WS_KEY);
    if (!raw) return null;
    const o = JSON.parse(raw) as Partial<MarketRegimeWorkspaceSnapshot>;
    if (!o || typeof o.accountId !== 'string' || typeof o.symbol !== 'string' || typeof o.timeframe !== 'string') {
      return null;
    }
    return o as MarketRegimeWorkspaceSnapshot;
  } catch {
    return null;
  }
}

export function clearMarketRegimeWorkspaceSnapshot(): void {
  try {
    localStorage.removeItem(WS_KEY);
  } catch {
    /* ignore */
  }
}

/** Prefer snapshot `modelId` when it exists in `modelIds`; otherwise first listed id (caller may still require user confirmation). */
export function pickRegimeModelIdForForm(modelIds: string[]): string | undefined {
  if (!modelIds.length) return undefined;
  const snap = loadMarketRegimeWorkspaceSnapshot()?.modelId?.trim();
  if (snap && modelIds.includes(snap)) return snap;
  return modelIds[0];
}

/**
 * Connect / Fetch 类错误在浏览器侧的字符串归一化，供体制检测相关页做分支提示。
 */

export function formatConnectLikeError(err: unknown): string {
  if (!err || typeof err !== 'object') {
    return String(err ?? '');
  }
  const o = err as Record<string, unknown>;
  const msg = typeof o.message === 'string' ? o.message : '';
  const raw = typeof o.rawMessage === 'string' ? o.rawMessage : '';
  return `${msg} ${raw}`.trim();
}

/** 与 MarketRegimePage 原 catch 分支顺序一致，勿随意调整判定次序。 */
export type MarketRegimeDetectFailureKind =
  | 'klines'
  | 'account'
  | 'connect'
  | 'modelId'
  | 'unknown';

export function classifyMarketRegimeDetectFailure(combined: string): MarketRegimeDetectFailureKind {
  const s = combined.toLowerCase();
  if (s.includes('not enough klines')) return 'klines';
  if (s.includes('account_not_found') || s.includes('not found')) return 'account';
  if (s.includes('connection') || s.includes('connect')) return 'connect';
  if (s.includes('model_id') || s.includes('invalidargument')) return 'modelId';
  return 'unknown';
}

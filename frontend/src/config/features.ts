/**
 * Build-time feature flags (Vite). Tokens must match backend ANTTRADER_DISABLED_FEATURES.
 * @see backend/internal/interceptor/disabled_features.go
 */
const KNOWN = [
  'strategy_experiment',
  'strategy_asset',
  'market_regime',
  'debate_v2',
  'python_strategy',
  'strategy',
  'analytics',
  'log',
  'schedule_health',
  'auto_trading',
  'ai',
  'job',
] as const;

export type FeatureToken = (typeof KNOWN)[number];

const knownSet = new Set<string>(KNOWN);

function parseDisabledRaw(raw: string | undefined): Set<string> {
  const out = new Set<string>();
  if (!raw?.trim()) {
    return out;
  }
  for (const p of raw.split(',')) {
    const t = p.trim().toLowerCase();
    if (t && knownSet.has(t)) {
      out.add(t);
    }
  }
  return out;
}

const disabledByEnv: Set<string> = parseDisabledRaw(
  import.meta.env.VITE_DISABLED_FEATURES as string | undefined,
);

export function isFeatureEnabled(token: FeatureToken): boolean {
  return !disabledByEnv.has(token);
}

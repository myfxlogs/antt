export type RegimeSnapshotView = {
  regime: string;
  confidence: number;
  features: Record<string, unknown>;
  strategyFamilies: string[];
  modelVersion: string;
  skipped: boolean;
  skipReason: string;
  from: string;
  to: string;
};

export function parseRegimeSnapshot(json: string): { ok: true; data: RegimeSnapshotView } | { ok: false } {
  try {
    const raw = JSON.parse(json) as Record<string, unknown>;
    const conf = typeof raw.confidence === 'number' ? raw.confidence : Number(raw.confidence);
    return {
      ok: true,
      data: {
        regime: String(raw.regime ?? ''),
        confidence: Number.isFinite(conf) ? conf : 0,
        features:
          typeof raw.features === 'object' && raw.features !== null && !Array.isArray(raw.features)
            ? (raw.features as Record<string, unknown>)
            : {},
        strategyFamilies: Array.isArray(raw.strategyFamilies) ? raw.strategyFamilies.map(String) : [],
        modelVersion: raw.modelVersion != null ? String(raw.modelVersion) : '',
        skipped: Boolean(raw.skipped),
        skipReason: raw.skipReason != null ? String(raw.skipReason) : '',
        from: raw.from != null ? String(raw.from) : '',
        to: raw.to != null ? String(raw.to) : '',
      },
    };
  } catch {
    return { ok: false };
  }
}

export function formatFeatureCell(v: unknown): string {
  if (v == null) return '';
  if (typeof v === 'number' && Number.isFinite(v)) {
    const a = Math.abs(v);
    if (a > 0 && a < 1e6) return String(Math.round(v * 1e6) / 1e6);
    return String(v);
  }
  return String(v);
}

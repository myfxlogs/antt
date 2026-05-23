import { describe, expect, it } from 'vitest';
import { formatFeatureCell, parseRegimeSnapshot } from './strategyExperimentRegime';

describe('parseRegimeSnapshot', () => {
  it('parses valid json', () => {
    const json = JSON.stringify({
      regime: 'trend',
      confidence: 0.81,
      features: { atr: 0.0012 },
      strategyFamilies: ['momentum'],
      modelVersion: 'v1',
      skipped: false,
      from: '2024-01-01',
      to: '2024-06-01',
    });
    const r = parseRegimeSnapshot(json);
    expect(r.ok).toBe(true);
    if (r.ok) {
      expect(r.data.regime).toBe('trend');
      expect(r.data.confidence).toBeCloseTo(0.81);
      expect(r.data.features.atr).toBe(0.0012);
    }
  });

  it('rejects invalid json', () => {
    expect(parseRegimeSnapshot('not-json').ok).toBe(false);
  });
});

describe('formatFeatureCell', () => {
  it('formats small numbers', () => {
    expect(formatFeatureCell(0.000123456)).toMatch(/0\.000123/);
  });
});

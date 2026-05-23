import { beforeEach, describe, expect, it } from 'vitest';
import {
  clearMarketRegimeWorkspaceSnapshot,
  pickRegimeModelIdForForm,
  saveMarketRegimeWorkspaceSnapshot,
} from './marketRegimeWorkspace';

function seedSnapshot(modelId: string) {
  saveMarketRegimeWorkspaceSnapshot({
    accountId: 'acc',
    symbol: 'XAUUSD',
    timeframe: 'H1',
    count: 120,
    regimeId: 'r1',
    regime: 'trend',
    confidence: 0.5,
    modelId,
    modelVersion: 'v1',
  });
}

describe('pickRegimeModelIdForForm', () => {
  beforeEach(() => {
    clearMarketRegimeWorkspaceSnapshot();
  });

  it('returns undefined for empty list', () => {
    expect(pickRegimeModelIdForForm([])).toBeUndefined();
  });

  it('returns first id when no snapshot', () => {
    expect(pickRegimeModelIdForForm(['a', 'b'])).toBe('a');
  });

  it('prefers snapshot model when present in list', () => {
    seedSnapshot('b');
    expect(pickRegimeModelIdForForm(['a', 'b'])).toBe('b');
  });

  it('falls back to first when snapshot not in list', () => {
    seedSnapshot('x');
    expect(pickRegimeModelIdForForm(['a', 'b'])).toBe('a');
  });
});

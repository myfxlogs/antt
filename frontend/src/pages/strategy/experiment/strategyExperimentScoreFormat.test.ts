import { describe, expect, it } from 'vitest';
import { formatScoreComponentValue } from './strategyExperimentScoreFormat';

describe('formatScoreComponentValue', () => {
  it('handles nullish', () => {
    expect(formatScoreComponentValue(null)).toBe('—');
    expect(formatScoreComponentValue(undefined)).toBe('—');
  });

  it('rounds finite numbers', () => {
    expect(formatScoreComponentValue(1.23456789)).toBe('1.234568');
  });

  it('formats booleans', () => {
    expect(formatScoreComponentValue(true)).toBe('true');
    expect(formatScoreComponentValue(false)).toBe('false');
  });
});

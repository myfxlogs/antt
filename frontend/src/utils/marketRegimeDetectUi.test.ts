import { describe, expect, it } from 'vitest';
import { classifyMarketRegimeDetectFailure, formatConnectLikeError } from './marketRegimeDetectUi';

describe('formatConnectLikeError', () => {
  it('joins message and rawMessage', () => {
    expect(formatConnectLikeError({ message: 'a', rawMessage: 'b' })).toBe('a b');
  });

  it('handles non-object', () => {
    expect(formatConnectLikeError(null)).toBe('');
  });
});

describe('classifyMarketRegimeDetectFailure', () => {
  it('prefers klines over not found', () => {
    expect(classifyMarketRegimeDetectFailure('not enough klines and not found')).toBe('klines');
  });

  it('detects model id / invalid argument', () => {
    expect(classifyMarketRegimeDetectFailure('model_id is required')).toBe('modelId');
    expect(classifyMarketRegimeDetectFailure('InvalidArgument')).toBe('modelId');
  });
});

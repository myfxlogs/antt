import { describe, expect, it } from 'vitest';
import { Code, ConnectError } from '@connectrpc/connect';
import { getErrorMessage, isNoCodeAssistAiProviderMessage } from './error';

describe('isNoCodeAssistAiProviderMessage', () => {
  it('matches backend CodeAssist / AIConfig wording', () => {
    expect(
      isNoCodeAssistAiProviderMessage(
        'no AI provider available: no enabled & configured AI provider for user',
      ),
    ).toBe(true);
    expect(isNoCodeAssistAiProviderMessage('ai config service not available')).toBe(true);
    expect(isNoCodeAssistAiProviderMessage('validation failed')).toBe(false);
  });
});

describe('getErrorMessage CodeAssist', () => {
  it('returns localized no-provider message for Connect FailedPrecondition', () => {
    const err = new ConnectError('no AI provider available: wrapped', Code.FailedPrecondition);
    const msg = getErrorMessage(err, 'fallback');
    expect(msg).not.toContain('no AI provider available');
    expect(msg.length).toBeGreaterThan(10);
  });
});

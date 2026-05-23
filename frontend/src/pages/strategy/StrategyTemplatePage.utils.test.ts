import { describe, expect, it } from 'vitest';
import {
  clamp01,
  pickNum,
  pickMetric,
  isTerminalRun,
  isErrTemplateNotDraft,
  getRunTemplateRef,
} from './StrategyTemplatePage.utils';

describe('clamp01', () => {
  it('clamps', () => {
    expect(clamp01(-1)).toBe(0);
    expect(clamp01(0.5)).toBe(0.5);
    expect(clamp01(2)).toBe(1);
  });
});

describe('pickNum', () => {
  it('parses numbers and strings', () => {
    expect(pickNum(3)).toBe(3);
    expect(pickNum(' 4.2 ')).toBe(4.2);
    expect(pickNum('x')).toBeUndefined();
  });
});

describe('pickMetric', () => {
  it('returns first matching key', () => {
    expect(pickMetric({ a: '1', b: 2 }, ['missing', 'b'])).toBe(2);
  });
});

describe('isTerminalRun', () => {
  it('reads camel and snake', () => {
    expect(isTerminalRun({ isTerminal: true })).toBe(true);
    expect(isTerminalRun({ is_terminal: true })).toBe(true);
    expect(isTerminalRun({})).toBe(false);
  });
});

describe('isErrTemplateNotDraft', () => {
  it('detects draft errors', () => {
    expect(isErrTemplateNotDraft({ message: 'template is not a draft' })).toBe(true);
    expect(isErrTemplateNotDraft({ rawMessage: 'NOT A DRAFT' })).toBe(true);
    expect(isErrTemplateNotDraft({ message: 'other' })).toBe(false);
  });
});

describe('getRunTemplateRef', () => {
  it('normalizes ids', () => {
    expect(getRunTemplateRef({ templateId: 't1', templateDraftId: 'd1' })).toEqual({
      templateId: 't1',
      templateDraftId: 'd1',
    });
  });
});

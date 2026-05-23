import { describe, expect, it } from 'vitest';
import { extractRuleConfigFromUnknown, parseJSONObjectFromAssistText } from './marketRegimeRuleDefaults';

describe('parseJSONObjectFromAssistText', () => {
  it('parses raw JSON object', () => {
    const o = parseJSONObjectFromAssistText('{"trend_efficiency_threshold":0.5}');
    expect(o?.trend_efficiency_threshold).toBe(0.5);
  });

  it('extracts from fenced block', () => {
    const raw = 'Here:\n```json\n{"confidence_base":0.6}\n```\n';
    const o = parseJSONObjectFromAssistText(raw);
    expect(o?.confidence_base).toBe(0.6);
  });
});

describe('extractRuleConfigFromUnknown', () => {
  it('coerces numeric strings', () => {
    const p = extractRuleConfigFromUnknown({ trend_return_threshold: '0.02' });
    expect(p.trend_return_threshold).toBe(0.02);
  });
});

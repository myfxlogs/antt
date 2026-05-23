import { describe, expect, it } from 'vitest';
import { wrapStrategyCodeWithParams } from './backtestParamInjection';

describe('wrapStrategyCodeWithParams', () => {
  it('returns original code when no params', () => {
    const code = 'def run(context):\n    pass\n';
    expect(wrapStrategyCodeWithParams(code, {})).toBe(code);
    expect(wrapStrategyCodeWithParams(code, { x: '' })).toBe(code);
  });

  it('appends wrapper with literals', () => {
    const code = 'def run(c):\n    return 1';
    const out = wrapStrategyCodeWithParams(code, { sym: 'EURUSD', n: 2, ok: true, z: null });
    expect(out).toContain('__ANTTRADER_BACKTEST_PARAMS__');
    expect(out).toContain('"sym"');
    expect(out).toContain('EURUSD');
    expect(out).toContain('True');
    expect(out.endsWith('\n')).toBe(true);
  });
});

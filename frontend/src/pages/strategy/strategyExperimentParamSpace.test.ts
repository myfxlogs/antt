import { describe, expect, it } from 'vitest';
import {
  EMPTY_PARAM_ROW,
  parseCsvValues,
  rowsToParameterSpace,
  parameterSpaceToRows,
  stringifyParameterSpace,
} from './strategyExperimentParamSpace';

describe('parseCsvValues', () => {
  it('splits mixed comma types and parses numbers', () => {
    expect(parseCsvValues('1, 2.5, foo')).toEqual([1, 2.5, 'foo']);
  });
});

describe('rowsToParameterSpace / parameterSpaceToRows roundtrip', () => {
  it('preserves list and range keys', () => {
    const rows = [
      { ...EMPTY_PARAM_ROW, paramKey: 'a', mode: 'list' as const, listCsv: '1, 2' },
      { ...EMPTY_PARAM_ROW, paramKey: 'b', mode: 'range' as const, listCsv: '', min: 0, max: 10 },
    ];
    const space = rowsToParameterSpace(rows);
    expect(space).toEqual({ a: [1, 2], b: { min: 0, max: 10 } });
    const back = parameterSpaceToRows(space);
    expect(back.some(r => r.paramKey === 'a' && r.mode === 'list')).toBe(true);
    expect(back.some(r => r.paramKey === 'b' && r.mode === 'range')).toBe(true);
  });
});

describe('stringifyParameterSpace', () => {
  it('pretty prints json', () => {
    const s = stringifyParameterSpace({ x: [1] });
    expect(s).toContain('\n');
    expect(JSON.parse(s)).toEqual({ x: [1] });
  });
});

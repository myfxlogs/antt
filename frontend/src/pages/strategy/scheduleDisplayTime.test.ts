import { describe, expect, it } from 'vitest';
import { formatScheduleDisplayTime } from './scheduleDisplayTime';

describe('formatScheduleDisplayTime', () => {
  it('returns dash for empty', () => {
    expect(formatScheduleDisplayTime('')).toBe('-');
    expect(formatScheduleDisplayTime(null)).toBe('-');
    expect(formatScheduleDisplayTime(undefined)).toBe('-');
  });

  it('formats protobuf-like timestamp', () => {
    const out = formatScheduleDisplayTime({ seconds: 1_700_000_000, nanos: 0 });
    expect(out).not.toBe('-');
    expect(out.length).toBeGreaterThan(4);
  });

  it('accepts Date', () => {
    const d = new Date('2024-06-01T12:00:00.000Z');
    const out = formatScheduleDisplayTime(d);
    expect(out).not.toBe('-');
  });
});

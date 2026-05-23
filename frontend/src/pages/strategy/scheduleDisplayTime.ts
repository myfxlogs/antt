import { getDeviceLocale, getDeviceTimeZone } from '@/utils/date';

/** Shared by schedule list, health modal, and template anchor lifecycle tables. */
export function formatScheduleDisplayTime(v: unknown): string {
  if (!v) return '-';
  const locale = getDeviceLocale();
  const timeZone = getDeviceTimeZone();
  if (typeof v === 'object' && v !== null) {
    const toDate = (v as { toDate?: () => Date }).toDate;
    if (typeof toDate === 'function') {
      try {
        const d = toDate.call(v);
        if (d instanceof Date && !Number.isNaN(d.getTime())) {
          return d.toLocaleString(locale, { timeZone, hour12: false });
        }
      } catch {
        /* ignore */
      }
    }

    const seconds = (v as { seconds?: number | bigint }).seconds;
    const nanos = (v as { nanos?: number | bigint }).nanos;
    const secNum =
      typeof seconds === 'number'
        ? seconds
        : typeof seconds === 'bigint'
          ? Number(seconds)
          : undefined;
    if (typeof secNum === 'number' && Number.isFinite(secNum)) {
      const nanoNum =
        typeof nanos === 'number'
          ? nanos
          : typeof nanos === 'bigint'
            ? Number(nanos)
            : 0;
      const ms =
        secNum * 1000 + (Number.isFinite(nanoNum) ? Math.floor(nanoNum / 1_000_000) : 0);
      const d = new Date(ms);
      if (!Number.isNaN(d.getTime())) {
        return d.toLocaleString(locale, { timeZone, hour12: false });
      }
    }
  }
  if (v instanceof Date) {
    return v.toLocaleString(locale, { timeZone, hour12: false });
  }
  const s = String(v);
  const d = new Date(s);
  if (!Number.isNaN(d.getTime())) {
    return d.toLocaleString(locale, { timeZone, hour12: false });
  }
  return s;
}

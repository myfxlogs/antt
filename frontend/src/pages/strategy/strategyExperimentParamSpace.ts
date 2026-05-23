/** Shapes match backend `ExpandParameterSpaceForExperiment` (arrays or `{ min, max }`). */

export type ParamSpaceRowForm = {
  paramKey: string;
  mode: 'list' | 'range';
  listCsv: string;
  min?: number | null;
  max?: number | null;
};

/** Single empty row for the builder UI (user picks a template parameter from the dropdown). */
export const EMPTY_PARAM_ROW: ParamSpaceRowForm = {
  paramKey: '',
  mode: 'list',
  listCsv: '',
  min: null,
  max: null,
};

export const DEFAULT_PARAM_ROWS: ParamSpaceRowForm[] = [
  { paramKey: 'fast_period', mode: 'list', listCsv: '8, 12, 16', min: null, max: null },
  { paramKey: 'slow_period', mode: 'list', listCsv: '24, 30', min: null, max: null },
  { paramKey: 'risk_pct', mode: 'list', listCsv: '0.5, 1', min: null, max: null },
];

export function parseCsvValues(text: string): unknown[] {
  const parts = text
    .split(/[,，]/)
    .map(s => s.trim())
    .filter(Boolean);
  return parts.map(p => {
    const n = Number(p);
    if (p !== '' && !Number.isNaN(n) && Number.isFinite(n)) return n;
    return p;
  });
}

export function rowsToParameterSpace(rows: ParamSpaceRowForm[] | undefined): Record<string, unknown> {
  const out: Record<string, unknown> = {};
  for (const row of rows || []) {
    const key = String(row?.paramKey || '').trim();
    if (!key) continue;
    if (row.mode === 'range') {
      const min = row.min;
      const max = row.max;
      if (min != null && max != null && Number.isFinite(Number(min)) && Number.isFinite(Number(max))) {
        out[key] = { min: Number(min), max: Number(max) };
      }
    } else {
      const arr = parseCsvValues(String(row.listCsv || ''));
      if (arr.length > 0) out[key] = arr;
    }
  }
  return out;
}

export function parameterSpaceToRows(space: Record<string, unknown>): ParamSpaceRowForm[] {
  const rows: ParamSpaceRowForm[] = [];
  for (const [k, v] of Object.entries(space)) {
    if (!k) continue;
    if (Array.isArray(v)) {
      rows.push({
        paramKey: k,
        mode: 'list',
        listCsv: v.map(x => (typeof x === 'number' && Number.isFinite(x) ? String(x) : JSON.stringify(x))).join(', '),
        min: null,
        max: null,
      });
    } else if (v && typeof v === 'object' && !Array.isArray(v)) {
      const o = v as Record<string, unknown>;
      const min = o.min;
      const max = o.max;
      if (min != null && max != null) {
        rows.push({
          paramKey: k,
          mode: 'range',
          listCsv: '',
          min: Number(min),
          max: Number(max),
        });
      }
    }
  }
  return rows.length > 0 ? rows : [...DEFAULT_PARAM_ROWS];
}

export function stringifyParameterSpace(space: Record<string, unknown>): string {
  return JSON.stringify(space, null, 2);
}

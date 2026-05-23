import { Code, ConnectError } from '@connectrpc/connect';

const uuidLike =
  /\b[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}\b/i;

/**
 * Best-effort extract job / run id from free text (UUID substrings).
 */
export function extractJobLikeId(text: string): string | undefined {
  const m = text.match(uuidLike);
  return m ? m[0] : undefined;
}

export type DiagnosticClipboardInput = {
  error: unknown;
  procedure?: string;
  apiBaseUrl?: string;
};

/**
 * Plain-text bundle for support / bug reports (专项 §15.3).
 */
export function buildDiagnosticClipboardText(input: DiagnosticClipboardInput): string {
  const ce = ConnectError.from(input.error);
  const lines: string[] = [];
  lines.push(`anttrader_ui_mode=${import.meta.env.MODE}`);
  lines.push(`time=${new Date().toISOString()}`);
  if (input.apiBaseUrl) {
    lines.push(`api_base=${input.apiBaseUrl}`);
  }
  if (input.procedure) {
    lines.push(`procedure=${input.procedure}`);
  }
  const codeName = Code[ce.code] ?? String(ce.code);
  lines.push(`connect_code=${codeName}`);
  lines.push(`message=${(ce.rawMessage || ce.message || '').replace(/\s+/g, ' ').trim()}`);

  try {
    const rid =
      typeof ce.metadata?.get === 'function'
        ? ce.metadata.get('x-request-id') || ce.metadata.get('X-Request-Id')
        : undefined;
    if (rid) {
      lines.push(`request_id=${rid}`);
    }
  } catch {
    // ignore
  }

  const blob = `${ce.rawMessage || ''} ${ce.message || ''}`;
  const jobHint = extractJobLikeId(blob);
  if (jobHint) {
    lines.push(`id_uuid_hint=${jobHint}`);
  }

  return `${lines.join('\n')}\n`;
}

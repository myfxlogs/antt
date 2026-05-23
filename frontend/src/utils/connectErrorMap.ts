import { Code, ConnectError } from '@connectrpc/connect';

/** i18n keys under `errors.connect.*` (titles / hints). */
export type ConnectErrorI18nKeys = {
  titleKey: string;
  hintKey: string;
};

const titlePrefix = 'errors.connect.titles.';
const hintPrefix = 'errors.connect.hints.';

function keysForCode(code: Code): ConnectErrorI18nKeys {
  switch (code) {
    case Code.Unauthenticated:
      return { titleKey: `${titlePrefix}unauthenticated`, hintKey: `${hintPrefix}unauthenticated` };
    case Code.PermissionDenied:
      return { titleKey: `${titlePrefix}permission_denied`, hintKey: `${hintPrefix}permission_denied` };
    case Code.NotFound:
      return { titleKey: `${titlePrefix}not_found`, hintKey: `${hintPrefix}not_found` };
    case Code.FailedPrecondition:
      return { titleKey: `${titlePrefix}failed_precondition`, hintKey: `${hintPrefix}failed_precondition` };
    case Code.Aborted:
    case Code.Canceled:
      return { titleKey: `${titlePrefix}aborted`, hintKey: `${hintPrefix}aborted` };
    case Code.Unavailable:
      return { titleKey: `${titlePrefix}unavailable`, hintKey: `${hintPrefix}unavailable` };
    case Code.ResourceExhausted:
      return { titleKey: `${titlePrefix}resource_exhausted`, hintKey: `${hintPrefix}resource_exhausted` };
    case Code.InvalidArgument:
      return { titleKey: `${titlePrefix}invalid_argument`, hintKey: `${hintPrefix}invalid_argument` };
    case Code.AlreadyExists:
      return { titleKey: `${titlePrefix}already_exists`, hintKey: `${hintPrefix}already_exists` };
    default:
      return { titleKey: `${titlePrefix}unknown`, hintKey: `${hintPrefix}unknown` };
  }
}

export type ConnectErrorUserFacing = ConnectErrorI18nKeys & {
  /** Human-readable detail (server rawMessage preferred). */
  summaryLine: string;
};

/**
 * Maps a thrown value (ideally ConnectError) to stable i18n keys + one-line summary for UI.
 * WP2.3 / 专项 §5.3
 */
export function mapConnectErrorToUserAction(error: unknown): ConnectErrorUserFacing {
  const ce = ConnectError.from(error);
  const k = keysForCode(ce.code);
  const raw = String(ce.rawMessage ?? '').trim();
  const summary = raw || String(ce.message ?? '').trim() || String(Code[ce.code] ?? ce.code);
  return { ...k, summaryLine: summary };
}

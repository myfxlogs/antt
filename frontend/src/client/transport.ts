import { createConnectTransport } from '@connectrpc/connect-web';
import { Code, ConnectError, type Interceptor } from '@connectrpc/connect';
import { Button, Modal, message, notification } from 'antd';
import { createElement, Fragment } from 'react';
import i18n from '@/i18n';
import { mapConnectErrorToUserAction } from '@/utils/connectErrorMap';
import { buildDiagnosticClipboardText } from '@/utils/diagnostics';
import { isLikelyStreamTransportFailure, isStreamServiceProcedure } from '@/utils/streamErrors';

const envApiUrl = import.meta.env.VITE_API_URL as string | undefined;
const envStreamUrl = import.meta.env.VITE_STREAM_URL as string | undefined;

const defaultApiUrl = (() => {
  if (typeof window === 'undefined') return 'http://127.0.0.1:8080';
  return window.location.origin;
})();

const rawApiUrl = envApiUrl || defaultApiUrl;
const API_URL = rawApiUrl.replace(/\/+$/, '');

/** Same origin Connect base URL; also used for EventSource (debate v2 advance jobs). */
export const apiBaseUrl = API_URL;

const rawStreamUrl = envStreamUrl || API_URL;
const STREAM_URL = rawStreamUrl.replace(/\/+$/, '');

let hasShownConnectionError = false;
let lastBizErrorAt = 0;

/** Narrow Connect request shape for logging / stream heuristics (transport layer only). */
function procedureHint(req: unknown): { key: string; label: string } {
  const r = req as {
    service?: { typeName?: string };
    method?: { name?: string };
    url?: string;
    spec?: { procedure?: string };
  };
  const label = String(r.service?.typeName || r.method?.name || '').trim();
  const key = String(r.service?.typeName || r.method?.name || r.url || r.spec?.procedure || '').toLowerCase();
  return { key, label };
}

const interceptors: Interceptor[] = [
  (next) => async (req) => {
    const proc = procedureHint(req).key;
    const isAuthFree = proc.includes('authservice') && (proc.includes('login') || proc.includes('register'));
    const token = localStorage.getItem('access_token');
    if (token && !isAuthFree) {
      req.header.set('Authorization', `Bearer ${token}`);
    }

    // Attach current UI language so backend can localize responses (e.g. strategy templates).
    const lang = i18n.language || 'en';
    if (lang) {
      req.header.set('Accept-Language', lang);
    }

    try {
      return await next(req);
    } catch (error: unknown) {
      // Ignore abort errors (normal when canceling streams)
      if (error instanceof Error && (error.message.includes('aborted') || error.message.includes('abort'))) {
        throw error;
      }

      const ceSilent = ConnectError.from(error);
      if (ceSilent.code === Code.Canceled) {
        throw error;
      }

      // 检测连接错误并显示居中弹窗
      if (error instanceof Error && error.message.includes('Failed to fetch')) {
        if (!hasShownConnectionError) {
          hasShownConnectionError = true;
          Modal.error({
            title: i18n.t('errors.connection_failed.title'),
            content: i18n.t('errors.connection_failed.content'),
            centered: true,
            okText: i18n.t('common.confirm'),
            onOk: () => {
              hasShownConnectionError = false;
            },
          });
        }
      } else {
        if (isStreamServiceProcedure(proc) && isLikelyStreamTransportFailure(error)) {
          throw error;
        }
        const now = Date.now();
        if (now - lastBizErrorAt > 800) {
          lastBizErrorAt = now;
          const procName = procedureHint(req).label;
          const mapped = mapConnectErrorToUserAction(error);
          const diag = buildDiagnosticClipboardText({
            error,
            procedure: procName || procedureHint(req).key,
            apiBaseUrl: API_URL,
          });
          const title = i18n.t(mapped.titleKey);
          const hint = i18n.t(mapped.hintKey);
          const detailLine = procName ? `${procName}: ${mapped.summaryLine}` : mapped.summaryLine;

          notification.error({
            key: `rpc-err-${now}`,
            message: title,
            description: createElement(
              Fragment,
              null,
              createElement('div', { style: { marginBottom: 8 } }, detailLine),
              createElement('div', { style: { marginBottom: 8, opacity: 0.85, fontSize: 12 } }, hint),
              createElement(
                Button,
                {
                  type: 'link',
                  size: 'small',
                  onClick: () => {
                    void (async () => {
                      try {
                        await navigator.clipboard.writeText(diag);
                        message.success(i18n.t('errors.connect.copied'));
                      } catch {
                        message.warning(i18n.t('errors.connect.copy_failed'));
                      }
                    })();
                  },
                },
                i18n.t('errors.connect.copy_diagnostics'),
              ),
            ),
            duration: 10,
          });
        }
      }
      throw error;
    }
  },
];

export const transport = createConnectTransport({
  baseUrl: API_URL,
  interceptors,
});

export const streamTransport = createConnectTransport({
  baseUrl: STREAM_URL,
  interceptors,
});

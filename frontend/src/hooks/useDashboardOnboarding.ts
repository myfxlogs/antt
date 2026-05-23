import { useCallback, useEffect, useMemo, useState } from 'react';
import { aiApi } from '@/client/ai';
import { onboardingClient } from '@/client/connect';
import { pythonStrategyApi } from '@/client/pythonStrategy';
import { strategyApi } from '@/client/strategy';
import { strategyExperimentApi } from '@/client/strategyExperiment';
import { isFeatureEnabled } from '@/config/features';
import { BacktestRunStatus } from '@/gen/backtest_run_pb';
import { create } from '@bufbuild/protobuf';
import {
  DismissOnboardingTaskRequestSchema,
  GetOnboardingProgressRequestSchema,
} from '@/gen/onboarding_pb';
import type { Account } from '@/types/account';

const AI_SKIP_STORAGE = 'ant.onboarding.aiSkipped';

export type DashboardOnboardingKey =
  | 'connectAccount'
  | 'aiConfig'
  | 'createStrategy'
  | 'runBacktest'
  | 'optimizeExperiment'
  | 'startSchedule';

export type DashboardOnboardingFlags = Record<DashboardOnboardingKey, boolean>;

export type UseDashboardOnboardingResult = {
  loading: boolean;
  flags: DashboardOnboardingFlags;
  aiSkipped: boolean;
  dismissAiConfig: () => void;
  refetch: () => void;
};

function emptyFlags(): DashboardOnboardingFlags {
  return {
    connectAccount: false,
    aiConfig: false,
    createStrategy: false,
    runBacktest: false,
    optimizeExperiment: false,
    startSchedule: false,
  };
}

export function useDashboardOnboarding(
  accounts: Account[] | undefined,
  options?: { enabled?: boolean },
): UseDashboardOnboardingResult {
  const enabled = options?.enabled !== false;
  const [loading, setLoading] = useState(enabled);
  const [flags, setFlags] = useState<DashboardOnboardingFlags>(emptyFlags);
  const [dismissedTaskKeys, setDismissedTaskKeys] = useState<string[]>([]);
  const [tick, setTick] = useState(0);

  const aiSkipped = useMemo(() => {
    if (typeof window !== 'undefined' && localStorage.getItem(AI_SKIP_STORAGE) === '1') {
      return true;
    }
    return dismissedTaskKeys.includes('ai_config');
  }, [dismissedTaskKeys]);

  const dismissAiConfig = useCallback(() => {
    try {
      localStorage.setItem(AI_SKIP_STORAGE, '1');
    } catch {
      /* ignore */
    }
    setDismissedTaskKeys((prev) => (prev.includes('ai_config') ? prev : [...prev, 'ai_config']));
    setTick((n) => n + 1);
    void onboardingClient
      .dismissOnboardingTask(create(DismissOnboardingTaskRequestSchema, { taskKey: 'ai_config' }))
      .catch(() => {
        /* offline or older backend */
      });
  }, []);

  const refetch = useCallback(() => setTick((n) => n + 1), []);

  useEffect(() => {
    if (!enabled) {
      return;
    }

    let cancelled = false;

    const hasConnectedAccount = (accounts || []).some(
      (a) => !a.isDisabled && a.status === 'connected',
    );

    async function load() {
      setLoading(true);
      try {
        let srvDismissed: string[] = [];
        try {
          const prog = await onboardingClient.getOnboardingProgress(
            create(GetOnboardingProgressRequestSchema, {}),
          );
          srvDismissed = prog.dismissedTaskKeys?.slice() ?? [];
        } catch {
          /* ignore */
        }
        if (!cancelled) {
          setDismissedTaskKeys(srvDismissed);
        }
        if (srvDismissed.includes('ai_config') && typeof window !== 'undefined') {
          try {
            localStorage.setItem(AI_SKIP_STORAGE, '1');
          } catch {
            /* ignore */
          }
        }
        const aiSkippedNow =
          srvDismissed.includes('ai_config') ||
          (typeof window !== 'undefined' && localStorage.getItem(AI_SKIP_STORAGE) === '1');

        const next = emptyFlags();
        next.connectAccount = hasConnectedAccount;
        if (isFeatureEnabled('ai') && aiSkippedNow) {
          next.aiConfig = true;
        }

        if (isFeatureEnabled('strategy')) {
          try {
            const templates = await strategyApi.listTemplates();
            if (cancelled) return;
            const list = templates || [];
            next.createStrategy = list.some(
              (t: { isSystem?: boolean; status?: string }) =>
                !t.isSystem && String(t.status || '').toLowerCase() === 'draft',
            );
            if (!next.createStrategy) {
              next.createStrategy = list.some((t: { isSystem?: boolean }) => !t.isSystem);
            }
          } catch {
            /* ignore */
          }

          try {
            const resp: { runs?: unknown[] } = await pythonStrategyApi.listBacktestRuns({
              limit: 40,
              offset: 0,
            });
            if (cancelled) return;
            const runs = resp?.runs || [];
            next.runBacktest = runs.some((r: any) => {
              if (r?.isSucceeded === true) return true;
              const st = r?.status;
              return st === BacktestRunStatus.SUCCEEDED || String(st) === 'BACKTEST_RUN_STATUS_SUCCEEDED';
            });
          } catch {
            /* ignore */
          }

          try {
            const schedules = await strategyApi.listSchedules();
            if (cancelled) return;
            next.startSchedule = Array.isArray(schedules) && schedules.length > 0;
          } catch {
            /* ignore */
          }
        }

        if (isFeatureEnabled('strategy_experiment')) {
          try {
            const experiments = await strategyExperimentApi.list();
            if (cancelled) return;
            next.optimizeExperiment = Array.isArray(experiments) && experiments.length > 0;
          } catch {
            /* ignore */
          }
        }

        if (isFeatureEnabled('ai') && !aiSkippedNow) {
          try {
            const primary = await aiApi.getPrimary();
            if (cancelled) return;
            if (String(primary.providerId || '').trim() && String(primary.model || '').trim()) {
              next.aiConfig = true;
            } else {
              const agents = await aiApi.listAgents();
              if (cancelled) return;
              next.aiConfig = (agents || []).some(
                (a) => String(a.providerId || '').trim() && String(a.modelOverride || '').trim(),
              );
            }
          } catch {
            /* ignore */
          }
        }

        if (!cancelled) {
          setFlags(next);
        }
      } finally {
        setLoading(false);
      }
    }

    void load();
    return () => {
      cancelled = true;
    };
  }, [accounts, tick, enabled]);

  return { loading, flags, aiSkipped, dismissAiConfig, refetch };
}

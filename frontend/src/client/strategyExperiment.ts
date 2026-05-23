import { strategyExperimentClient } from './connect';
import type {
  StrategyExperiment,
  StrategyExperimentCandidate,
  SubmitStrategyExperimentResponse,
} from '../gen/strategy_experiment_pb';

export type { StrategyExperiment, StrategyExperimentCandidate };

type SubmitStrategyExperimentParams = {
  baseTemplateId: string;
  accountId: string;
  symbol: string;
  timeframe: string;
  initialCapital?: number;
  rangeDays?: number;
  parameterSpace: Record<string, unknown>;
  searchMethod?: string;
  maxCandidates?: number;
  objective?: string;
  marketRegime?: { regime: string; confidence: number; strategyFamilies: string[] };
};

export const strategyExperimentApi = {
  submit: async (params: SubmitStrategyExperimentParams): Promise<SubmitStrategyExperimentResponse> =>
    strategyExperimentClient.submitStrategyExperiment({
      baseTemplateId: params.baseTemplateId,
      accountId: params.accountId,
      symbol: params.symbol,
      timeframe: params.timeframe,
      initialCapital: params.initialCapital ?? 10000,
      rangeDays: params.rangeDays ?? 90,
      parameterSpace: params.parameterSpace,
      searchMethod: params.searchMethod ?? 'grid',
      maxCandidates: params.maxCandidates ?? 12,
      objective: params.objective ?? 'balanced',
      idempotencyKey: `ui-${Date.now()}-${Math.random().toString(36).slice(2, 10)}`,
      ...(params.marketRegime ? { marketRegime: params.marketRegime } : {}),
    }),

  list: async () => {
    const res = await strategyExperimentClient.listStrategyExperiments({ limit: 50, offset: 0 });
    return res.experiments;
  },

  get: (experimentId: string) => strategyExperimentClient.getStrategyExperiment({ experimentId }),

  cancel: (experimentId: string) => strategyExperimentClient.cancelStrategyExperiment({ experimentId }),

  listCandidates: async (experimentId: string) => {
    const res = await strategyExperimentClient.listExperimentCandidates({ experimentId });
    return res.candidates;
  },

  promoteCandidateToDraft: (candidateId: string, name: string) =>
    strategyExperimentClient.promoteCandidateToDraft({ candidateId, name }),

  deleteCandidate: (candidateId: string) =>
    strategyExperimentClient.deleteExperimentCandidate({ candidateId }),

  deleteExperiment: (experimentId: string) =>
    strategyExperimentClient.deleteStrategyExperiment({ experimentId }),
};

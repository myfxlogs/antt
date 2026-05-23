import type { StrategyExperiment } from '@/client/strategyExperiment';
import type { StrategyTemplate } from '@/client/strategy';
import type { ParamSpaceRowForm } from '@/pages/strategy/strategyExperimentParamSpace';

export type SubmitExperimentValues = {
  baseTemplateId: string;
  accountId: string;
  symbol: string;
  timeframe: string;
  initialCapital: number;
  rangeDays: number;
  parameterSpace: string;
  paramRows?: ParamSpaceRowForm[];
  paramSpaceAdvanced?: boolean;
  searchMethod: string;
  maxCandidates: number;
  objective: string;
};

export type AccountRow = { id?: string; login?: string; brokerCompany?: string; isDisabled?: boolean };

export type ExperimentWorkspace = {
  templates: StrategyTemplate[];
  experiments: StrategyExperiment[];
  accounts: AccountRow[];
};

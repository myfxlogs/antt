import { timestampFromDate } from '@bufbuild/protobuf/wkt';
import { marketRegimeClient, klineCacheClient } from './connect';
import type { MarketRegime, MarketRegimeModel } from '../gen/market_regime_pb';
import type { KlineCacheStatus } from '../gen/market_cache_pb';

export type { MarketRegime, MarketRegimeModel, KlineCacheStatus };

type DetectMarketRegimeParams = {
  accountId: string;
  symbol: string;
  timeframe: string;
  count?: number;
  from?: Date;
  to?: Date;
  modelId?: string;
};

export const marketRegimeApi = {
  detect: (params: DetectMarketRegimeParams) =>
    marketRegimeClient.detectMarketRegime({
      accountId: params.accountId,
      symbol: params.symbol,
      timeframe: params.timeframe,
      count: params.count ?? 120,
      from: params.from ? timestampFromDate(params.from) : undefined,
      to: params.to ? timestampFromDate(params.to) : undefined,
      modelId: params.modelId ?? '',
    }),

  get: (regimeId: string) => marketRegimeClient.getMarketRegime({ regimeId }),

  listModels: (limit?: number, offset?: number) =>
    marketRegimeClient.listMarketRegimeModels({ limit: limit ?? 20, offset: offset ?? 0 }),

  getModel: (modelId: string) =>
    marketRegimeClient.getMarketRegimeModel({ modelId }),

  createModel: (name: string, modelType: string, configJson: Record<string, unknown>, description?: string) =>
    marketRegimeClient.createMarketRegimeModel({
      name,
      modelType,
      configJson,
      description: description ?? '',
    }),

  updateModelConfig: (modelId: string, configJson: Record<string, unknown>) =>
    marketRegimeClient.updateMarketRegimeModelConfig({ modelId, configJson }),

  activateModel: (modelId: string) =>
    marketRegimeClient.activateMarketRegimeModel({ modelId }),

  archiveModel: (modelId: string) =>
    marketRegimeClient.archiveMarketRegimeModel({ modelId }),

  rollbackModel: (modelId: string) =>
    marketRegimeClient.rollbackMarketRegimeModel({ modelId }),

  scanThresholds: (params: {
    accountId: string;
    symbol: string;
    timeframe: string;
    count?: number;
    topN?: number;
    from?: Date;
    to?: Date;
  }) =>
    marketRegimeClient.scanRegimeThresholds({
      accountId: params.accountId,
      symbol: params.symbol,
      timeframe: params.timeframe,
      count: params.count ?? 120,
      topN: params.topN ?? 10,
      from: params.from ? timestampFromDate(params.from) : undefined,
      to: params.to ? timestampFromDate(params.to) : undefined,
    }),

  describeFeatures: (query: string) =>
    marketRegimeClient.describeMarketFeatures({ query }),
};

type GetKlineCacheStatusParams = {
  accountId: string;
  symbol: string;
  timeframe: string;
  from?: string;
  to?: string;
};

export const klineCacheApi = {
  getStatus: (params: GetKlineCacheStatusParams) =>
    klineCacheClient.getKlineCacheStatus({
      accountId: params.accountId,
      symbol: params.symbol,
      timeframe: params.timeframe,
      from: params.from,
      to: params.to,
    }),

  invalidate: (accountId: string, symbol: string, timeframe: string) =>
    klineCacheClient.invalidateKlineCache({
      accountId,
      symbol,
      timeframe,
    }),
};

import { indicatorComposerClient } from './connect';
import type { IndicatorPackage } from '../gen/indicator_composer_pb';

export type { IndicatorPackage };

export const indicatorComposerApi = {
  validateDSL: (dslJson: Record<string, unknown>) =>
    indicatorComposerClient.validateIndicatorDSL({ dslJson }),

  createPackage: (name: string, dslJson: Record<string, unknown>, description?: string, visibility?: string) =>
    indicatorComposerClient.createIndicatorPackage({
      name,
      dslJson,
      description: description ?? '',
      visibility: visibility ?? '',
    }),

  listPackages: (limit?: number, offset?: number, includePublic?: boolean) =>
    indicatorComposerClient.listIndicatorPackages({
      limit: limit ?? 20,
      offset: offset ?? 0,
      includePublic: includePublic ?? false,
    }),

  getPackage: (packageId: string) =>
    indicatorComposerClient.getIndicatorPackage({ packageId }),

  updateDSL: (packageId: string, dslJson: Record<string, unknown>) =>
    indicatorComposerClient.updateIndicatorPackageDSL({ packageId, dslJson }),

  evaluate: (params: {
    packageId: string;
    accountId: string;
    symbol: string;
    timeframe: string;
    count?: number;
  }) =>
    indicatorComposerClient.evaluateIndicatorPackage({
      packageId: params.packageId,
      accountId: params.accountId,
      symbol: params.symbol,
      timeframe: params.timeframe,
      count: params.count ?? 120,
    }),

  submitForReview: (packageId: string) =>
    indicatorComposerClient.submitIndicatorForReview({ packageId }),

  review: (packageId: string, reviewStatus: string, ratingSummary?: string) =>
    indicatorComposerClient.reviewIndicatorPackage({ packageId, reviewStatus, ratingSummary: ratingSummary ?? '' }),

  clone: (packageId: string, name: string) =>
    indicatorComposerClient.cloneIndicatorPackage({ packageId, name }),

  archive: (packageId: string) =>
    indicatorComposerClient.archiveIndicatorPackage({ packageId }),
};

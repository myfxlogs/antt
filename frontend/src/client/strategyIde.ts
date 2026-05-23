import { create } from "@bufbuild/protobuf";
import { strategyIdeClient } from "./connect";
import {
  ExtractMetadataRequestSchema,
  GetIdeContextRequestSchema,
  PreviewSignalsRequestSchema,
  ValidateDraftRequestSchema,
} from "@/gen/strategy_ide_pb";

export const strategyIdeApi = {
  getIdeContext: async (opts?: { templateId?: string; accountId?: string }) => {
    return await strategyIdeClient.getIdeContext(
      create(GetIdeContextRequestSchema, {
        templateId: opts?.templateId,
        accountId: opts?.accountId,
      }),
    );
  },
  validateDraft: async (code: string) => {
    return await strategyIdeClient.validateDraft(
      create(ValidateDraftRequestSchema, { code }),
    );
  },
  extractMetadata: async (code: string) => {
    return await strategyIdeClient.extractMetadata(
      create(ExtractMetadataRequestSchema, { code }),
    );
  },
  previewSignals: async (params: {
    code: string;
    accountId: string;
    symbol: string;
    timeframe: string;
  }) => {
    return await strategyIdeClient.previewSignals(
      create(PreviewSignalsRequestSchema, {
        code: params.code,
        accountId: params.accountId,
        symbol: params.symbol,
        timeframe: params.timeframe,
      }),
    );
  },
};

import { create } from '@bufbuild/protobuf';
import { timestampFromDate } from '@bufbuild/protobuf/wkt';
import { agentClient } from './connect';
import {
  CreateAgentTokenRequestSchema,
  ListAgentAuditLogsRequestSchema,
  ListAgentTokensRequestSchema,
  RevokeAgentTokenRequestSchema,
} from '@/gen/agent_gateway_pb';
import type { AgentAuditEntry, AgentToken } from '@/gen/agent_gateway_pb';

export type { AgentAuditEntry, AgentToken };

export type CreateAgentTokenParams = {
  name: string;
  scopes: string[];
  accountAllowlist: string[];
  symbolAllowlist: string[];
  paperOnly: boolean;
  rateLimitPerMin: number;
  expiresAt?: Date;
};

function splitList(raw: string): string[] {
  return (raw || '')
    .split(/[,;\s]+/)
    .map((s) => s.trim())
    .filter(Boolean);
}

export const agentGatewayApi = {
  listTokens: async (): Promise<AgentToken[]> => {
    const res = await agentClient.listAgentTokens(create(ListAgentTokensRequestSchema, {}));
    return res.tokens || [];
  },

  createToken: async (params: CreateAgentTokenParams): Promise<{ token: AgentToken; plaintextToken: string }> => {
    const res = await agentClient.createAgentToken(
      create(CreateAgentTokenRequestSchema, {
        name: params.name.trim(),
        scopes: params.scopes,
        accountAllowlist: params.accountAllowlist,
        symbolAllowlist: params.symbolAllowlist,
        paperOnly: params.paperOnly,
        rateLimitPerMin: params.rateLimitPerMin,
        expiresAt: params.expiresAt ? timestampFromDate(params.expiresAt) : undefined,
      }),
    );
    return {
      token: res.token!,
      plaintextToken: res.plaintextToken || '',
    };
  },

  /** @deprecated use createToken with scopes R */
  issueReadOnlyToken: async (params: { name: string }) =>
    agentGatewayApi.createToken({
      name: params.name,
      scopes: ['R'],
      accountAllowlist: [],
      symbolAllowlist: [],
      paperOnly: true,
      rateLimitPerMin: 60,
    }),

  revokeToken: async (tokenId: string) => {
    await agentClient.revokeAgentToken(create(RevokeAgentTokenRequestSchema, { tokenId }));
  },

  listAuditLogs: async (params: { tokenId?: string; limit?: number; offset?: number }): Promise<AgentAuditEntry[]> => {
    const res = await agentClient.listAgentAuditLogs(
      create(ListAgentAuditLogsRequestSchema, {
        tokenId: params.tokenId ?? '',
        limit: params.limit ?? 50,
        offset: params.offset ?? 0,
      }),
    );
    return res.entries || [];
  },

  splitAllowlist: splitList,
};

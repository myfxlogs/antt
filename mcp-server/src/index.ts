import { McpServer } from '@modelcontextprotocol/sdk/server/mcp.js';
import { StdioServerTransport } from '@modelcontextprotocol/sdk/server/stdio.js';
import { z } from 'zod';

const baseUrl = (process.env.ANTTRADER_CONNECT_URL || 'http://127.0.0.1:8080').replace(/\/+$/, '');
const token = process.env.ANTTRADER_ACCESS_TOKEN || '';

// ── 常量 ──

const DEFAULT_MCP_TOOL_ALLOWLIST = [
  'whoami',
  'list_accounts',
  'list_symbols',
  'get_quotes',
  'list_templates',
  'get_template',
  'list_strategy_assets',
  'get_strategy_asset',
] as const;

const SERVICES = {
  account: 'antrader.AccountService',
  job: 'antrader.JobService',
  market: 'antrader.MarketService',
  marketRegime: 'antrader.MarketRegimeService',
  strategy: 'antrader.StrategyService',
  strategyAsset: 'antrader.StrategyAssetService',
  strategyExperiment: 'antrader.StrategyExperimentService',
} as const;

// ── 工具函数 ──

function jsonText(data: unknown) {
  return { content: [{ type: 'text' as const, text: JSON.stringify(data, null, 2) }] };
}

function audit(event: string, fields: Record<string, unknown>) {
  console.error(JSON.stringify({
    t: 'mcp_audit', ts: new Date().toISOString(), event, baseUrl, ...fields,
  }));
}

function parseToolAllowlist(): Set<string> | null {
  const raw = process.env.ANTTRADER_MCP_TOOL_ALLOWLIST;
  if (raw === undefined) return new Set(DEFAULT_MCP_TOOL_ALLOWLIST);
  const trimmed = raw.trim();
  if (trimmed === '*') {
    audit('mcp_allowlist_all', { message: 'ANTTRADER_MCP_TOOL_ALLOWLIST=* — every registered tool is exposed' });
    return null;
  }
  const names = trimmed.split(',').map((s) => s.trim()).filter(Boolean);
  if (names.length === 0) {
    audit('mcp_allowlist_empty_fallback', { message: 'empty ANTTRADER_MCP_TOOL_ALLOWLIST — using built-in read-only default' });
    return new Set(DEFAULT_MCP_TOOL_ALLOWLIST);
  }
  return new Set(names);
}

function pageInput(input: { limit?: number; offset?: number }, defaultLimit = 20) {
  return { limit: input.limit ?? defaultLimit, offset: input.offset ?? 0 };
}

async function callConnect(service: string, method: string, body: Record<string, unknown>) {
  const response = await fetch(`${baseUrl}/${service}/${method}`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    body: JSON.stringify(body),
  });
  const text = await response.text();
  let data: unknown = text;
  if (text) {
    try { data = JSON.parse(text); } catch { data = text; }
  }
  if (!response.ok) {
    throw new Error(`ConnectRPC ${service}/${method} failed: ${response.status} ${text}`);
  }
  return data;
}

async function callJson(service: string, method: string, body: Record<string, unknown>) {
  return jsonText(await callConnect(service, method, body));
}

async function withToolAudit<T>(
  tool: string, inputSummary: Record<string, unknown>, fn: () => Promise<T>,
): Promise<T> {
  const t0 = Date.now();
  audit('tool_start', { tool, input: inputSummary });
  try {
    const out = await fn();
    audit('tool_ok', { tool, ms: Date.now() - t0 });
    return out;
  } catch (e) {
    const msg = e instanceof Error ? e.message : String(e);
    audit('tool_err', { tool, ms: Date.now() - t0, message: msg.slice(0, 500) });
    throw e;
  }
}

// ── 工具定义类型与注册 ──

/** ConnectRPC 代理工具定义 — 将输入转发到后端服务 */
interface ProxyToolDef {
  name: string;
  title: string;
  description: string;
  service: string;
  method: string;
  inputSchema: z.ZodRawShape;
  /** 将工具输入转换为 RPC 请求体，默认直接传递 */
  mapper?: (input: Record<string, unknown>) => Record<string, unknown>;
  /** 审计日志摘要，默认使用原始输入 */
  summary?: (input: Record<string, unknown>) => Record<string, unknown>;
}

/** 自定义处理工具（如 whoami） */
interface CustomToolDef {
  name: string;
  title: string;
  description: string;
  inputSchema: z.ZodRawShape;
  handler: (input: Record<string, unknown>) => Promise<ReturnType<typeof jsonText>>;
  auditSummary?: (input: Record<string, unknown>) => Record<string, unknown>;
}

type ToolDef = ProxyToolDef | CustomToolDef;

function isProxyTool(t: ToolDef): t is ProxyToolDef {
  return 'service' in t;
}

// ── 全部工具定义 ──

const TOOLS: ToolDef[] = [
  {
    name: 'whoami',
    title: 'Who am I',
    description: 'Return current MCP backend target and whether an access token is configured.',
    inputSchema: {},
    handler: async () => jsonText({ baseUrl, authenticated: token.length > 0 }),
    auditSummary: () => ({}),
  },
  {
    name: 'list_accounts',
    title: 'List accounts',
    description: 'List accounts visible to the authenticated user.',
    inputSchema: {},
    service: SERVICES.account,
    method: 'ListAccounts',
  },
  {
    name: 'list_symbols',
    title: 'List symbols',
    description: 'List market symbols for an account.',
    inputSchema: { accountId: z.string() },
    service: SERVICES.market,
    method: 'GetSymbols',
    summary: (i) => ({ accountId: i.accountId }),
  },
  {
    name: 'get_quotes',
    title: 'Get quotes',
    description: 'Get quotes for symbols through backend MarketService.',
    inputSchema: { accountId: z.string(), symbols: z.array(z.string()) },
    service: SERVICES.market,
    method: 'GetQuotes',
    summary: (i) => ({ accountId: i.accountId, symbolCount: (i.symbols as string[])?.length ?? 0 }),
  },
  {
    name: 'list_templates',
    title: 'List strategy templates',
    description: 'List strategy templates visible to the user.',
    inputSchema: {},
    service: SERVICES.strategy,
    method: 'ListTemplates',
  },
  {
    name: 'get_template',
    title: 'Get strategy template',
    description: 'Get a single strategy template by ID.',
    inputSchema: { id: z.string() },
    service: SERVICES.strategy,
    method: 'GetTemplate',
    summary: (i) => ({ id: i.id }),
  },
  {
    name: 'submit_backtest',
    title: 'Submit backtest',
    description: 'Submit a backend-authorized template backtest job.',
    inputSchema: {
      accountId: z.string(), templateId: z.string(), symbol: z.string(),
      timeframe: z.string(), initialCapital: z.number().optional(),
    },
    service: SERVICES.strategy,
    method: 'RunTemplateBacktest',
    mapper: (i) => ({ ...i, initialCapital: i.initialCapital ?? 10000 }),
    summary: (i) => ({ accountId: i.accountId, templateId: i.templateId, symbol: i.symbol }),
  },
  {
    name: 'get_backtest_job',
    title: 'Get job',
    description: 'Get a generic job by ID.',
    inputSchema: { jobId: z.string() },
    service: SERVICES.job,
    method: 'GetJob',
    summary: (i) => ({ jobId: i.jobId }),
  },
  {
    name: 'detect_market_regime',
    title: 'Detect market regime',
    description: 'Detect market regime through backend MarketRegimeService.',
    inputSchema: {
      accountId: z.string(), symbol: z.string(), timeframe: z.string(),
      modelId: z.string(), count: z.number().optional(),
    },
    service: SERVICES.marketRegime,
    method: 'DetectMarketRegime',
    mapper: (i) => ({ ...i, count: i.count ?? 120 }),
    summary: (i) => ({ accountId: i.accountId, symbol: i.symbol }),
  },
  {
    name: 'submit_strategy_experiment',
    title: 'Submit strategy experiment',
    description: 'Submit a strategy parameter experiment through backend StrategyExperimentService.',
    inputSchema: {
      baseTemplateId: z.string(),
      parameterSpace: z.record(z.string(), z.unknown()),
      searchMethod: z.string().optional(),
      maxCandidates: z.number().optional(),
      objective: z.string().optional(),
    },
    service: SERVICES.strategyExperiment,
    method: 'SubmitStrategyExperiment',
    mapper: (i) => ({
      ...i,
      searchMethod: i.searchMethod ?? 'grid',
      maxCandidates: i.maxCandidates ?? 12,
      objective: i.objective ?? 'balanced',
      idempotencyKey: `mcp-${Date.now()}`,
    }),
    summary: (i) => ({ baseTemplateId: i.baseTemplateId }),
  },
  {
    name: 'list_strategy_experiments',
    title: 'List strategy experiments',
    description: 'List strategy experiments visible to the authenticated user.',
    inputSchema: { limit: z.number().optional(), offset: z.number().optional() },
    service: SERVICES.strategyExperiment,
    method: 'ListStrategyExperiments',
    mapper: pageInput,
    summary: pageInput,
  },
  {
    name: 'list_experiment_candidates',
    title: 'List experiment candidates',
    description: 'List candidates for a strategy experiment.',
    inputSchema: { experimentId: z.string() },
    service: SERVICES.strategyExperiment,
    method: 'ListExperimentCandidates',
    summary: (i) => ({ experimentId: i.experimentId }),
  },
  {
    name: 'list_strategy_assets',
    title: 'List strategy assets',
    description: 'List strategy assets visible to the authenticated user.',
    inputSchema: { limit: z.number().optional(), offset: z.number().optional() },
    service: SERVICES.strategyAsset,
    method: 'ListStrategyAssets',
    mapper: pageInput,
    summary: pageInput,
  },
  {
    name: 'get_strategy_asset',
    title: 'Get strategy asset',
    description: 'Get a strategy asset by ID.',
    inputSchema: { assetId: z.string() },
    service: SERVICES.strategyAsset,
    method: 'GetStrategyAsset',
    summary: (i) => ({ assetId: i.assetId }),
  },
  {
    name: 'clone_strategy_asset',
    title: 'Clone strategy asset',
    description: 'Clone a strategy asset to a user-owned strategy template draft.',
    inputSchema: { assetId: z.string(), name: z.string().optional() },
    service: SERVICES.strategyAsset,
    method: 'CloneStrategyAsset',
    mapper: (i) => ({ assetId: i.assetId, name: i.name ?? 'MCP cloned strategy asset' }),
    summary: (i) => ({ assetId: i.assetId }),
  },
];

// ── 注册所有工具 ──

const server = new McpServer({ name: 'anttrader-mcp-server', version: '0.1.0' });
const allow = parseToolAllowlist();

for (const tool of TOOLS) {
  if (allow !== null && !allow.has(tool.name)) continue;

  const { name, title, description, inputSchema } = tool;

  if (isProxyTool(tool)) {
    server.registerTool(name, { title, description, inputSchema }, async (input) =>
      withToolAudit(
        name,
        tool.summary?.(input as Record<string, unknown>) ?? (input as Record<string, unknown>),
        () => callJson(tool.service, tool.method, tool.mapper?.(input as Record<string, unknown>) ?? (input as Record<string, unknown>)),
      ),
    );
  } else {
    // Custom handler tool
    server.registerTool(name, { title, description, inputSchema }, async (input) =>
      withToolAudit(
        name,
        tool.auditSummary?.(input as Record<string, unknown>) ?? (input as Record<string, unknown>),
        () => tool.handler(input as Record<string, unknown>),
      ),
    );
  }
}

// ── 启动日志 ──

const enabledNames = TOOLS.filter((t) => allow === null || allow.has(t.name)).map((t) => t.name);

audit('mcp_server_ready', {
  toolCount: enabledNames.length,
  tools: enabledNames,
  allowlistMode: allow === null ? 'all' : 'restricted',
});

await server.connect(new StdioServerTransport());

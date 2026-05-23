# AntTrader MCP Server

AntTrader MCP Server exposes a narrow tool surface for agent workflows. It calls AntTrader backend through ConnectRPC only and does not read the database, credentials, or trading adapters directly.

## Configuration

- `ANTTRADER_CONNECT_URL`: backend ConnectRPC base URL, default `http://127.0.0.1:8080`
- `ANTTRADER_ACCESS_TOKEN`: user JWT or agent token used as `Authorization: Bearer ...`
- `ANTTRADER_MCP_TOOL_ALLOWLIST`: comma-separated tool names to expose. **Unset** = built-in **read-only default** (whoami, accounts, symbols, quotes, templates, strategy assets — **no** backtest, regime detect, experiments, or clone). Set to **`*`** to register every tool below (not recommended without scoped tokens). Empty value falls back to the read-only default. See **`docs/未完成/专项设计/MCP工具面专项设计.md`** §13.

Each tool invocation writes one JSON line to **stderr** (`t: "mcp_audit"`, `tool_start` / `tool_ok` / `tool_err`) for local aggregation; this is not a substitute for backend Agent audit when that gateway exists.

## Commands

```bash
npm install
npm run build
npm start
```

## Tools（完整注册表；是否暴露由 allowlist 决定）

- **默认开启（只读）**：`whoami`, `list_accounts`, `list_symbols`, `get_quotes`, `list_templates`, `get_template`, `list_strategy_assets`, `get_strategy_asset`
- **需显式加入 allowlist**：`submit_backtest`, `get_backtest_job`, `detect_market_regime`, `submit_strategy_experiment`, `list_strategy_experiments`, `list_experiment_candidates`, `clone_strategy_asset`

所有写类与重计算仍走后端鉴权与业务校验；MCP 层仅缩小**工具暴露面**并打 stderr 审计行。

# AntTrader 项目全景与新成员唯一入口手册

> **文档状态**：当前主手册（2026-05-06）  
> **适用对象**：第一次接触 AntTrader 的开发、测试、技术负责人、AI 协作成员。  
> **阅读目标**：只读这一份文档，即可理解 AntTrader 的产品定位、技术路线、系统结构、关键链路、工程约束和上手方式，并在读完后开始承担开发工作。  
> **使用方式**：默认把本文作为新成员唯一入口；其余文档只有在你开始做某个专项时，才需要按本文指引定向下钻。  
> **重要说明**：本文不承接已归档到 `docs/过时文档/` 的旧方案叙事，但会继承其中仍然有效的硬约束，例如禁止新增 WebSocket、禁止新增 REST 主业务面、禁止轮询作为实时主路径、长任务必须使用 Job + SSE 或 Connect Stream、AI/Agent 不得绕过 RiskEngine 或直接实盘。

---

## 1. 用一句话理解 AntTrader

```text
AntTrader 是一个面向 MT4/MT5 外汇交易场景的私有化 AI 量化交易工作台。
```

它的核心不是做“市场覆盖最广”的交易平台，而是把下面这条链路打通并做深：

```text
账户连接 -> AI 辅助策略开发 -> 单次回测 -> 参数实验 -> 风控校验 -> 调度执行 -> 日志与复盘 -> Agent/MCP 辅助
```

如果你把 AntTrader 理解成一个“会写策略、会跑回测、会做实验、但最终仍由风控和执行系统兜底”的外汇量化平台，你的理解就基本正确。

---

## 2. 项目要解决什么问题

AntTrader 的目标用户主要有四类：

| 用户 | 他们真正想要的东西 | AntTrader 提供的核心价值 |
|------|--------------------|--------------------------|
| 外汇交易者 | 把 MT4/MT5 账户、订单、持仓、风险和策略放进一个统一系统 | 多账户管理、策略调度、交易执行、风险控制 |
| 策略开发者 | 快速写 Python 策略、跑回测、调参数、看结果 | Python strategy-service、回测引擎、实验工作台 |
| 普通用户 / 新手 | 不一定会写代码，但想利用 AI 和示例策略降低门槛 | AI 策略生成、模板、引导式工作流 |
| 管理员 / 运营 | 管理用户、账户、交易监控、系统配置和审计 | Admin 后台、日志、配置、监控、Agent 安全边界 |

从产品视角看，AntTrader 要同时满足三件事：

1. 能生成或编辑策略。
2. 能对策略做可信的回测、实验和风险评估。
3. 能把通过校验的策略安全地运行在 MT4/MT5 账户上。

---

## 3. 产品边界和不做什么

理解边界比理解功能更重要。AntTrader 当前阶段明确不追求下面这些方向：

| 不做的方向 | 原因 |
|------------|------|
| 首轮扩展到 Crypto / IBKR / 多交易所实盘 | 会扩大账户模型、订单模型、风控模型和结算复杂度，稀释当前 MT4/MT5 主线 |
| 让 LLM 或 Agent 直接启用实盘策略 | 违反当前安全边界，RiskEngine 必须保留最终控制权 |
| 依赖 WebSocket 做实时主路径 | 当前架构明确要求 Connect / SSE，不新增 WS |
| 为了赶进度新增 REST 主业务接口 | 当前系统已经明确选择 ConnectRPC / Proto 作为主契约 |
| 让前端承担评分、风控、Regime 判定 | 权威结论必须在后端或 strategy-service 产生 |
| 让实验结果直接变成交易指令 | 实验只产出候选、评分、建议和草稿 |

所以你后续如果提方案，必须默认站在这个边界内思考。只要一个方案开始碰“直接实盘”“加个 REST 快点”“前端自己算一下分数”“先轮询做起来”，就说明已经偏离项目主路线了。

---

## 4. 项目当前技术路线

### 4.1 总体架构

AntTrader 是一个“Go 核心服务 + Python 策略服务 + React 前端 + Postgres/Redis”的混合架构：

```text
Frontend (React/Vite)
  -> ConnectRPC / SSE
Backend (Go)
  -> Repository / Service / Connect Handlers
  -> Postgres / Redis
  -> MT4/MT5 Adapter / Connection
  -> Strategy-service (Python)
Strategy-service (FastAPI)
  -> Python sandbox
  -> Backtest engine
  -> Objective score / memory / external helpers
MCP Server (Node/TS)
  -> ConnectRPC only
```

### 4.2 为什么是这样的架构

- Go backend 负责高并发、账户交易、调度、风控、实时事件、接口契约。
- Python strategy-service 负责 Python 策略执行、沙箱、回测、部分评分逻辑，因为策略脚本和量化计算天然更适合 Python 生态。
- React 前端负责统一工作台和管理后台。
- Postgres 存业务事实，Redis 做缓存、状态、分布式辅助。
- MCP Server 不直接碰数据库和交易适配器，只通过 ConnectRPC 暴露受控工具给 AI 客户端。

这个拆分意味着：

- 交易安全和业务权威在 Go backend。
- Python 是“策略执行与研究引擎”，不是业务主脑。
- 前端是展示和交互层，不负责权威计算。

---

## 5. 当前运行中的服务和职责

根据当前 `docker-compose.yml`，项目核心服务如下：

| 服务 | 目录 | 默认端口 | 作用 |
|------|------|----------|------|
| `frontend` | `frontend/` | `8012 -> 8080` | Web UI，包含主用户界面和管理界面 |
| `backend` | `backend/` | `8080` | Go 核心服务，提供 ConnectRPC、业务逻辑、调度、风控、账户交易、日志 |
| `strategy-service` | `strategy-service/` | `8081` | Python 策略服务，执行策略、回测、评分、memory |
| `postgres` | Compose image | `5432` | 主数据库 |
| `redis` | Compose image | `6379` | 缓存和状态辅助 |
| `strategy-usercode-worker` | `strategy-service/` | profile-only | 用户代码独立 worker 占位，默认不启动 |

这几个服务是你理解整个项目的最小单位。AntTrader 不是一个“单一后端 + 前端”的小应用，而是一个已经在往平台化发展的多服务系统。

---

## 6. 仓库目录怎么读

只要认清下面这些目录，新成员就不会在代码里迷路。

### 6.1 根目录重点

| 路径 | 含义 |
|------|------|
| `backend/` | Go 核心业务服务 |
| `frontend/` | React 前端 |
| `strategy-service/` | Python 策略与回测服务 |
| `proto/` | Protobuf 契约定义，接口事实来源 |
| `mcp-server/` | 面向 AI 客户端的 MCP 服务器 |
| `docs/` | 当前文档；你正在看的这份手册在这里 |
| `docs/过时文档/` | 历史方案与旧文档存档，只作背景和约束来源，不作当前方案入口 |
| `scripts/` | 仓库校验、辅助脚本 |
| `tools/proto-gen/` | Protobuf 代码生成工具链 |
| `docker-compose.yml` | 本地和部署环境的服务编排 |
| `Makefile` | 常用构建、测试、proto 生成、验证命令 |
| `.env.example` | 环境变量模板 |

### 6.2 `backend/` 怎么看

`backend/` 是项目主脑，建议按这条路径理解：

| 路径 | 作用 |
|------|------|
| `backend/cmd/` | 程序入口、工具命令 |
| `backend/internal/connect/` | ConnectRPC handler 层，最接近对外 API |
| `backend/internal/service/` | 业务服务层，真正的业务编排中心 |
| `backend/internal/repository/` | 数据访问层 |
| `backend/internal/model/` | 领域模型 |
| `backend/internal/regime/` | 市场状态 / Regime 规则检测与指标 |
| `backend/internal/interceptor/` | 鉴权、scope、请求拦截 |
| `backend/internal/stream/` | 流和事件相关基础设施 |
| `backend/internal/adapter/` | MT4/MT5 适配器封装 |
| `backend/internal/connection/` | MT4/MT5 连接管理 |
| `backend/internal/server/` | HTTP / 服务端启动相关 |
| `backend/migrations/` | 数据库迁移 |

最重要的一点：**Connect handler 不是业务本体，业务核心在 `service/`。**

### 6.3 `frontend/` 怎么看

`frontend/src/` 主要分成几层：

| 路径 | 作用 |
|------|------|
| `pages/` | 页面级功能 |
| `components/` | 通用组件和域组件 |
| `client/` | ConnectRPC 前端客户端封装 |
| `gen/` | Protobuf 生成的 TS 类型和客户端定义 |
| `hooks/` | 页面/数据/实时订阅逻辑 |
| `stores/` | Zustand 状态 |
| `i18n/` | 多语言资源 |
| `providers/` | 上下文提供者，比如 ConnectProvider |
| `config/` | 功能开关和配置 |

最重要的一点：**前端业务数据应该优先从 `client/` 拿，不要绕开现有客户端层直接乱写请求。**

### 6.4 `strategy-service/` 怎么看

| 路径 | 作用 |
|------|------|
| `app/main.py` | FastAPI 入口 |
| `app/routes/` | HTTP 路由：策略、回测、objective score、memory 等 |
| `app/engine/` | 回测引擎核心：market、portfolio、fill、margin、metrics、runner、sandbox |
| `app/services/` | 辅助服务，比如 objective score |
| `app/schemas.py` | Pydantic 模型定义 |
| `app/risk_sizing.py` | 仓位计算逻辑 |
| `app/memory.py` | 策略 / 回测记忆系统 |

最重要的一点：**这里是策略执行和量化计算的重心，不是交易主状态中心。**

### 6.5 `proto/` 怎么看

`proto/` 是整个系统接口的事实来源。当前已经有大量服务：

- 认证、账户、交易、市场、流。
- 策略、Python 策略、回测、回测数据、实验。
- AI、Debate、CodeAssist、SystemAI。
- Admin、Analytics、Log、ScheduleHealth。
- StrategyAsset、MarketRegime、Job、Agent 等。

如果你在改接口，优先顺序必须是：

```text
改 proto -> 生成代码 -> 改 backend handler/service -> 改 frontend client/page
```

不是反过来。

---

## 7. 前端当前有哪些主页面

根据 `frontend/src/App.tsx`，当前主路由大致如下：

| 路由域 | 页面 |
|--------|------|
| `/login`, `/register` | 登录注册 |
| `/` | Dashboard |
| `/accounts/*` | 账户详情、绑定账户 |
| `/analytics` | 汇总分析 |
| `/ai/*` | AI 助手、辩论、AI 设置、agents |
| `/strategy/workspace` | 策略工作区概览 |
| `/strategy/templates` | 策略模板 |
| `/strategy/experiments` | 策略实验 |
| `/strategy/market-regime*` | 市场状态、模型、指标 |
| `/strategy/assets` | 策略资产 |
| `/strategy/schedules*` | 策略调度和日志 |
| `/logs` | 系统日志 |
| `/admin/*` | 用户、账户、交易监控、操作日志、系统配置 |

对新成员来说，最重要的是知道：**`/strategy` 是业务核心工作台，`/ai` 是策略生成辅助，`/admin` 是后台治理入口。**

---

## 8. 后端当前有哪些核心服务

从 `backend/internal/transport/connect/register.go` 看，当前已经注册的 Connect 服务非常多。可以按业务域理解：

### 8.1 基础域

- `AuthService`
- `AccountService`
- `TradingService`
- `MarketService`
- `StreamService`
- `LogService`
- `JobService`

### 8.2 策略与量化域

- `StrategyService`
- `PythonStrategyService`
- `BacktestDatasetService`
- `BacktestTradesService`
- `StrategyExperimentService`
- `StrategyAssetService`
- `MarketRegimeService`
- `ObjectiveScoreService`
- `IndicatorCatalogService`
- `ScheduleHealthService`

### 8.3 AI 域

- `AIService`
- `DebateV2Service`
- `DebateV2StreamService`
- `AIPrimaryService`
- `CodeAssistService`
- `SystemAIService`
- `AgentTokenService`

### 8.4 管理与分析域

- `AdminUserService`
- `AdminAccountService`
- `AdminTradingService`
- `AdminConfigService`
- `AdminLogService`
- `AdminSystemService`
- `AnalyticsService`
- `EconomicDataService`

这说明项目已经不是“只有几个 API”的早期系统，而是有明确领域切分的工作平台。

---

## 9. 核心业务链路怎么理解

### 9.1 账户和交易链路

```text
用户绑定 MT4/MT5 账户
  -> 后端加密保存账户配置
  -> connection/adapter 负责真实连接和能力访问
  -> trading service / execution gateway 负责下单、查询、回报
  -> 风控检查通过后才进入交易执行
  -> 日志、持仓、订单、账户摘要回写数据库和事件流
```

这里的关键原则：**账户事实和交易风险由 Go backend 控制，不由 Python 策略服务控制。**

### 9.2 策略开发链路

```text
用户在前端编辑或创建策略模板
  -> 调用后端 Strategy / PythonStrategy 接口
  -> strategy-service 校验或执行 Python 代码
  -> 返回参数、信号或错误
  -> 模板保存在后端数据库
```

这里的关键原则：**策略代码可以在 Python 中运行，但策略模板和业务流程由后端管理。**

### 9.3 回测链路

```text
前端提交回测请求
  -> backend 创建 BacktestRun 或直接调用 Python strategy-service
  -> strategy-service engine/runner 执行回测
  -> 生成 metrics / risk_assessment / trades / equity_curve
  -> backend 记录回测结果
  -> 前端展示指标、交易明细、风险评估
```

这里的关键原则：**回测是策略研究能力的一部分，但其结果要回到后端形成可追溯记录。**

### 9.4 实验链路

```text
用户选择模板 + 参数空间 + 品种 + 周期
  -> StrategyExperimentWorker 展开参数空间
  -> 触发一组候选回测
  -> 对候选进行评分和排序
  -> 结合 Regime 得到 regime_fit
  -> 用户把候选提升为草稿，而不是直接上线
```

这里的关键原则：**实验只是候选生成和排序工具，不是自动交易器。**

### 9.5 调度执行链路

```text
用户从模板创建 schedule
  -> backend 记录调度配置
  -> schedule runner 按规则驱动策略执行
  -> 执行前走 RiskEngine
  -> 调用 strategy-service 或本地策略执行逻辑生成信号
  -> 通过 execution gateway 路由到 MT4/MT5
  -> 记录运行日志、订单日志、执行日志、风险日志
```

这里的关键原则：**调度是业务闭环，不是简单的 cron job。** 它受到风险门禁、账户状态、策略状态、回测结论等共同约束。

### 9.6 AI / Debate 链路

```text
用户描述策略意图
  -> Debate / CodeAssist 发起异步 Job
  -> 多模型生成候选代码或建议
  -> 通过 SSE / stream 把进度和结果推给前端
  -> 用户确认后保存为模板或继续修改
```

这里的关键原则：**AI 是策略开发辅助，不是交易执行权威。**

### 9.7 Agent / MCP 链路

```text
AI 客户端调用 MCP 工具
  -> mcp-server 只通过 ConnectRPC 访问 backend
  -> backend 用用户 token 或 agent token 鉴权
  -> scope 控制可读、可回测、可写草稿等边界
  -> 工具调用写审计日志
```

这里的关键原则：**MCP 是后端能力的受控镜像，不是捷径，更不是后门。**

---

## 10. 当前最重要的几个子系统

### 10.1 RiskEngine

RiskEngine 是项目安全边界的核心之一。你可以把它理解为：

```text
任何可能走向真实交易或调度启用的动作，最终都必须经过 RiskEngine 或等价后端风险门禁。
```

它不是“页面提示”，而是业务最终裁决者之一。当前风险检查覆盖的方向包括：

- 最大持仓数。
- 最大手数。
- 每日亏损限制。
- 回撤限制。
- 手动交易、自动交易、调度启用等不同来源的风险决策。

如果你做任何会影响交易的需求，先问自己一句：**这个动作最终在哪里经过 RiskEngine？**

### 10.2 Job + SSE

Ant 当前对长任务的统一做法是：

```text
先拿 job_id
再通过 SSE 或 Connect Stream 订阅进度和结果
```

这套模式用于：

- AI 辩论。
- 回测或回测观察。
- 策略实验。
- Agent 侧可能触发的重计算任务。

如果你要加一个“跑一会儿才能出结果”的能力，默认就应该接到 Job + SSE，而不是同步等完，更不是前端轮询。

### 10.3 Market Regime

`backend/internal/regime/` 和 `MarketRegimeService` 是当前市场状态能力的基础。它的作用不是自动帮用户下单，而是给：

- 策略实验评分。
- 策略适配提示。
- 调度健康。
- AI 生成上下文。
- 后续 Agent 可消费的市场分析上下文。

### 10.4 Strategy-service 回测引擎

`strategy-service/app/engine/` 是项目里量化计算最重的一块。当前已有：

- market simulator。
- portfolio。
- fill model。
- cost model。
- margin model。
- metrics builder。
- sandbox。
- runner。

你做任何回测相关需求，都应该先看这层，而不是直接从页面推断回测逻辑。

### 10.5 MCP Server

`mcp-server/README.md` 已经明确了一件很重要的事：

```text
MCP 只调用 backend ConnectRPC，不直接读取数据库、凭证或交易适配器。
```

这说明 MCP 是受控工具层，定位正确。任何后续 AI 接入都应该继续遵守这个边界。

---

## 11. 当前工程约束和硬红线

这部分是新成员最容易踩坑的地方，必须单独记住。

### 11.1 接口形态

- 新业务接口优先 ConnectRPC / Proto。
- 不新增 REST 作为主业务入口。
- 服务间高性能调用可用 gRPC。
- 前端通过 Connect-Web 和生成的 TS 类型访问接口。

### 11.2 实时与长任务

- 不新增 WebSocket。
- 不用轮询作为实时主路径。
- 长任务必须走 Job + SSE 或 Connect Stream。
- SSE 可用 `GET + text/event-stream`，但这是流式订阅，不是 REST 资源 CRUD。
- SSE 需要短期 stream token 或等价凭证，不把长期 token 暴露在 URL 主路径。

### 11.3 AI 和 Agent 边界

- LLM 可以生成候选、解释、调参建议、草稿。
- LLM 不能直接启用调度或下单。
- Agent 不能绕过 RiskEngine。
- Agent 默认只读或研究能力优先，交易能力后置。
- Agent 不直接读数据库、账户密钥或底层适配器。

### 11.4 策略实验边界

- 实验只产出候选参数、候选草稿、评分和建议。
- 实验结果不能直接变成交易指令。
- 候选最多提升为草稿或模板版本。
- 正式调度前仍需模板校验、复核回测和 RiskEngine。

### 11.5 前端职责边界

- 前端不计算权威评分。
- 前端不计算风控结论。
- 前端不计算 Regime 权威结论。
- 前端负责展示、交互、表单、错误态、空状态、多语言和工作流组织。

### 11.6 市场范围边界

- 首轮聚焦 MT4/MT5 外汇交易。
- 不因为参考 QuantDinger 就立即扩展 Crypto / IBKR 实盘。
- 交易执行适配器抽象的近期目标是治理 MT4/MT5 内部边界。

---

## 12. 开发时你应该怎么想

一个新成员最容易犯的错，是把 AntTrader 当成“页面多一点的 CRUD 项目”。它不是。

你应该带着下面这些思路工作：

### 12.1 先判断改动落在哪一层

| 你要做的事 | 先看哪里 |
|------------|----------|
| 页面布局、交互、空状态、多语言 | `frontend/src/pages`、`components`、`i18n` |
| 增一个页面已有数据展示 | `frontend/src/client` + 对应 Connect service |
| 改接口字段 | `proto/` -> `backend/internal/connect/` -> `frontend/src/client/` |
| 改业务流程 | `backend/internal/service/` |
| 改数据库读写 | `backend/internal/repository/` + `migrations/` |
| 改回测逻辑 | `strategy-service/app/engine/` |
| 改策略执行或校验 | `strategy-service/app/routes/strategy.py` / `engine/sandbox.py` |
| 改市场状态或实验评分 | `backend/internal/regime/`、`strategy_experiment_*` |
| 改 Agent/MCP 能力 | `mcp-server/` + backend 鉴权与 scope |

### 12.2 先找事实来源，再改代码

默认顺序是：

```text
看 proto / 看 service / 看 page / 看测试 / 再动手
```

不要先从 UI 文案或旧文档猜逻辑。

### 12.3 任何“能影响真实交易”的改动都要自查

自查四问：

1. 会不会绕过 RiskEngine？
2. 会不会改变订单/持仓/资金语义？
3. 会不会让策略实验或 AI 输出直接触达实盘？
4. 会不会引入新的实时或鉴权风险？

只要这四问里有一个答案不清楚，就不应该直接下手提交。

---

## 13. 当前工具链和日常命令

### 13.1 构建与运行

常用命令来自根目录 `Makefile`：

```bash
make build
make run
make test
make docker-up
make docker-down
make docker-build
```

### 13.2 Proto 相关

```bash
make proto-tools
make proto
```

含义：

- 安装 Go 和 TS 的 proto 工具链。
- 根据 `buf.yaml` 和 `proto/` 生成 Go / TS 代码。

### 13.3 校验

```bash
make verify
make verify-all
```

`verify-all` 目前会做：

- 行数约束检查。
- secret 字符串检查。
- backend `go vet` + `go test`。
- frontend `lint` + `build`。
- strategy-service `compileall` + `pytest`。

如果你改动跨越多个服务，优先跑 `make verify-all`。

---

## 14. 当前关键依赖与版本印象

你不需要背所有依赖，但需要知道项目主栈是什么：

### 14.1 Backend

- Go `1.25.6`
- `connectrpc.com/connect`
- `google.golang.org/grpc`
- `google.golang.org/protobuf`
- `pgx`、`sqlx`、`gorm`
- `redis/go-redis`
- `zap`

### 14.2 Frontend

- React `19`
- TypeScript `5.9`
- Vite `7`
- Ant Design `6`
- Connect-Web `2`
- Protobuf-ES `2`
- Zustand
- i18next
- lightweight-charts

### 14.3 Strategy-service

- FastAPI
- Uvicorn
- Pydantic `2`
- NumPy / Pandas
- RestrictedPython
- Pytest

### 14.4 MCP Server

- TypeScript
- `@modelcontextprotocol/sdk`

这意味着：

- 前端和 backend 的契约是强类型、生成式的。
- Python 服务是量化计算和策略执行辅助，不是杂糅业务逻辑的万能层。
- MCP 工具面应延续 Connect-only 的原则。

---

## 15. 如果你今天刚加入，第一天应该怎么上手

下面是一条真实可执行的上手路径。

### 15.1 先建立全局图

只做这几件事：

1. 读完本文。
2. 看一次 `docker-compose.yml`，知道服务有哪些。
3. 看一次 `frontend/src/App.tsx`，知道页面地图。
4. 看一次 `backend/internal/transport/connect/register.go`，知道服务地图。
5. 看一次 `strategy-service/app/main.py` 和 `engine/runner.py`，知道 Python 服务的职责。

做到这一步，你就已经比“只看 README”的上手强很多了。

### 15.2 再做一次代码纵切

推荐这条纵切：

```text
前端策略实验页
  -> frontend/src/pages/strategy/StrategyExperimentPage.tsx
  -> frontend/src/client/strategyExperiment.ts
  -> proto/strategy_experiment*.proto
  -> backend/internal/connect/strategy_experiment_service.go
  -> backend/internal/service/strategy_experiment_worker.go
  -> backend/internal/service/backtest_run_service.go
  -> strategy-service/app/routes/backtest.py
  -> strategy-service/app/engine/runner.py
```

为什么推荐这条：

- 它同时包含前端页面、Connect 客户端、Proto 契约、Go service、后台 worker、Python 回测引擎。
- 一次走通，就基本理解了 AntTrader 的跨层协作方式。

### 15.3 第一个适合新成员的任务类型

优先做这些任务最容易建立信心：

| 任务类型 | 理由 |
|----------|------|
| 页面空状态、CTA、错误态优化 | 能熟悉前端结构和业务流程 |
| 给现有 Connect 接口补字段并同步前端展示 | 能熟悉 proto -> backend -> frontend 流程 |
| 回测结果页增加解释字段 | 能熟悉 strategy-service 返回和 backend 存储 |
| 风控拒绝信息展示 | 能理解 RiskEngine 和交易边界 |
| 实验页阶段展示优化 | 能熟悉 Job + SSE 模型 |

暂时不要把第一任务选成：

- 重写调度器。
- 扩展新交易所实盘。
- 大规模改 auth / scope。
- 重构 entire backtest engine。

---

## 16. 当前项目最值得继续强化的方向

这是理解技术路线和未来方向的关键。

### 16.1 核心方向一：Strategy IDE

Ant 当前能力已经不少，但策略开发体验还不够“一页闭环”。项目正在往下面这个方向收敛：

```text
Strategy IDE
  = 代码编辑 + 参数识别 + AI 辅助 + 回测 + Regime + 实验入口 + 保存模板
```

### 16.2 核心方向二：回测、实验、Regime 形成统一工作流

不是各做各的页面，而是形成：

```text
单次回测 -> 实验候选 -> Regime Fit -> 草稿提升 -> 调度前检查
```

### 16.3 核心方向三：风险解释产品化

RiskEngine 不能只是 backend 内部能力，前端和用户也要看得懂：

- 为什么被拒绝。
- 哪个风险规则触发了。
- 是否可重试。
- 下一步应该改什么。

### 16.4 核心方向四：Agent / MCP 产品化

MCP 不是锦上添花，而是未来 AI 工作流的受控入口。正确路线是：

- 先做只读和回测类工具。
- 强化 token、scope、审计。
- 再考虑更强写能力。
- 最后才讨论交易类能力。

### 16.5 核心方向五：继续做深 MT4/MT5 外汇主线

Ant 的现实优势是外汇交易场景深度，而不是市场覆盖广度。接下来应该优先做深：

- 账户连接体验。
- 点差、滑点、杠杆、风控、调度、回测解释。
- 外汇策略示例和工作台。
- 与 MT 执行细节更贴合的日志和诊断。

---

## 17. 常见误区

### 17.1 误区：前端页面就是业务主逻辑

不对。前端只是工作台，业务规则在 backend 和 strategy-service。

### 17.2 误区：Python 服务可以直接接管交易流程

不对。Python 负责策略和回测，交易主权限仍在 backend。

### 17.3 误区：加一个 REST 接口更快

短期可能更快，长期会破坏当前 Connect / Proto 主路线，所以不应该默认这么做。

### 17.4 误区：轮询先做起来再说

如果这是实时主路径，就已经违反当前架构红线。要先想 Job/SSE/Connect Stream。

### 17.5 误区：AI 能生成代码，说明可以直接自动上线

不对。AI 只能进入候选、草稿、回测、实验和建议链路，不能绕过复核和 RiskEngine。

---

## 18. 当你需要继续深入时，下一步看什么

虽然本文目标是“只读这一份就能开工”，但真正开始专项开发后，仍然会需要定向下钻。建议按下面的方式找资料：

| 你要做的事 | 下一步优先看 |
|------------|----------------|
| 改接口和流式约束 | `docs/过时文档/接口与数据流架构约定.md` |
| 想理解历史系统结构演进 | `docs/过时文档/进行中/项目技术全景分析报告.md` |
| 想做策略实验和 Regime | 先看当前代码，再参考 `docs/过时文档/已完成/策略实验与评分专项设计.md` 与相关专项背景 |
| 想做 Agent/MCP | `mcp-server/README.md` + backend Agent/Job 相关代码 |
| 想做策略资产 | 先看当前 `strategy asset` 代码，再按新方案收敛，不直接套旧市场化方案 |

注意：这些文档是“下钻背景材料”，不是替代本文的主入口。

---

## 19. 你读完本文后，应该已经能回答的问题

如果你已经能回答下面这些问题，就说明你对项目已经建立了足够完整的认知，可以开始接工作：

1. AntTrader 的主市场和主用户是谁？
2. 为什么 backend 要用 Go，而策略执行要放 Python？
3. 为什么项目坚持 ConnectRPC / Proto，而不是继续扩散 REST？
4. 为什么长任务必须走 Job + SSE，而不是同步等待或轮询？
5. RiskEngine 在整个系统里的地位是什么？
6. 策略实验和回测的关系是什么？
7. Regime 为什么只是上下文，不是自动交易依据？
8. MCP Server 为什么不能直连数据库或交易适配器？
9. 你要改一个页面字段时，应该先改哪层？
10. 哪些方向是当前明确不做的？

如果你能回答这些问题，已经足够开始承担大部分产品开发、后端接口演进、前端工作台优化和策略研究相关任务。

---

## 20. 对新成员最重要的一句话

```text
AntTrader 的核心不是“让 AI 自动交易”，而是“让用户在 AI 辅助下，更安全、更高效地开发、验证、优化并运行外汇量化策略”。
```

只要你后续的设计和代码始终服务这句话，就很少会跑偏。

---

## 21. 修订记录

| 日期 | 修订 |
|------|------|
| 2026-05-06 | 初版：作为新成员唯一入口手册，覆盖产品定位、系统结构、目录地图、核心链路、工程红线、上手路径和当前技术路线。 |

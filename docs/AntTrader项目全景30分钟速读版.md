# AntTrader 项目全景 30 分钟速读版

> **文档状态**：速读版（2026-05-06）  
> **适用对象**：刚加入项目、需要在 30 分钟内建立全局认知的开发、测试、产品、协作成员。  
> **目标**：读完本文，能够知道 AntTrader 是什么、为什么这样设计、代码主要在哪、哪些事情能做、哪些事情不能做、第一步应该从哪里开始。  
> **关系说明**：本文是 [`AntTrader项目全景与新成员唯一入口手册.md`](./AntTrader项目全景与新成员唯一入口手册.md) 的压缩版；需要完整背景、目录细节和链路展开时，再读完整手册。

---

## 1. 一句话理解项目

```text
AntTrader 是一个面向 MT4/MT5 外汇交易场景的私有化 AI 量化交易工作台。
```

它不是一个追求“支持所有市场”的大而全平台，而是聚焦一条更深的主链路：

```text
账户连接 -> AI 辅助策略开发 -> 单次回测 -> 参数实验 -> 风控校验 -> 调度执行 -> 日志复盘 -> Agent/MCP 辅助
```

如果你记住这条主链路，后面看代码就不容易跑偏。

---

## 2. 项目要解决什么问题

AntTrader 同时服务四类用户：

| 用户 | 核心诉求 | 系统提供的价值 |
|------|----------|----------------|
| 外汇交易者 | 统一管理 MT4/MT5 账户、订单、风险和策略 | 账户管理、交易执行、调度、风控 |
| 策略开发者 | 写 Python 策略、跑回测、调参数、看结果 | strategy-service、回测引擎、实验工作台 |
| 新手用户 | 降低量化和代码门槛 | AI 生成、模板、引导式工作流 |
| 管理员 | 管用户、日志、系统配置、审计 | Admin 后台、审计、交易监控 |

项目真正想做到的是：

1. 让用户更容易生成和编辑策略。
2. 让回测、实验和 Regime 结果可信、可解释。
3. 让通过验证的策略在 MT4/MT5 场景下安全运行。

---

## 3. 技术路线为什么是现在这样

AntTrader 采用“Go 主服务 + Python 策略服务 + React 前端”的混合架构。

### 3.1 服务分工

| 服务 | 技术 | 负责什么 |
|------|------|----------|
| `backend` | Go | 主业务逻辑、ConnectRPC、调度、风控、账户、交易、日志 |
| `strategy-service` | Python / FastAPI | Python 策略执行、回测引擎、评分辅助、沙箱 |
| `frontend` | React / Vite | 用户工作台和管理后台 |
| `postgres` | PostgreSQL | 主数据库 |
| `redis` | Redis | 缓存、状态、辅助能力 |
| `mcp-server` | Node / TS | 面向 AI 客户端的受控工具层 |

### 3.2 为什么不是单体

- Go 更适合承载交易、调度、鉴权、风控和实时服务。
- Python 更适合策略脚本、量化计算和回测生态。
- 前端只做工作台，不做权威计算。
- MCP 只通过 backend 暴露受控工具，不直接碰数据库或交易适配器。

一句话总结：

```text
Go 负责“业务真相和安全边界”，Python 负责“策略执行与量化计算”，前端负责“工作台体验”。
```

---

## 4. 代码目录只看这些就够了

### 4.1 根目录

| 路径 | 作用 |
|------|------|
| `backend/` | Go 核心服务 |
| `frontend/` | React 前端 |
| `strategy-service/` | Python 策略和回测服务 |
| `proto/` | 接口契约，事实来源 |
| `mcp-server/` | MCP 工具服务 |
| `docs/` | 当前文档 |
| `docs/过时文档/` | 旧方案归档，主要继承其中仍有效的红线 |
| `docker-compose.yml` | 服务编排 |
| `Makefile` | 常用构建、测试、校验命令 |

### 4.2 后端重点

| 路径 | 你应该怎么理解 |
|------|----------------|
| `backend/internal/connect/` | Connect handler，对外 API 入口 |
| `backend/internal/service/` | 业务编排核心 |
| `backend/internal/repository/` | 数据访问层 |
| `backend/internal/regime/` | 市场状态 / Regime |
| `backend/internal/adapter/` | MT4/MT5 适配器 |
| `backend/internal/connection/` | MT4/MT5 连接管理 |

关键认知：**业务逻辑主要在 `service/`，不是在 handler。**

### 4.3 前端重点

| 路径 | 作用 |
|------|------|
| `frontend/src/pages/` | 页面级功能 |
| `frontend/src/client/` | Connect 客户端封装 |
| `frontend/src/gen/` | Proto 生成代码 |
| `frontend/src/hooks/` | 数据与实时逻辑 |
| `frontend/src/stores/` | Zustand 状态 |
| `frontend/src/i18n/` | 多语言 |

关键认知：**先看 `client/` 再看页面，不要从页面直接猜接口。**

### 4.4 Python 策略服务重点

| 路径 | 作用 |
|------|------|
| `strategy-service/app/routes/` | 策略、回测等路由 |
| `strategy-service/app/engine/` | 回测引擎核心 |
| `strategy-service/app/schemas.py` | 请求/响应模型 |
| `strategy-service/app/risk_sizing.py` | 仓位计算 |
| `strategy-service/app/memory.py` | 回测/策略记忆 |

关键认知：**这里负责策略和回测，不负责交易权威状态。**

---

## 5. 最重要的几条业务链路

### 5.1 账户与交易

```text
绑定 MT4/MT5 账户
  -> backend 保存和验证连接
  -> adapter / connection 接真实交易环境
  -> trading service / execution gateway 发单和接回报
  -> RiskEngine 做风控门禁
```

### 5.2 策略开发

```text
前端创建或编辑模板
  -> backend 管理模板
  -> strategy-service 校验或执行 Python
  -> 返回参数、信号或错误
```

### 5.3 回测

```text
前端发起回测
  -> backend 组织请求
  -> strategy-service/engine 执行回测
  -> 产出 metrics / trades / risk_assessment / equity_curve
```

### 5.4 实验

```text
用户提交参数空间
  -> StrategyExperimentWorker 展开候选
  -> 批量回测
  -> 评分排序
  -> 结合 Regime 形成候选建议
```

### 5.5 调度

```text
用户创建 schedule
  -> backend 保存配置
  -> runner 触发执行
  -> RiskEngine 放行后才能触达交易执行层
```

### 5.6 AI / MCP

```text
AI 生成候选或建议
  -> 保存为草稿或进入回测/实验
  -> MCP 通过 backend Connect 暴露受控工具
```

---

## 6. 当前最重要的系统约束

这是新成员最需要记住的部分。

### 6.1 接口与实时红线

- 新业务接口优先 `proto + ConnectRPC`。
- 不新增 REST 主业务面。
- 不新增 WebSocket。
- 不用轮询做实时主路径。
- 长任务必须走 `Job + SSE` 或 `Connect Stream`。

### 6.2 交易与风控红线

- 真实交易和调度启用最终都必须经过 `RiskEngine`。
- AI、策略实验、Regime、策略资产推荐都不能直接生成实盘交易指令。
- 首轮仍聚焦 MT4/MT5，不因为参考项目就扩到 Crypto / IBKR。

### 6.3 AI / Agent 红线

- LLM 只能生成候选、草稿、解释和建议。
- Agent 不能绕过 RiskEngine。
- Agent 不直接读数据库、账户密钥或底层交易适配器。
- 默认先开放只读和研究类能力，交易能力后置。

### 6.4 前端职责红线

- 前端不算策略评分。
- 前端不算风控结论。
- 前端不算 Regime 权威结论。
- 前端负责交互、展示、状态和工作流组织。

---

## 7. 你现在最该知道的几个子系统

### 7.1 RiskEngine

它是交易和调度的安全闸门。做任何和交易有关的改动，都要先想：**这个动作最终有没有经过 RiskEngine？**

### 7.2 Job + SSE

项目对长任务的统一模式就是：

```text
先拿 job_id
再订阅 SSE 或 stream 看进度和结果
```

这套模式适用于 AI 辩论、回测、实验和后续 Agent Job。

### 7.3 Market Regime

Regime 不是自动交易器，而是：

- 策略实验评分上下文。
- 策略适配提示。
- 调度健康提示。
- AI / Agent 的市场分析上下文。

### 7.4 Strategy-service Engine

`strategy-service/app/engine/` 是量化计算核心，已经有 market、portfolio、fill、cost、margin、metrics、runner、sandbox 等模块。回测需求优先看这里。

### 7.5 MCP Server

MCP server 只通过 ConnectRPC 调 backend，不直连数据库或交易适配器。这个边界非常重要，后面做 Agent 能力时不能破坏。

---

## 8. 新成员第一天怎么上手

30 分钟建立全局图之后，按下面顺序继续：

1. 看一次 `docker-compose.yml`，知道系统有哪些服务。
2. 看一次 `frontend/src/App.tsx`，知道页面地图。
3. 看一次 `backend/internal/transport/connect/register.go`，知道服务地图。
4. 看一次 `strategy-service/app/main.py` 和 `engine/runner.py`，知道 Python 服务的职责。
5. 做一次纵切：

```text
StrategyExperimentPage
  -> frontend client
  -> proto
  -> backend connect handler
  -> backend service / worker
  -> strategy-service backtest
  -> engine/runner
```

这条纵切走通后，基本就理解了 Ant 的跨层协作方式。

---

## 9. 第一批最适合接手的任务

新成员建议优先接这些：

| 任务类型 | 为什么适合 |
|----------|------------|
| 页面空状态 / CTA / 错误态优化 | 能快速熟悉前端结构和主流程 |
| 给现有接口补字段并展示 | 能练熟 `proto -> backend -> frontend` |
| 回测结果页增加解释字段 | 能熟悉 strategy-service 和 backend 协作 |
| 风控拒绝信息展示 | 能理解交易安全边界 |
| 实验页阶段展示优化 | 能理解 Job + SSE 模式 |

不建议第一任务就接：

- 重写调度器。
- 扩展新交易所实盘。
- 重构整个回测引擎。
- 改 auth / scope 主逻辑。

---

## 10. 未来技术路线正在往哪里走

当前项目最值得继续强化的方向是：

1. **Strategy IDE**：把代码编辑、参数识别、AI、回测、Regime、实验入口收成一页闭环。
2. **回测 + 实验 + Regime 一体化**：让候选评分、回测详情、调度前检查互相打通。
3. **风险解释产品化**：让用户和管理员都能理解“为什么被拒绝”。
4. **Agent / MCP 产品化**：先做只读和回测，再逐步扩到更强写能力。
5. **继续做深 MT4/MT5 外汇主线**：而不是急着追求多市场覆盖。

---

## 11. 你读完后应该已经能回答的问题

如果你已经能回答这些问题，就足够开始干活了：

1. AntTrader 的主用户是谁？
2. 为什么 Go 和 Python 分层？
3. 为什么坚持 ConnectRPC / Proto？
4. 为什么长任务必须 Job + SSE？
5. RiskEngine 在哪里起作用？
6. 实验和回测是什么关系？
7. Regime 为什么不是自动交易依据？
8. MCP 为什么不能直连数据库？
9. 改一个字段通常先改哪层？
10. 哪些事情当前明确不能做？

---

## 12. 最后只记一句

```text
AntTrader 的核心不是让 AI 直接交易，而是让用户在 AI 辅助下，更安全地开发、验证、优化并运行外汇量化策略。
```

只要后续设计和代码始终服务这句话，我们就基本不会跑偏。

---

## 13. 修订记录

| 日期 | 修订 |
|------|------|
| 2026-05-06 | 初版：从完整主手册压缩为 30 分钟速读版，保留产品定位、系统结构、核心链路、硬约束和上手动作。 |

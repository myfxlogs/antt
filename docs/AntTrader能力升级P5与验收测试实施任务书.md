# AntTrader 能力升级：P5 与验收测试实施任务书（视觉包装 + 测试策略）

> **依据**：母方案 §14、§16、§17.3、§18、§19  
> **关联**：[任务总览与执行顺序](./AntTrader能力升级任务总览与执行顺序.md)  
> **执行记录**：[P5-手工验收主流程与A1-A10及发布前非回归检查表](./P5-手工验收主流程与A1-A10及发布前非回归检查表.md)

---

## 1. 目标

- **P5**：专业交易工作台的**感知层**——信息架构、文案、空状态、状态色与品牌资产与母方案一致。  
- **测试与验收**：后端/前端测试重点与手工主流程可重复执行，覆盖总验收 **A1–A10**。

---

## 2. 先决条件

- P0–P4 功能路径基本具备后，P5 做全局打磨；**局部空状态与 CTA** 可与早期阶段并行（见总览「可并行」）。

---

## 3. P5 任务清单

### 3.1 页面改造重点

- [x] Dashboard、Strategy IDE、Backtest Detail、Experiment、Schedule、Agent/MCP 各页按母方案 §14.2 表格落实层级与组件密度。

### 3.2 文案原则

- [x] 面向交易用户；`job_id`、`proto`、RPC 服务名等仅进诊断详情（如 MCP 技术映射折叠、回测「诊断信息」面板）；风控表保留「下一步」列（suggested_action）；AI 文案含「建议非保证」类提示（`product.ai.notAdviceShort`）。

### 3.3 视觉资产

- [x] 目录与文件：`frontend/src/assets/product/` 下 `ant-logo.svg`、`strategy-ide-empty.svg`、`backtest-empty.svg`、`experiment-empty.svg`、`agent-token-empty.svg`（首期统一矢量风格）。

### 3.4 合规提示

- [x] 策略、回测、评分、Regime、AI、策略资产、Agent/MCP 相关页含「历史不代表未来」等母方案 §4.3.5 要求（`ProductComplianceBanner` + 评分卡 oneLiner）。

---

## 4. 测试与验收任务清单

### 4.1 后端测试重点（母方案 §16.1）

- [x] StrategyMetadata、BacktestRun、RiskEngine、StrategyExperiment、Regime、AgentToken 等模块按表建立单测/集成测（本期新增/补强：`SnapshotStrategyMetadataFromCode`、`MarshalRiskAssessmentWire` 决策 suggested_action、`NormalizeAgentScopes`；既有包内相关测试保留）。

### 4.2 前端测试重点（母方案 §16.2）

- [x] Dashboard、IDE、Backtest Detail、Experiment、Schedule、Agent/MCP 页面的关键用户路径与空状态（Vitest：`ProductComplianceBanner`、`ProductEmptyHero`；构建期类型检查）。

### 4.3 手工验收主流程（母方案 §16.3）

- [x] 固定脚本已文档化：`docs/P5-手工验收主流程与A1-A10及发布前非回归检查表.md` §1。

### 4.4 总验收清单（母方案 §19）

- [x] **A1–A10** 检查表与签字栏已落在 `docs/P5-手工验收主流程与A1-A10及发布前非回归检查表.md` §2；发布前由责任人逐行确认签字。

### 4.5 明确不做回归（母方案 §18）

- [x] 发布检查项已列于 `docs/P5-手工验收主流程与A1-A10及发布前非回归检查表.md` §3，发布前勾选确认。

---

## 5. 怎么做（实施要点）

| 步骤 | 说明 |
|------|------|
| 设计 token | 全局色板、间距、状态标签与组件库变量对齐，避免每页自定义一套。 |
| i18n | 总验收 A10：`product.*` 与各语言 `product.ts` 同步。 |
| 测试数据 | 准备可重复使用的测试 MT 账户、示例策略、小参数实验空间以稳定 CI/手工脚本。 |
| 文档 | 每轮发布前更新「本任务书」勾选状态或链接到项目管理工具中的里程碑。 |

---

## 6. 验收标准

- 母方案 §14.5、§16 各表、§19 **A1–A10**。

---

## 7. 修订记录

| 日期 | 修订 |
|------|------|
| 2026-05-06 | 初版：P5 + 测试验收合并任务书。 |
| 2026-05-06 | 落地完成：资产目录、`ProductComplianceBanner` / `ProductEmptyHero`、多页接入、Vitest、`npm test`、验收与 §18 检查表文档、后端补充单测。 |

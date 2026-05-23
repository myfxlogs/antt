# 量化研究落地实施方案（系列文档）

> 上游设计：`docs/策略AI体制上下文优化方案/量化研究体系设计方案.md`
>
> 本目录把"研究体系"拆成可执行的工程交付物。每篇文档都有**输入 / 输出 / 文件清单 / 接口契约 / 验收标准**，可被独立排期与 PR 化。

## 阅读路径

| 序号 | 文档 | 主题 |
|------|------|------|
| 01 | `01-总体架构与里程碑.md` | 全局架构、模块边界、里程碑 |
| 02 | `02-MT数据拉取与数据层.md` | 复用 MT 账号+商品选择，构建 L0–L4 |
| 03 | `03-因子与信号引擎.md` | 因子计算 + 单因子检验 |
| 04 | `04-多因子组合与模型.md` | 线性合成、ML 模型、训练协议 |
| 05 | `05-回测稳健性与治理.md` | 稳健性套件、治理状态机、Paper Trading、risk_officer 审批 |
| 06 | `06-注册中心与ConnectRPC契约.md` | Factor/Signal/Model/Report Registry + proto |
| 07 | `07-前端研究工作台与策略生成对接.md` | ⚠️ **DEPRECATED**：被 09 取代，仅作历史参考 |
| 08 | `08-MVP里程碑与验收清单.md` | **M1–M14 核心总表 + M15–M27 专业加强路线** + 全局 DoD |
| 09 | `09-前端专业化重设计方案.md` | **研究 IDE** 级前端 + 治理面板 + Universe 视图 + JupyterLab 治理 |
| 10 | `10-专业化加强与优化建议.md` | 50 项加强项白皮书（里程碑章节已迁至 08）|
| 12 | `12-成熟案例对照与系统加强.md` | 对标 QuantConnect/WorldQuant/Numerai/MLflow/Feast/dbt 等的案例依据与详细论证 |

## 变更索引（v2 / 2026-05-09）

| 文档 | v2 关键变更 |
|------|-------------|
| README | 新增变更索引；07 标注 DEPRECATED；08 升级为 M1–M14 总表 |
| 01 | 架构图补 FeatureStore + LineageGraph + ExperimentTracker；里程碑指针指向 08 |
| 02 | `DatasetRequest` 增加 `dataset_kind=SINGLE\|PANEL\|UNIVERSE`、`hypothesis_id`、`cost_profile`；新增 Universe 注册、MT 探测限频、数据失效策略、跨标的统一时钟 |
| 03 | 区分 `time_series` 与 `cross_sectional` 因子；门槛吸收 PSR / Haircut SR；强制 `hypothesis_id` |
| 04 | 引入 Triple-Barrier、Meta-Labeling、CPCV、Frac-Diff；具体化 BacktestRunService 研究模式契约 |
| 05 | 稳健性套件吸收 P0（CPCV/PBO/PSR/Bootstrap CI/Frac-Diff/Triple-Barrier）；加上线前置 Paper Trading + risk_officer 审批门 |
| 06 | 增加 `ResearchUniverseService` 与 `ResearchFeatureSetService`；RBAC 矩阵；研究模式回测字段 |
| 07 | 顶部加 DEPRECATED 横幅 |
| 08 | 重写为 M1–M14 总表；P0 项前置；新增 Reproducibility Bundle / Capacity Cap / Paper Trading / 风险官审批 验收 |
| 09 | 增加 Governance Dashboard 指标、JupyterLab 治理、UniversePanel、可观测性、数据漂移告警视图 |
| 10 | 删除"里程碑节"（已并入 08）；保留 50 项白皮书与优先级矩阵 |

## 变更索引（v2.1 / 2026-05-09 后续审视）

| 文档 | v2.1 修订 |
|------|-----------|
| 02 | `hypothesis_id` 一致化：dataset 构建可选，下游研究任务必填 |
| 04 | `ResearchModelService` 补 Promote/Rollback/Shadow/Compare；验收纳入 CPCV p50 / PSR / PBO / Bundle 四件套 |
| 05 | 状态机扩展为 `paper_pending` / `production_approved`，与 §4.5 上线闸闭合 |
| 06 | 后端服务结构清单补全 15 service / 12 transport handler |
| 09 | `client/research.ts` 注释改为 12；i18n 文件清单扩展到 11 个 |
| 12 | 新增：成熟案例对照、ResearchProject、Reproducibility Bundle 规范、Alpha Pool / 正交化、Genome、License、Quota、Pipeline、DSL、Templates、M15–M27 |

## 变更索引（v2.2 / 2026-05-09 审查后加强建议固化）

| 文档 | v2.2 修订 |
|------|-----------|
| 08 | 将 M15–M27 专业加强路线并入主实施入口，补齐 P0/P1/P2、工程落点、DoD 与实施顺序 |
| 10 | 明确本篇只做白皮书与索引，实施编排统一见 08 |
| 12 | 保留"审查后加强建议落地清单"与成熟案例论证，但不再作为唯一阅读入口 |

## 全局硬约束（与项目规则对齐）

- 计算全部在 `backend` / `strategy-service`，前端只展示与编排
- 浏览器到后端**全部** ConnectRPC，禁止新增业务 REST
- 单文件 ≤ 800 行，包含自动生成代码（**MD 文档不受此限制**）
- 数据来源：**仅复用现有 MT4/MT5 通道**，用户必须先选**交易账号**与**交易商品**才能拉取
- 研究产物只有 `status=approved` 才能被策略生成器引用

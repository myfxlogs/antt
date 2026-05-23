# 08 MVP 里程碑与验收清单（M1–M14 总表）

> **版本**: v2 (2026-05-09)
> **变更摘要**: 重写为 M1–M14 总表；P0 加强项（CPCV / PBO / PSR / Bootstrap CI / Triple-Barrier / Frac-Diff / Feature Store / Lineage / RBAC / Audit hash chain）前置进 M3–M8；M10–M14 吸收 10 篇白皮书的剩余加强项；新增 Reproducibility Bundle、Capacity Cap、Paper Trading、风险官审批 验收。
>
> 每个里程碑都是一个独立可交付的 PR 单元，对应 01–06、09 文档中的模块。**所有里程碑都必须满足 §结尾的全局 DoD**。

## 总表

| M | 名称 | 主交付 | 文档锚点 | 优先级 |
|---|------|--------|---------|--------|
| M1 | 数据通道与账号选择闭环 | DatasetBuilder + Frontend AccountSymbolPicker | 02 §3 / 09 §4.1 | P0 |
| M2 | 数据层 L1–L4 + PIT + 数据质量 | strategy-service `data/*` | 02 §5–§6 | P0 |
| M3 | 因子注册中心 + 5 TS + 2 XS 内置因子 + Hypothesis | 03 §2 / 05 §3.1 | P0 |
| M4 | 单因子检验器（含 PSR / Haircut SR / Bootstrap CI） | 03 §3 | P0 |
| M5 | 多因子线性组合 + Triple-Barrier + Frac-Diff | 04 §2 / §2.5 / §2.6 | P0 |
| M6 | ML 模型路径（GBDT + CPCV + Embargo） | 04 §3 | P0 |
| M7 | 稳健性套件全集（CPCV / PBO / 压力 / 蒙特卡罗） | 05 §2 | P0 |
| M8 | 注册中心审核流 + Audit hash chain + RBAC | 05 §4 / §4.6 / 06 §6 | P0 |
| M9 | 策略生成器对接（ContextAssembler） | 06 §5 | P0 |
| M10 | Feature Store + Lineage + Drift 监控 | 10 §三 / §四 #20 | P0 |
| M11 | 数据深度（Tick / Panel / Universe / 宏观 / SLA） | 02 v2 / 10 §二 | P1 |
| M12 | 组合 + 执行仿真 + 风险归因 + 容量分析 | 04 §3.5–§3.6 / 10 §五–§六 | P1 |
| M13 | Paper Trading + 风险官审批 + AUM Cap | 05 §4.5 / 10 §十–§十一 | P0 |
| M14 | AI 助手 + JupyterLab 治理 + 协作 | 09 §7.5 / 10 §七–§八 | P1 |

## M1 数据通道与账号选择闭环

**交付**
- proto: `research_dataset.proto`、`research_universe.proto`
- backend: `research/service/dataset_builder.go`、`universe_service.go`、`repository/research_dataset_repo.go`、`transport/connect/research_dataset_service.go`、`research_universe_service.go`
- frontend: `modules/research/workspaces/DatasetView/`、`AccountSymbolPicker`、`UniversePanel`
- DB: `research_dataset`、`research_universe` 表迁移

**DoD**
- 选账号 + 商品后能构建数据集，未选则 disabled + 400
- SINGLE / PANEL / UNIVERSE 三种 `dataset_kind` 均可用；同输入两次构建得到相同 `sha256`
- MT 探测限频生效；`singleflight` 拉取去重生效
- 上游修正事件能触发 `Invalidate`，引用者 audit 表中有记录
- 复用 `KlineService.GetKlines`（grep 验证未新增直连 MT 客户端代码）
- `make verify` + `npm run build` + `make check-lines` 通过
- 容器重启后接口可用，健康检查 OK

## M2 L1–L4 数据管线 + PIT

**交付**
- strategy-service: `research/data/{loader,clean,features,labels,pit}.py`
- 单元测试：PIT、特征派生、标签构造

**DoD**
- `pytest strategy-service/tests/research/test_pit.py` 通过
- 在 EURUSD H1 1 年数据上 ≤ 5 秒输出 L4 数据帧
- 无未来字段渗漏

## M3 因子注册中心 + Hypothesis + 5 TS + 2 XS 内置因子

**交付**
- proto: `research_factor.proto`、`research_hypothesis.proto`
- backend: `factor_registry.go`、`hypothesis_service.go`、`research_factor_service.go`、`research_hypothesis_service.go`
- strategy-service: `research/factors/{base,price_volume,technical,cross_sectional}.py`
- TS 内置因子：`mom_20`、`rev_5`、`vol_20`、`atr_pct_14`、`rsi_dev_14`
- XS 内置因子：`xs_mom_20`、`xs_vol_20`

**DoD**
- ListFactors 能返回 7 个 `status=draft` 因子并正确区分 `kind = TIME_SERIES | CROSS_SECTION`
- 创建 hypothesis 必须传 `economic_rationale`（长度 ≥ 30），后端拒绝空值
- 任务 RPC 未携 `hypothesis_id` 返回 400
- 每个因子单测覆盖 NaN/inf/空序列、XS 跨标的 PIT 断言
- 文件单文件 ≤ 400 行

## M4 单因子检验器（含 PSR / Haircut / Bootstrap CI）

**交付**
- strategy-service: `research/eval/single_factor.py`、`eval/psr.py`、`eval/bootstrap.py`、`eval/multitest.py`
- backend: 任务编排（StreamFactorTestEvents）
- frontend: `FactorEditor` + `FactorReportCard`

**DoD**
- 5 TS + 2 XS 因子在 EURUSD H1 一年数据上跑通，输出统一 metrics JSON
- 报告包含 PSR / Haircut SR / Bootstrap 95% CI / Holm + BH 调整 p 值
- 任务 ≤ 30 秒，多项门槛可由 system_config 调整
- `failed` 仍会计入 hypothesis trial counter

## M5 多因子线性组合 + Triple-Barrier + Frac-Diff

**交付**
- strategy-service: `research/combine/linear.py`、`data/labels.py::triple_barrier`、`data/features.py::frac_diff`
- backend: `research_signal_service.go`

**DoD**
- 等权 / IC / IR / RP 四种权重方案
- 在 3 因子组合上 OOS Sharpe ≥ 1.0
- triple_barrier 与固定期标签可切换；frac_diff 默认扫描选 d
- 报告输出 weights_history + VIF + Bootstrap CI
- PIT 与泄漏检测 100% 通过

## M6 ML 模型路径（GBDT + CPCV + Embargo）

**交付**
- strategy-service: `research/combine/ml_gbdt.py`、`combine/meta_label.py`、`eval/cpcv.py`、`eval/pbo.py`
- proto + backend: `research_model.proto`、`model_registry.go`、训练任务编排
- frontend: `ModelTrainingMonitor`

**DoD**
- CPCV（N=10, k=2）默认训练路径；Walk-Forward 仅参考
- Purged K-Fold + Embargo + Triple-Barrier `t_event` 联动生效（单测构造泄漏样本断言报错）
- PBO 计算输出在 `research_model.artifact.training`
- 模型权重落盘可复加载；`image_digest` + `git_commit` + `train_snapshot_hash` 三者入库

## M7 稳健性套件全集（CPCV / PBO / PSR / Stress / MonteCarlo）

**交付**
- strategy-service: `eval/robustness.py`、`eval/stress.py`（场景库 yaml）、`eval/montecarlo.py`
- proto + backend: `research_robustness.proto`
- frontend: `RobustnessReportCard` + `StressScenarioPanel`

**DoD**
- 13 个稳健性维度（见 05 §2.1 v2 表）全部跑通，输出统一报告 JSON
- Deflated Sharpe / Haircut SR 使用真实试验次数 N
- 压力场景库默认含 5 个历史事件；蒙特卡罗 10k 路径默认启用
- `warned` 状态前端正确展示；`failed` 拒绝 promote

## M8 注册中心审核流 + Audit hash chain + RBAC

**交付**
- 状态机：`draft → tested → reviewed → approved → paper_pending → production_approved`，任一可降级到 `reviewed` 或 `deprecated`
- backend: `Approve/Promote/Deprecate` RPC + 权限 `research.approve`、`audit_log.go`（hash chain）
- DB: `research_audit_log` 表
- frontend: 审核员面板 + Audit Trail 查看器

**DoD**
- RBAC 矩阵（见 05 §4.6 / 06 §6.1）在中间件中生效；非对应角色调用返回 `permission_denied`
- 同产物上 `reviewer` 与 `production_approver` 为同人被后端拒绝
- 状态变更写 `research_audit_log`，`curr_hash = sha256(prev_hash + payload)` 可被外部验证

## M9 策略生成器对接

**交付**
- proto: `strategy_ai_context.proto`
- backend: `context_assembler.go` 注入 `available_factors/signals/models`
- frontend: 策略生成器入口添加账号 + 商品选择 + 引用研究产物双向跳转

**DoD**
- 生成器只能引用 `status=approved` 的产物 ID，未授权 ID 直接拒绝
- 生成的策略 DSL 通过既有机器校验（白名单 + sizing + exit + risk_controls）
- 端到端：自然语言 → 上下文注入 → AI 生成 → 校验通过 → 落入回测
- 前端能点击生成策略中的 `factor_id/signal_id/model_id` 跳到 Catalog 详情

## M10 Feature Store + Lineage + Drift 监控

**交付**
- strategy-service: `research/store/feature_store.py`（Parquet 物化）、`monitoring/drift.py`（PSI/KS/IC 漂移）
- backend: `lineage_service.go` + `experiment_tracker.go`
- proto: `research_lineage.proto`
- DB: `research_lineage` 与 `research_experiment_run` 表
- frontend: `LineageDAG`、`DriftDashboard`

**DoD**
- 物化后的特征不需重复计算；M4 报告耗时下降 ≥ 50%
- raw→feature→factor→signal→model→strategy 五级血缘可查询
- 漂移指标（PSI/KS/IC）作为夜间 CI 指标，超阈分告警并状态降级
- 实验追踪记录的 hyperparams / metrics / data_hash / image_digest 全部可检

## M11 数据深度（Tick / Panel / Universe 增强 / 宏观 / SLA）

**交付**
- proto: `ResearchDatasetService.ExportTicks(stream)` 增强
- backend: tick_archive（Parquet）接入；MacroEvent 列【复用现有 EconomicData proto】
- strategy-service: 面板 data loader 性能优化；data/quality.py
- frontend: `DatasetView` 增加数据质量面板

**DoD**
- Tick 拉取与 Parquet 存储路径贯通；ExportTicks 在 1 日 EURUSD tick 上返回流式 ≤ 30s
- PANEL 30 symbols H1 1 年 构建 ≤ 15s
- 宏观事件与价格序列对齐，能作为特征进入 ML
- data_quality 报警阈值生效

## M12 组合 + 执行仿真 + 风险归因 + 容量分析

**交付**
- strategy-service: `combine/portfolio.py`（HRP/RP/MV-shrinkage）、`eval/execution_sim.py`（Almgren-Chriss）、`eval/attribution.py`、`eval/capacity.py`
- backend: 资金占用 vs `aum_cap` 指标接入现有 RiskEngine
- frontend: `PortfolioWeightsView`、`CapacityCurve`

**DoD**
- HRP 为默认组合方法；在 PANEL 5 symbols 上与等权对比 Sharpe 有提升
- 执行仿真上 Almgren-Chriss 与常数滑点均可选
- 风格归因输出 Carry / Momentum / Volatility / Trend 等 5 项暴露
- 容量曲线使用 1k/10k/100k 资金量输出绩效衰减

## M13 Paper Trading + 风险官审批 + AUM Cap

**交付**
- proto: `research_paper_trading.proto`
- backend: `paper_trading_bridge.go`（接入现有 ExecutionGateway 的 paper 模式）、`research_paper_trading_service.go`
- DB: `research_paper_trading` 表、`production_approval` 表
- frontend: `/research/paper-trading` 页面

**DoD**
- approved 产物必须跑 N=30 天 paper trading 才能申请 production approval
- Paper Sharpe vs CPCV p50 偏差 ≤ 30% 才能上线
- `risk_officer` 审批 RPC 可用；与 `reviewer` 不可同人被拒绝
- AUM cap 生效：超过 80% 告警；超过 100% 拒绝下单
- 上线后的回滚预案生效：连续 N 日实盘 Sharpe < 0 状态自动降级

## M14 AI 助手 + JupyterLab 治理 + 协作

**交付**
- backend: `AIService` 增加研究助手端点（受控：仅推荐已注册产物）、报告摘要、LLM 代码审查钩子
- ops: JupyterHub 单 Pod；`SubmitFromNotebook` RPC
- frontend: `/research/notebook` + 报告评论 / @提及 / 状态流转通知

**DoD**
- AI 仅推荐 approved 产物的组合；RAG 检索覆盖所有 catalog 文档
- LLM 代码审查与 `pit_check` / `leak_check` 重复验证一致
- Notebook 提交路径不能绕过 RBAC；未通过的静态分析被拒绝
- 审核评论与其他状态变更写入 audit_log

---

## M15–M27 专业加强路线（主实施入口）

M1–M14 是核心可交付闭环；M15–M27 是审查后固化的专业加强路线，直接在本文排期与验收，`12-成熟案例对照与系统加强.md` 仅作为案例对照和设计依据。

| M | 优先级 | 名称 | 工程落点 | DoD |
|---|--------|------|----------|-----|
| M15 | P1 | ResearchProject / Workspace | `proto/research_project.proto`；项目成员、默认 universe、quota | 研究产物可按 project 隔离；项目级 RBAC 与资源配额生效 |
| M16 | P0 | Reproducibility Bundle 标准化 | `research_reproducibility_bundle` 表；`ReproducibilityService.Pack/Get/Verify/Replay` | 任一因子/模型/报告可通过 `bundle_id` 复验；`Verify` 能校验 `dataset_sha256/git_commit/image_digest/params/seed` |
| M17 | P0 | Alpha Pool + 因子正交化 | `ResearchFactorService.Orthogonalize`；`combine/orthogonalize.py`；冗余检测 CI | 新 approved 因子必须输出与 Alpha Pool 的相关矩阵、残差因子或拒绝理由 |
| M18 | P1 | Strategy Genome 与去重 | `genome_service.go`；`eval/genome.py` | 发布前对已有策略池做相似度搜索，过相似策略进入审核员复议 |
| M19 | P1 | Data License 传播与商用闸 | `data_source.license_tier`；dataset/factor/model/strategy 传播字段 | `research_only` 或 `commercial=false` 产物不能进入 `production_approved` |
| M20 | P1 | Notebook → Factor 自动化路径 | Notebook 静态分析；用户因子沙箱；`SubmitFromNotebook` 扩展 | Notebook 代码不能绕过 PIT/leak/RBAC；通过后只进入 draft，不直接 approve |
| M21 | P1 | FactSheet 报告 Schema | `research_report` schema；PDF/Markdown 渲染器 | single_factor/model/robustness/portfolio 报告均能导出标准 JSON + PDF/Markdown |
| M22 | P2 | Workflow Templates | `research_template` 表；`CreateFromTemplate` RPC | 至少 5 个内置模板可一键创建 hypothesis + dataset spec + metrics 默认值 |
| M23 | P1 | Research DAG / Pipeline | `research_pipeline` / `research_pipeline_run`；pipeline service | 数据集→因子→模型→稳健性→报告可编排、断点恢复、步骤产物自动注入 |
| M24 | P2 | 因子 DSL | `strategy-service/app/research/factors/dsl.py` | 简单表达式因子可静态 PIT/leak 检查并编译执行 |
| M25 | P2 | HPO（受控）+ 试验计数联动 | `combine/hpo.py`；Optuna TPE；trial counter | HPO 次数计入 hypothesis trial counter，自动收紧 PSR / Haircut |
| M26 | P2 | Streaming Backtest（事件驱动） | `eval/event_replay.py`；事件回放执行仿真 | tick/event-driven 策略可通过事件流回放，不影响批处理 BacktestRun |
| M27 | P0 | Model Monitoring 标准化提前设计 | `monitoring/drift.py`；GovernanceDashboard `ModelHealthCard` | 至少覆盖特征漂移、预测分布漂移、实盘 vs 回测偏离三层指标 |

推荐实施顺序：

1. **M16 → M17**：先解决可复现与因子边际信息，防止研究系统退化为调参平台。
2. **M15 → M19**：再做项目协作、配额与数据许可，补齐团队化与商用合规边界。
3. **M27 → M21 → M23**：随后补上线后监控、标准报告与研究流水线。
4. **M22/M24/M26**：最后按团队效率需求引入模板、DSL 与事件驱动回测。

---

## 全局 Definition of Done（每个里程碑都需满足）

- [ ] 单文件 ≤ 800 行（生成代码也算，MD 文档不受限）；`scripts/check-file-lines.py` 通过
- [ ] 浏览器到后端**全部** ConnectRPC，无新增业务 REST
- [ ] 计算全部在后端 / strategy-service
- [ ] `make verify`、`go test ./...`、`pytest`、`npm run build`、`npm run lint`、`make check-lines` 通过
- [ ] `git diff --check` 无空白错误
- [ ] Docker Compose 重建并启动 `backend` / `frontend` / `strategy-service`，三者 healthy
- [ ] `/health` 与首页可访问
- [ ] 数据库变更带迁移脚本与回滚说明
- [ ] **Reproducibility Bundle**：任何产物/报告携带 `dataset_sha256` + `git_commit` + `image_digest` 三件套
- [ ] **审计足迹**：产物状态变更写入 `research_audit_log`，hash chain 可验证
- [ ] **可观测性**：任务带 OpenTelemetry trace；失败任务可一键复跑
- [ ] 文档同步：在 `docs/量化研究落地/` 内更新对应章节 + README 变更索引

## 风险与降级

- **MT 拉取压力大** → 严格 DB-first，研究侧批量拉取限频；必要时引入"夜间预取"任务
- **Python 训练耗时** → 任务异步化，前端 stream 推进度；超阈值自动降级 hyperparams 网格
- **过拟合反扑** → 治理护栏（PIT、Embargo、DSR）作为不可绕过的 CI 门
- **数据漂移** → 数据快照 hash + 复现实验 CI；偏离自动降级状态

## 参考与上游

- 数据来源与账号/商品选择契约：`02-MT数据拉取与数据层.md`
- 因子/信号引擎：`03-因子与信号引擎.md`
- 多因子与模型：`04-多因子组合与模型.md`
- 稳健性与治理：`05-回测稳健性与治理.md`
- proto / 服务边界：`06-注册中心与ConnectRPC契约.md`
- 前端工作台：`09-前端专业化重设计方案.md`（`07` 仅作历史参考）
- 总体架构：`01-总体架构与里程碑.md`
- 上游设计：`docs/策略AI体制上下文优化方案/量化研究体系设计方案.md`
- 策略骨架：`docs/策略AI体制上下文优化方案/量化策略必备基础数据与指标清单.md`

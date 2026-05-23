# 辩论 V2 并发 Job 配额（环境变量）

> **定位**：落实 **`docs/未完成/项目用户体验与工程化落地计划.md`** **WP4.4** 的一小步：在单进程 `debateV2JobHub` 上限制**每用户**同时处于 **`queued` 或 `running`** 的辩论异步 Job 总数（**advance** 与 **chat** 两个 hub **合并计数**），避免异常客户端堆积 LLM 任务。

## 行为

- 在 **`StartDebateV2AdvanceJob`**、**`StartDebateV2RejectCodeJob`**、**`PrepareDebateV2ChatJob`** 创建新 Job **之前**计数；超过上限则 Connect 返回 **`ResourceExhausted`**，文案为 **`too many concurrent debate jobs; wait for one to finish`**。
- 终态 **`completed` / `failed`** 的 Job 在 hub 内仍会保留至现有 **`scheduleRemove`** 延迟清理逻辑；计数仅含 **`queued` + `running`**，故完成后槽位会释放。

## 环境变量

| 变量 | 说明 |
|------|------|
| **`DEBATE_V2_MAX_CONCURRENT_JOBS_PER_USER`** | 正整数，默认 **`6`**，硬上限 **`64`**。非法或未解析的值回退默认。 |

## 与多副本

与 **`docs/进行中/辩论与代码生成异步任务设计.md`** §5 一致：Job hub 为**进程内**结构；本配额**不跨副本**聚合。多副本部署须单副本辩论模块或后续共享总线方案。

## 修订

| 日期 | 说明 |
|------|------|
| 2026-05-06 | 初版：计数规则、RPC 与 env。 |

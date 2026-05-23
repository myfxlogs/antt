# 用户代码独立 Worker 方案 PoC（WP4.3）

> **定位**：为 **专项 §4.3** 与 **WP4.3** 提供**可评审的最小 PoC 叙述**——在不大改主链路的前提下，明确「主策略服务进程」与「执行用户 `run(context)` 的 worker」分离方向；**实施以专项评审后再改代码为准**。

## 1. 现状（单容器内隔离）

- **`strategy-service`** 在容器内用 **`iptables`** 做出站约束，并以 **`gosu`** 降权运行用户策略进程（见 **`docs/进行中/ops/strategy-service容器权限说明.md`**）。  
- 该模型可缓解「用户代码直连内网服务」类风险，但 **Python 解释器仍与主服务共进程树/共镜像** 时，**内存与 CPU 耗尽类故障**仍可能波及同容器内其他任务。

## 2. PoC 目标形态（推荐）

1. **独立 worker 容器**（或 Compose `profile: user-code-worker`）：仅接收「已编译的策略包 / 受限 API」与单次任务描述，**不挂载** backend 数据库凭据与交易适配器密钥。  
2. **主 strategy-service**：负责编排、队列、结果回传；通过 **gRPC 或内部 HTTP**（TLS + mTLS 可选）向 worker 下发「沙箱任务」。  
3. **资源**：worker 设置 **`memory`/`cpus`/`pids` limit** 与 **只读根文件系统**（按需 `tmpfs`）；与 **WP4.4** 配额（并发、时长）在编排层双重约束。

## 3. Compose 占位（已写入仓库）

- **`docker-compose.yml`** 服务 **`strategy-usercode-worker`**：`profiles: [user-code-worker]`，镜像与 **`strategy-service`** 同源，**`command: ["sleep","infinity"]`** 仅占位（entrypoint 仍会执行 iptables 后降权）。  
- 本地显式启动示例：`docker compose --profile user-code-worker up -d strategy-usercode-worker`  
- 默认 **`docker compose up`** **不会**构建或运行该服务。

## 4. 非目标（本 PoC 文档不承诺）

- 不在本文档周期内完成 **Kubernetes Job**、**Firecracker** 等更强隔离。  
- 不改变对外 **Connect / SSE** 主路径形态（见 **`docs/接口与数据流架构约定.md`**）。

## 5. 修订

| 日期 | 说明 |
|------|------|
| 2026-05-06 | 初版：PoC 边界与 Compose profile 建议。 |

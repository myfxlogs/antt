# strategy-service 容器权限说明（WP1.3）

## 1. 背景

策略服务在用户代码执行路径上需要**出站网络隔离**（防止策略进程直连 backend / MT 网关等）。当前实现为容器启动脚本 **`strategy-service/docker-entrypoint.sh`** 在 **`gosu` 降权到 uid 10001 之前**，以 root 执行 **`iptables`** 规则（默认 `OUTPUT DROP`，放行 lo、已建立连接、DNS，并显式拒绝若干 TCP 端口）。

## 2. 为何需要 `cap_add: NET_ADMIN`

在 Linux 上修改 `iptables`/`nft` 等内核 netfilter 规则通常需要 **`CAP_NET_ADMIN`**。Compose 中为 **`strategy-service`** 声明 **`cap_add: [NET_ADMIN]`**，以便 entrypoint 能在**本容器网络命名空间**内下发规则。

## 3. 已移除：`privileged: true`

整容器 **`privileged`** 会放开几乎所有内核能力，面过大。在仅依赖「本容器 netns + iptables」的前提下，**保留 `NET_ADMIN` 即可满足 entrypoint 需求**，故默认 Compose **不再**开启 `privileged`。

若在你方内核 / 存储驱动组合下 iptables 报错，请优先排查：

- 宿主机是否禁止容器内 netfilter；
- 是否需改用 **`nft`** 或 **侧车 / 独立网络策略**（独立 worker 方案见专项 §4.3 与落地计划 WP1.3）。

## 4. `security_opt: label=disable`

用于部分宿主机 **SELinux** 与卷挂载冲突时的权宜；会削弱 MAC 隔离。生产环境应评估是否可改为更窄策略或仅在 profile 中启用。

## 5. 修订

| 日期 | 说明 |
|------|------|
| 2026-05-05 | 初版：记录 iptables / NET_ADMIN；默认 compose 去掉 `privileged`。 |

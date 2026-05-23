# 运维部署手册

## 1. 当前入口

本手册是当前运维部署入口。容器操作以 `docs/进行中/ops/container-restart-checklist.md` 为准。  
**功能开关（WP1.6）**：前后端能力键与验收自检见 **[功能开关与前后端对齐.md](./功能开关与前后端对齐.md)**。

## 2. 服务组成

Docker Compose 编排主要服务：

- `frontend`
- `backend`
- `strategy-service`（出站隔离与能力说明见 **[strategy-service容器权限说明.md](./strategy-service容器权限说明.md)**）
- `postgres`
- `redis`

## 3. 常用操作

```bash
docker compose ps
docker compose logs --tail=200 backend
docker compose logs --tail=200 frontend
docker compose up -d --build backend frontend
```

## 4. 健康检查

```bash
curl -fsS http://localhost:8012/health
curl -fsS http://localhost:8012/
```

## 5. 注意事项

- 不通过删除数据库卷解决业务问题。
- 不在未验证编译和测试前重启生产容器。
- 业务接口变更必须通过 ConnectRPC 契约和生成代码同步完成。

### 5.1 本地 `http://localhost:8012` 上 Connect 报 **HTTP 502**（`antrader_ui_mode=production`）

`8012` 映射的是 **frontend** 容器内 Nginx，Connect 请求被反代到 **`backend:8080`**。若后端进程未监听（常见：数据库连不上），Nginx 会返回 **502**。

1. **看后端日志**：`docker compose logs --tail=80 backend`  
   - 若出现 **`password authentication failed for user "antuser"`**：说明 **`DB_PASSWORD` 与 Postgres 数据卷里已落库的口令不一致**（外部卷 `anttrader_postgres_data` 只在**首次**初始化时写入 `POSTGRES_PASSWORD`，之后改 `.env` 不会自动改库内密码）。
2. **开发机可丢数据时**（与 §7「卷与口令」一致）：  
   `docker compose down` → `docker volume rm anttrader_postgres_data` → `docker compose up -d`（会按当前 `.env` 重新初始化 Postgres）。  
3. **需保留数据时**：用当前仍能通过本机 `psql` 登录的口令，在库内执行 `ALTER USER antuser WITH PASSWORD '…';`，使与 compose 中 **`DB_PASSWORD`** / **`POSTGRES_PASSWORD`** 一致。  
4. 编排上 **`frontend` 依赖 `backend` 的 `service_healthy`**：后端 `/health` 就绪后再起前端，可减少「后端尚未监听却已开始打 API」的短暂 502；若后端因口令问题永远无法 healthy，应先修复 **1–3**。

## 6. 生产部署（`43.255.29.23` + Cloudflare 隧道）

对外 **浏览器入口** 为 Cloudflare 隧道域名 **`https://trader.myfxlogs.org`**（HTTPS）。前端构建时若把 API 写成 **`http://`** 会在 HTTPS 页触发 **Mixed Content** 被拦截，须通过 `VITE_API_URL` / `VITE_STREAM_URL` 写入与隧道一致的 **`https://trader.myfxlogs.org`**（无尾部斜杠）。

### 6.1 SSH 登录（运维，连源站）

| 项 | 值 |
|----|-----|
| 地址 | `43.255.29.23` |
| 端口 | **`33953`**（非 22） |
| 用户 | `root` |

**本机密钥**建议放在仓库根目录 **`./ssh/id_ed25519`**（目录 **`ssh/`** 已在 **`.gitignore`** 中忽略，**禁止**把私钥提交进 Git）。若使用 `~/.ssh/config` 别名（示例：`Host ant` → `HostName 43.255.29.23`、`Port 33953`、`User root`、`IdentityFile …`），登录：

```bash
ssh ant
```

未配置别名时，在**仓库根**执行（`-i` 按本机路径修改；Windows 可为 `D:/antssh/id_ed25519`）：

```bash
ssh -i ./ssh/id_ed25519 -p 33953 -o IdentitiesOnly=yes root@43.255.29.23
```

登录后再执行下文 **Docker** 命令（在服务器上的仓库路径内）。

### 6.2 前端构建与 Compose（隧道域名）

在**服务器** `/opt/anttrader`（或等价路径）执行：

```bash
cd /opt/anttrader
VITE_API_URL=https://trader.myfxlogs.org VITE_STREAM_URL=https://trader.myfxlogs.org docker compose build frontend
VITE_API_URL=https://trader.myfxlogs.org VITE_STREAM_URL=https://trader.myfxlogs.org docker compose up -d --build backend frontend
```

- 用户验证：浏览器打开 **`https://trader.myfxlogs.org`**。  
- 源站健康（可选）：`ssh` 登录后 `curl -fsS http://127.0.0.1:8012/health`（容器映射 **`8012:8080`** 不变；隧道将公网 HTTPS 转到源站由你侧 Cloudflare / Nginx 配置）。

### 6.3 更换隧道域名或直连 IP 调试

若隧道域名变更，只改构建命令中的 `VITE_API_URL` / `VITE_STREAM_URL` 后 **`build frontend`**。  
**仅**内网用 `http://IP:8012` 调试、且外网仍走 HTTPS 时：**不要**用 `http://…` 写入 `VITE_*` 打生产包，应使用与真实用户相同的 **https** 基址，或临时去掉 `prod-host` 叠加仅用同源（见 `.env.example` 说明）。

## 7. 密钥与运行环境（WP1.1 / 专项 §4.1）

- **本地 / Compose**：在仓库根复制 **`/.env.example` → `/.env`**，填写 `DB_PASSWORD`、`JWT_SECRET`（建议 ≥32 字符）、按需 `FMP_API_KEY`。`docker-compose.yml` 仅引用环境变量；**勿**将生产真实密钥提交进 Git。若 Postgres 数据卷曾用**历史** compose 默认口令创建，更换默认口令后需 **`ALTER USER`** 对齐或重建卷（开发数据可丢时）。
- **生产**：在部署平台设置 `ANTTRADER_ENV=production` 时，后端启动将校验：
  - `JWT_SECRET` 为强随机值（≥32 字符，且**不得**使用仓库内文档化的开发默认值）；
  - 数据库密码足够强度（≥12 字符，且**不得**使用 Compose 文档化的本地占位口令）；
  - **`CORS_ALLOWED_ORIGINS` 非空**（逗号分隔的浏览器 Origin 白名单；与专项 §4.2 一致，禁止仅依赖 `*` 的生产部署）。
- **轮换**：密钥轮换后需同步更新 Compose / K8s Secret、前端构建时 API 基址（若有）并滚动重启；见 **`docs/技术债清单与治理状态.md`** 中运维相关条目。

## 8. strategy-service 容器权限（WP1.3 / 专项 §4.3）

当前 Compose 中 `strategy-service` 使用 **`privileged: true`**、`cap_add: NET_ADMIN` 等，历史上可能用于网络命名空间/路由类实验或与镜像内脚本耦合。

- **风险**：与用户代码沙箱、最小权限运行目标冲突；突破后影响面大。
- **当前策略**：默认 **保持现状** 直至完成「主路径回归 + 拆独立 worker」方案；任何变更须在 PR 中附 **策略服务镜像内真实依赖说明**（iptables/ns 等）。
- **目标**：主容器默认非特权；用户/AI 生成代码在受限 worker 内执行并有资源上限（见专项 §4.3 验收）。后续里程碑单独 PR 收敛权限。

## 9. 与 CI 对齐的本地校验

- 根目录 **`make verify-all`**（见根 `Makefile`）覆盖与主 CI 接近的静态与编译检查；**proto 漂移**仍以 CI 的 `proto-drift` job 为准（本地可先 `make proto-tools && make proto`）。

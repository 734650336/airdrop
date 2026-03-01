# CBW 空投项目

CBW 代币空投系统：前台 Vue 3，后台 Golang，链上合约 Foundry，包含常见空投功能。

## 功能概览

- **前台（Vue）**
  - 首页展示进行中的空投活动
  - 连接钱包（MetaMask 等）
  - 检查空投资格（开放领取，每人每活动每天限领一次）
  - 领取空投（签名确认，用户付 gas 调合约）
  - 查看当前地址的领取记录

- **后台（Golang）**
  - 管理员登录（JWT）
  - 创建/编辑/删除空投活动（名称、描述、单次领取数量、开始/结束时间）
  - 白名单管理（可选，当前开放领取未使用）
  - 查看各活动的领取记录

- **领取规则**：不设白名单，任意地址可领；每人每活动每天（UTC 日）限领一次，单次数量为活动配置的「每人每天可领」；活动有「发放总量」上限，发完即止（默认总量 10,000,000 枚，每人每天 10 枚）。

## 项目结构

```
cbw-airdrop/
├── backend/          # Golang API
│   ├── config/       # 配置加载（环境变量）
│   ├── blockchain/   # 链上签名（EIP-712 claim）
│   ├── database/     # SQLite 初始化与迁移、管理员密码
│   ├── handlers/     # 活动、白名单、领取、管理员
│   ├── middleware/   # JWT 鉴权
│   ├── models/       # 数据结构
│   └── main.go
├── contracts/        # Solidity 合约（Foundry）
│   ├── CBW.sol       # ERC20 代币
│   └── AirdropVault.sol  # 空投金库（claim 入口）
├── frontend/         # Vue 3 + Vite
│   ├── vite.config.js  # 开发代理 /api -> localhost:8080
│   └── src/
│       ├── api.js    # 接口封装
│       ├── router/
│       ├── composables/useWallet.js
│       └── views/    # 首页、领取、记录、管理后台
├── .env.example      # 环境变量示例
└── README.md
```

## 配置说明

配置通过**环境变量**加载，代码位置：`backend/config/config.go`。

### 配置方式

- 项目根目录有 `.env.example`，可作参考；需在启动前将变量导出到环境（或使用 `godotenv` 等库在 main 中加载 `.env`）
- 启动前导出环境变量：`export VAULT_ADDRESS=0x...`
- Windows PowerShell：`$env:VAULT_ADDRESS="0x..."`

### 配置项一览

| 变量 | 说明 | 默认值 |
|------|------|--------|
| **服务** | | |
| `PORT` | API 监听端口 | `8080` |
| `JWT_SECRET` | JWT 密钥，生产环境务必修改 | `cbw-airdrop-secret-change-in-production` |
| **数据库** | | |
| `DB_TYPE` | 数据库类型：`sqlite` 或 `mysql` | `sqlite` |
| `DATABASE_PATH` | SQLite 数据库文件路径（DB_TYPE=sqlite 时） | `./airdrop.db` |
| `MYSQL_HOST` | MySQL 主机（DB_TYPE=mysql 时） | `127.0.0.1` |
| `MYSQL_PORT` | MySQL 端口 | `3306` |
| `MYSQL_USER` | MySQL 用户名 | - |
| `MYSQL_PASSWORD` | MySQL 密码 | - |
| `MYSQL_DATABASE` | MySQL 库名 | `cbw_airdrop` |
| **链上（claim 签名）** | | |
| `VAULT_ADDRESS` | AirdropVault 合约地址 | - |
| `CBW_TOKEN_ADDRESS` | CBW 代币合约地址 | - |
| `OPERATOR_PRIVATE_KEY` | signer 私钥（仅签发 claim 签名，不发送交易） | - |
| `CHAIN_ID` | 链 ID（Sepolia=11155111，Mainnet=1） | `11155111` |
| `RPC_URL` | 节点 RPC（可选，当前未用于 claim） | - |

> 链上三项（`VAULT_ADDRESS`、`CBW_TOKEN_ADDRESS`、`OPERATOR_PRIVATE_KEY`）均配置后，领取接口才会签发 claim 签名；否则返回「链上未配置」。

### 前端配置

- **API 地址**：`frontend/src/api.js` 中 `const API = '/api'`，开发时由 Vite 代理到后端
- **代理**：`frontend/vite.config.js` 中 `/api` → `http://localhost:8080`
- **端口**：前端开发端口 `5174`，可在 `vite.config.js` 的 `server.port` 修改

## 快速开始

### 1. 部署合约（可选，链上领取需先部署）

在 `.env` 中配置部署脚本用的三入参：`DEPLOY_ADDRESS`（owner）、`OPERATOR_PRIVATE_KEY`（脚本会推导 signer 地址）、`CBW_TOKEN_ADDRESS`（已部署的 CBW 合约地址）。先部署 CBW 并写入 `CBW_TOKEN_ADDRESS`，再执行：

```bash
cd cbw-airdrop
forge script contracts/script/deploy.s.sol:Deploy --rpc-url <RPC_URL> --broadcast
```

或使用 `--private-key` 传入部署私钥。部署完成后将输出的 `AirdropVault` 地址填入后端的 `VAULT_ADDRESS`。

### 2. 后台

```bash
cd cbw-airdrop/backend
go mod tidy
# 配置链上环境变量（见上表）
go run main.go
```

默认监听 `http://localhost:8080`。默认管理员：**admin** / **admin123**（首次运行自动创建）。

### 3. 前台

```bash
cd cbw-airdrop/frontend
npm install
npm run dev
```

浏览器打开 `http://localhost:5174`。开发时 Vite 会将 `/api` 代理到 `http://localhost:8080`。

### 4. 使用流程

1. **管理员**：访问「管理」→ 登录 → 新建活动 → 设置开始/结束时间与单用户空投数量。
2. **用户**：访问「领取」→ 连接钱包 → 选择活动 → 点击「立即领取」→ 签名消息 → 后端返回 claim 签名 → 钱包确认链上交易（用户付 gas）→ 完成领取。
3. 领取记录在「领取记录」页查看；管理员在活动详情中可查看该活动的所有领取记录。

## API 摘要

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/info | 代币名称等基础信息 |
| GET | /api/stats | 统计（已发放地址数、累计领取次数） |
| GET | /api/campaigns | 活动列表 |
| GET | /api/campaigns/:id | 活动详情 |
| GET | /api/campaigns/:campaign_id/eligibility/:address | 检查资格 |
| POST | /api/claim | 领取（body: campaign_id, address, signature, message） |
| POST | /api/claim/report-tx | 上报链上 tx_hash（body: campaign_id, address, tx_hash） |
| GET | /api/claims/:address | 某地址的领取记录 |
| POST | /api/admin/login | 管理员登录 |
| POST | /api/admin/campaigns | 创建活动（需 Token） |
| PUT | /api/admin/campaigns/:id | 更新活动 |
| DELETE | /api/admin/campaigns/:id | 删除活动 |
| GET | /api/admin/campaigns/:id/whitelist | 白名单列表 |
| POST | /api/admin/campaigns/:id/whitelist | 添加一条白名单 |
| POST | /api/admin/campaigns/:id/whitelist/bulk | 批量添加白名单 |
| DELETE | /api/admin/campaigns/:id/whitelist/:address | 移除白名单 |
| GET | /api/admin/campaigns/:id/claims | 该活动领取列表 |

## 技术栈

- **后端**：Go 1.21+、Gin、GORM、SQLite/MySQL、JWT、bcrypt、go-ethereum（EIP-712 签名）
- **前端**：Vue 3、Vue Router、Vite、viem（钱包连接与合约调用）
- **合约**：Solidity 0.8.24、Foundry、OpenZeppelin

## 说明

- **领取流程**：用户签名消息后，后端校验资格 → 签发 EIP-712 claim 签名并返回 → 前端用用户钱包调用 `AirdropVault.claim(to, amount, nonce, deadline, signature)` → 用户付 gas，代币从金库转给用户。后端不发送链上交易，代币均存在 AirdropVault 中。
- 生产环境请修改默认 JWT 密钥与管理员密码，并做好 HTTPS 与 CORS 配置。

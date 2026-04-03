# ☁️ CloudPan - 类百度网盘系统

基于 Go (Gin) + Vue3 + MinIO 的全功能网盘系统。

## 架构

```
Vue3 + Element Plus (前端)
        │
   Vite Dev Proxy / Nginx
        │
   Gin API Server (后端)
   ├── middleware (JWT/CORS)
   ├── api       (路由层)
   ├── service   (业务逻辑)
   ├── dao       (数据访问)
   └── model     (数据模型)
        │
   ┌────┼────────┐
   ▼    ▼        ▼
 MySQL  Redis   MinIO
```

## 功能

- 用户注册/登录 (JWT)，空间容量限制
- 文件上传（小文件直传 + 大文件分片上传 + 断点续传）
- 秒传（基于 MD5 文件去重）
- 文件下载（支持 Range）
- 文件夹管理（树结构）、重命名/删除/移动
- 分享（链接+提取码+过期时间+访问次数限制）

## 快速启动

### 1. 启动基础设施

```bash
docker-compose up -d
```

### 2. 启动后端

```bash
cd server
go run main.go
```

### 3. 启动前端

```bash
cd web
npm install
npm run dev
```

访问 http://localhost:3000

## Mock / 真实后端切换

前端支持 **Mock 模式**（纯前端内存数据，无需后端）和**真实后端模式**两种运行方式，通过环境变量 `VITE_USE_MOCK` 控制。

### 方式一：npm 脚本（推荐）

| 命令 | 模式 | 说明 |
|------|------|------|
| `npm run dev` | Mock | 开发环境默认使用 Mock |
| `npm run dev:mock` | Mock | 显式指定 Mock 模式 |
| `npm run dev:real` | 真实后端 | 连接本地 Go 后端（需先启动后端） |
| `npm run build` | 真实后端 | 生产构建，使用真实后端 |
| `npm run build:mock` | Mock | 构建纯前端 Demo（无需后端） |

### 方式二：修改 .env 文件

编辑 `web/.env.development`，将 `VITE_USE_MOCK` 改为对应值：

```bash
# Mock 模式（不需要后端）
VITE_USE_MOCK=true

# 真实后端模式（需要本地 Go 后端运行在 :8080）
VITE_USE_MOCK=false
```

### 方式三：命令行临时覆盖

```bash
# 临时切换为真实后端，不修改任何文件
VITE_USE_MOCK=false npm run dev
```

> **说明**
> - Mock 模式下所有数据保存在浏览器内存中，刷新页面后重置。
> - 真实后端模式需要先执行 `docker-compose up -d` 和 `go run main.go`。
> - 当前生效的模式会在浏览器控制台打印：`[CloudPan] API 模式: 🟡 Mock` 或 `🟢 Real`。

## 核心接口

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/user/register | 注册 |
| POST | /api/user/login | 登录 |
| GET | /api/user/info | 用户信息 |
| GET | /api/file/list | 文件列表 |
| GET | /api/file/tree | 文件树 |
| POST | /api/file/mkdir | 新建文件夹 |
| PUT | /api/file/rename | 重命名 |
| PUT | /api/file/move | 移动 |
| DELETE | /api/file/:id | 删除 |
| POST | /api/file/upload/simple | 小文件上传 |
| POST | /api/file/instant-upload | 秒传 |
| POST | /api/file/upload/init | 初始化分片上传 |
| POST | /api/file/upload/chunk | 上传分片 |
| GET | /api/file/upload/progress | 上传进度 |
| GET | /api/file/download/:id | 下载 |
| POST | /api/share/create | 创建分享 |
| POST | /api/share/access | 访问分享 |
| GET | /api/share/list | 我的分享 |

## 分片上传流程

```
1. 前端计算文件 MD5
2. 尝试秒传 → 命中则直接完成
3. 初始化分片上传 → 获取 upload_id + chunk_count
4. 逐片上传（跳过已上传的分片 = 断点续传）
5. 全部分片上传完成 → 后端自动合并
6. 合并后校验 MD5 → 上传 MinIO → 写入文件池
```

## 数据库设计

- `users` - 用户表（空间配额）
- `user_files` - 用户文件表（虚拟文件系统，软删除=回收站）
- `file_pool` - 文件池（去重存储，引用计数）
- `chunk_uploads` - 分片上传记录
- `shares` - 分享记录

## 微服务扩展点

- 用户服务可独立为 auth-service
- 文件元数据管理可独立为 file-meta-service
- 上传/下载可独立为 transfer-service（可水平扩展）
- 分享服务可独立为 share-service
- 引入消息队列（如 RabbitMQ）解耦分片合并等异步任务

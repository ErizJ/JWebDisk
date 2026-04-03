# ☁️ CloudPan 网盘项目技术深度解析（面试导向）

> 本文档从原理层面详细拆解 CloudPan 网盘项目的每一个核心功能模块，适合用于面试准备和技术复盘。每个模块都会讲清楚「为什么这么设计」和「面试怎么答」。

---

## 目录

1. [项目整体架构](#1-项目整体架构)
2. [用户认证体系（JWT）](#2-用户认证体系jwt)
3. [文件存储架构（MinIO 对象存储）](#3-文件存储架构minio-对象存储)
4. [秒传原理（文件去重）](#4-秒传原理文件去重)
5. [分片上传与断点续传](#5-分片上传与断点续传)
6. [虚拟文件系统设计](#6-虚拟文件系统设计)
7. [文件分享系统](#7-文件分享系统)
8. [数据库设计与表关系](#8-数据库设计与表关系)
9. [前后端交互与中间件](#9-前后端交互与中间件)
10. [Redis 的使用场景](#10-redis-的使用场景)
11. [前端架构设计](#11-前端架构设计)
12. [面试高频问题与参考回答](#12-面试高频问题与参考回答)

---

## 1. 项目整体架构

### 1.1 技术栈总览

```
┌─────────────────────────────────────────────────┐
│                   前端 (Vue 3)                    │
│  Vue Router + Pinia + Axios + Element Plus       │
│  SparkMD5 (文件哈希计算)                           │
└──────────────────────┬──────────────────────────┘
                       │  HTTP (Vite Proxy :3000 → :8080)
┌──────────────────────▼──────────────────────────┐
│                 后端 (Go / Gin)                   │
│  ┌──────────┐ ┌──────────┐ ┌──────────────────┐ │
│  │ API 层   │→│ Service层│→│ DAO 层 (GORM)    │ │
│  │ (路由处理)│ │ (业务逻辑)│ │ (数据库操作)      │ │
│  └──────────┘ └──────────┘ └──────────────────┘ │
│  ┌──────────────────────────────────────────────┐│
│  │ Middleware: CORS + JWT Auth                  ││
│  └──────────────────────────────────────────────┘│
└───────┬──────────────┬──────────────┬───────────┘
        │              │              │
   ┌────▼────┐   ┌─────▼─────┐  ┌────▼────┐
   │  MySQL  │   │   Redis   │  │  MinIO  │
   │ 元数据   │   │ 缓存/状态  │  │ 文件存储 │
   └─────────┘   └───────────┘  └─────────┘
```

### 1.2 分层架构说明

本项目采用经典的四层架构：

| 层级 | 目录 | 职责 | 面试关键词 |
|------|------|------|-----------|
| API 层 | `server/api/` | 接收 HTTP 请求，参数校验，调用 Service | 控制器、参数绑定 |
| Service 层 | `server/service/` | 核心业务逻辑，事务编排 | 业务编排、领域逻辑 |
| DAO 层 | `server/dao/` | 数据库 CRUD 操作 | 数据访问对象、ORM |
| Model 层 | `server/model/` | 数据结构定义（对应数据库表） | 实体模型、表映射 |

**面试点：为什么要分层？**
- 职责单一：每层只关心自己的事，API 层不写 SQL，DAO 层不处理业务逻辑
- 可测试性：Service 层可以 mock DAO 进行单元测试
- 可维护性：修改数据库操作只需改 DAO 层，不影响上层

### 1.3 配置管理

项目使用 YAML 配置文件 + `sync.Once` 单例模式加载配置：

```go
// config/config.go
var (
    cfg  *Config
    once sync.Once
)

func Get() *Config {
    once.Do(func() {
        cfg = &Config{}
        data, _ := os.ReadFile("config/config.yaml")
        yaml.Unmarshal(data, cfg)
    })
    return cfg
}
```

**原理：** `sync.Once` 保证配置只加载一次，后续调用直接返回缓存的实例。这是 Go 中实现单例模式的标准做法，天然线程安全。

---

## 2. 用户认证体系（JWT）

### 2.1 注册流程

```
前端                          后端
 │  POST /api/user/register    │
 │  {username, password, email}│
 │ ──────────────────────────► │
 │                             │── 1. 检查用户名是否已存在 (SELECT)
 │                             │── 2. bcrypt 加密密码
 │                             │── 3. 创建用户记录 (INSERT)
 │                             │── 4. 分配默认 10GB 空间
 │  ◄──────────────────────── │
 │  {code: 0, msg: "注册成功"}  │
```

**密码加密原理（bcrypt）：**

```go
// 注册时加密
hashed, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

// 登录时验证
bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
```

bcrypt 的核心特点：
- **自带盐值（Salt）**：每次加密结果不同，即使两个用户密码相同，存储的哈希也不同
- **计算成本可调**：`DefaultCost = 10`，意味着 2^10 = 1024 次迭代，暴力破解成本极高
- **单向不可逆**：无法从哈希值反推原始密码

**面试点：为什么用 bcrypt 而不是 MD5/SHA256？**
> MD5/SHA256 计算速度太快，GPU 每秒可以计算数十亿次哈希，容易被暴力破解或彩虹表攻击。bcrypt 故意设计得很慢（可调节），且自带随机盐值，是密码存储的业界标准。

### 2.2 登录与 JWT 签发

```
前端                              后端
 │  POST /api/user/login           │
 │  {username, password}           │
 │ ──────────────────────────────► │
 │                                 │── 1. 查询用户 (SELECT WHERE username=?)
 │                                 │── 2. bcrypt.CompareHashAndPassword 验证密码
 │                                 │── 3. jwt.GenerateToken(userID, username)
 │  ◄────────────────────────────  │
 │  {token: "eyJhbG...", user_info}│
 │                                 │
 │  localStorage.setItem('token')  │
```

**JWT Token 结构：**

一个 JWT 由三部分组成，用 `.` 分隔：`Header.Payload.Signature`

```
eyJhbGciOiJIUzI1NiJ9.eyJ1c2VyX2lkIjoxLCJ1c2VybmFtZSI6InRlc3QiLCJleHAiOjE3MDk...}.HMAC_SHA256签名
```

| 部分 | 内容 | 说明 |
|------|------|------|
| Header | `{"alg":"HS256","typ":"JWT"}` | 签名算法 |
| Payload | `{"user_id":1,"username":"test","exp":1709...}` | 用户信息 + 过期时间 |
| Signature | HMAC-SHA256(Header+Payload, Secret) | 防篡改签名 |

**本项目的 JWT 实现：**

```go
// 签发 Token
func GenerateToken(userID int64, username string) (string, error) {
    claims := Claims{
        UserID:   userID,
        Username: username,
        RegisteredClaims: jwtv5.RegisteredClaims{
            ExpiresAt: jwtv5.NewNumericDate(time.Now().Add(72 * time.Hour)), // 72小时过期
            IssuedAt:  jwtv5.NewNumericDate(time.Now()),
        },
    }
    token := jwtv5.NewWithClaims(jwtv5.SigningMethodHS256, claims)
    return token.SignedString([]byte("cloudpan-secret-key-2024"))
}
```

**面试点：JWT 的优缺点？**
- 优点：无状态，服务端不需要存储 session，天然支持分布式部署
- 缺点：无法主动失效（除非引入黑名单机制），Token 泄露后在过期前一直有效
- 本项目的 72 小时过期时间是一个折中：用户体验好（不用频繁登录），安全性可接受

### 2.3 鉴权中间件

```go
// middleware/auth.go
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        auth := c.GetHeader("Authorization")
        // 1. 检查 Header 格式：Bearer {token}
        if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
            resp.Unauthorized(c)
            c.Abort()  // 终止请求链
            return
        }
        // 2. 解析并验证 Token
        tokenStr := strings.TrimPrefix(auth, "Bearer ")
        claims, err := jwt.ParseToken(tokenStr)
        if err != nil {
            resp.Unauthorized(c)
            c.Abort()
            return
        }
        // 3. 将用户信息注入 Context，后续 Handler 可直接使用
        c.Set("user_id", claims.UserID)
        c.Set("username", claims.Username)
        c.Next()
    }
}
```

**请求鉴权流程：**

```
请求进入 → CORS中间件 → Auth中间件 → 路由Handler
                         │
                    Token有效？
                    ├── 是 → 注入user_id到Context → 继续
                    └── 否 → 返回401 → 终止
```

**前端配合（Axios 拦截器）：**

```javascript
// 请求拦截器：自动携带 Token
http.interceptors.request.use((config) => {
    const token = localStorage.getItem('token')
    if (token) config.headers.Authorization = `Bearer ${token}`
    return config
})

// 响应拦截器：401 自动跳转登录页
http.interceptors.response.use(res => res.data, (err) => {
    if (err.response?.status === 401) {
        localStorage.removeItem('token')
        router.push('/login')
    }
})
```

**面试点：前后端如何配合实现无感鉴权？**
> 前端通过 Axios 拦截器在每个请求的 Header 中自动携带 Token，后端通过 Gin 中间件统一校验。401 响应触发前端自动清除 Token 并跳转登录页，用户无需手动处理。

---

## 3. 文件存储架构（MinIO 对象存储）

### 3.1 为什么用 MinIO 而不是本地文件系统？

| 对比项 | 本地文件系统 | MinIO 对象存储 |
|--------|------------|---------------|
| 扩展性 | 受限于单机磁盘 | 支持分布式部署，水平扩展 |
| 可靠性 | 单点故障 | 支持纠删码（Erasure Coding），数据冗余 |
| 接口标准 | 自定义 | 兼容 S3 API，可无缝迁移到 AWS S3 |
| 运维成本 | 需要自己管理目录结构 | 自动管理，支持版本控制和生命周期 |
| 并发性能 | 受文件系统锁限制 | 高并发读写优化 |

### 3.2 MinIO 初始化（单例模式）

```go
// pkg/storage/minio.go
var (
    client  *minio.Client
    minOnce sync.Once
    bucket  string
)

func GetMinIO() *minio.Client {
    minOnce.Do(func() {
        c := config.Get().MinIO
        client, _ = minio.New(c.Endpoint, &minio.Options{
            Creds:  credentials.NewStaticV4(c.AccessKey, c.SecretKey, ""),
            Secure: c.UseSSL,
        })
        // 确保 Bucket 存在，不存在则自动创建
        exists, _ := client.BucketExists(ctx, bucket)
        if !exists {
            client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{})
        }
    })
    return client
}
```

### 3.3 ObjectKey 设计（目录分散策略）

```go
func GetObjectKey(hash string) string {
    // 按 hash 前两位分目录，避免单目录文件过多
    return fmt.Sprintf("%s/%s/%s", hash[:2], hash[2:4], hash)
}
// 例如 hash = "a1b2c3d4e5f6..."
// ObjectKey = "a1/b2/a1b2c3d4e5f6..."
```

**原理：** 文件系统（包括对象存储底层）在单目录文件数过多时性能会下降。通过 hash 前缀分散到 256×256 = 65536 个子目录中，每个目录的文件数大幅减少，提升检索性能。

**面试点：这种设计在哪里还能见到？**
> Git 的 `.git/objects/` 目录也采用了完全相同的策略——用 SHA1 的前两位作为子目录名。这是一种通用的哈希分桶（Hash Bucketing）技术。

---

## 4. 秒传原理（文件去重）

### 4.1 核心思想

秒传的本质是**内容寻址存储（Content-Addressable Storage）**：用文件内容的哈希值作为唯一标识。如果两个文件的 MD5 相同，就认为它们是同一个文件，无需重复上传。

```
用户A 上传 movie.mp4 (MD5: abc123)
  → 文件池中不存在 abc123 → 真实上传到 MinIO → 创建 FilePool 记录 (ref_count=1)

用户B 上传 电影.mp4 (MD5: abc123)  ← 同一个文件，不同文件名
  → 文件池中已存在 abc123 → 跳过上传 → ref_count++ → 创建 UserFile 记录
  → 用户B 感知：瞬间完成 = "秒传"
```

### 4.2 实现流程

```
前端                                    后端
 │                                       │
 │── 1. SparkMD5 计算文件 MD5 ──         │
 │   (分片读取，大文件友好)               │
 │                                       │
 │  POST /api/file/instant-upload        │
 │  {hash, file_name, file_size}         │
 │ ────────────────────────────────────► │
 │                                       │── 2. SELECT * FROM file_pool WHERE hash=?
 │                                       │
 │                                       │── 命中？
 │                                       │   ├── 是 → ref_count++ → 创建 UserFile
 │                                       │   │       → 返回 {instant: true}
 │                                       │   └── 否 → 返回 {instant: false}
 │  ◄──────────────────────────────────  │       → 前端继续真实上传
```

### 4.3 前端 MD5 计算（SparkMD5）

```javascript
// utils/uploader.js
const DEFAULT_CHUNK_SIZE = 5 * 1024 * 1024  // 5MB

export function calcFileMD5(file, chunkSize = DEFAULT_CHUNK_SIZE) {
    return new Promise((resolve, reject) => {
        const spark = new SparkMD5.ArrayBuffer()
        const reader = new FileReader()
        const chunks = Math.ceil(file.size / chunkSize) // 5MB 一片
        let current = 0

        reader.onload = (e) => {
            spark.append(e.target.result)  // 增量计算
            current++
            if (current < chunks) {
                loadNext()  // 继续读下一片
            } else {
                resolve(spark.end())  // 所有片段读完，输出最终 MD5
            }
        }

        function loadNext() {
            const start = current * chunkSize
            const end = Math.min(start + chunkSize, file.size)
            reader.readAsArrayBuffer(file.slice(start, end))
        }
        loadNext()
    })
}
```

**为什么要分片计算 MD5？**
- 如果一次性读取整个文件到内存，10GB 的文件会直接导致浏览器崩溃
- 分片读取（5MB/次）+ SparkMD5 增量计算，内存占用恒定在 5MB 左右
- `FileReader.readAsArrayBuffer` 是异步的，不会阻塞 UI 线程

### 4.4 后端秒传逻辑

```go
// service/file_service.go
func (s *FileService) InstantUpload(userID int64, req *InstantUploadReq) (*model.UserFile, error) {
    // 1. 校验 hash 格式（防止非法输入导致 ObjectKey 越界）
    if !storage.ValidateHash(req.Hash) {
        return nil, errors.New("无效的文件哈希")
    }

    // 2. 查文件池：是否已有相同 hash 的文件
    pool, err := s.fileDAO.GetFilePoolByHash(req.Hash)
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, nil  // 不存在 → 需要真实上传
    }

    // 3. 在事务中原子性地检查并扣减用户空间（SELECT FOR UPDATE 防止 TOCTOU 竞争）
    var uf *model.UserFile
    err = db.GetMySQL().Transaction(func(tx *gorm.DB) error {
        var user model.User
        if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&user, userID).Error; err != nil {
            return err
        }
        if user.UsedSpace+req.FileSize > user.TotalSpace {
            return errors.New("空间不足")
        }
        // 4. 秒传：增加引用计数 + 创建用户文件记录
        if err := s.fileDAO.IncrRefCount(pool.ID); err != nil {
            return err
        }
        uf = &model.UserFile{
            UserID: userID, FileID: pool.ID,
            Name: req.FileName, Size: pool.Size, // ...
        }
        if err := tx.Create(uf).Error; err != nil {
            return err
        }
        return tx.Model(&model.User{}).Where("id = ?", userID).
            UpdateColumn("used_space", gorm.Expr("used_space + ?", pool.Size)).Error
    })
    return uf, err
}
```

### 4.5 引用计数与文件删除

```
FilePool 表:
┌────┬──────────┬──────────┬───────────┐
│ ID │   Hash   │ RefCount │ ObjectKey │
├────┼──────────┼──────────┼───────────┤
│  1 │ abc123   │    3     │ ab/c1/... │  ← 3个用户引用了同一个文件
└────┴──────────┴──────────┴───────────┘

用户A 删除文件 → ref_count-- → 变为 2 → MinIO 中的文件不删除
用户B 删除文件 → ref_count-- → 变为 1 → MinIO 中的文件不删除
用户C 删除文件 → ref_count-- → 变为 0 → 此时可以安全删除 MinIO 中的文件
```

**面试点：秒传有什么安全隐患？**
> 理论上存在"哈希碰撞"风险（两个不同文件产生相同 MD5），但 MD5 碰撞概率极低（约 2^-128）。如果对安全性要求更高，可以使用 SHA-256 或者 MD5+文件大小 双重校验。另外，秒传可能泄露"某个文件是否已被其他用户上传过"这一信息，在某些场景下需要注意。

---

## 5. 分片上传与断点续传

### 5.1 为什么需要分片上传？

| 问题 | 小文件直传 | 分片上传 |
|------|-----------|---------|
| 大文件上传 | 容易超时、内存溢出 | 每片 5MB，稳定可控 |
| 网络中断 | 必须从头开始 | 只需重传失败的分片 |
| 上传进度 | 只能显示整体进度 | 精确到每个分片 |
| 并发上传 | 不支持 | 可以多片并行（本项目为串行） |

### 5.2 完整流程（六步走）

```
┌──────────────────────────────────────────────────────────────┐
│                     分片上传完整流程                           │
├──────────────────────────────────────────────────────────────┤
│                                                              │
│  Step 1: 前端计算文件 MD5                                     │
│  ┌─────────┐                                                 │
│  │ SparkMD5│ → 分片读取 → 增量哈希 → 得到完整文件 MD5          │
│  └─────────┘                                                 │
│       │                                                      │
│  Step 2: 尝试秒传                                             │
│  POST /api/file/instant-upload {hash, name, size}            │
│       │                                                      │
│       ├── instant: true → 完成（跳过后续步骤）                  │
│       └── instant: false → 继续                               │
│       │                                                      │
│  Step 3: 初始化分片上传                                        │
│  POST /api/file/upload/init {name, size, hash, parent_id}    │
│       │                                                      │
│       ▼  返回: upload_id, chunk_size(5MB), chunk_count,       │
│              uploaded_chunks(已上传的分片索引，用于断点续传)      │
│       │                                                      │
│  Step 4: 逐片上传                                             │
│  for i in 0..chunk_count:                                    │
│      if i in uploaded_chunks: skip  ← 断点续传核心             │
│      POST /api/file/upload/chunk {upload_id, chunk_index, blob}│
│       │                                                      │
│  Step 5: 后端自动合并（异步 goroutine）                         │
│  最后一片上传完成 → 触发 mergeChunks()                         │
│       │                                                      │
│  Step 6: 合并后处理                                            │
│  合并文件 → 校验MD5 → 上传MinIO → 写入FilePool → 创建UserFile  │
│  → 清理临时文件 → 更新用户空间                                  │
│                                                              │
└──────────────────────────────────────────────────────────────┘
```

### 5.3 初始化分片上传

```go
func (s *FileService) InitChunkUpload(userID int64, req *InitChunkReq) (*InitChunkResp, error) {
    // 1. 检查用户空间
    user, _ := s.userDAO.GetByID(userID)
    if user.UsedSpace + req.FileSize > user.TotalSpace {
        return nil, errors.New("空间不足")
    }

    // 2. 计算分片数量
    chunkSize := config.Get().Upload.ChunkSize  // 5MB = 5242880
    chunkCount := int(req.FileSize / chunkSize)
    if req.FileSize % chunkSize != 0 {
        chunkCount++  // 最后一片可能不满 5MB
    }

    // 3. 生成唯一上传 ID
    uploadID := uuid.New().String()

    // 4. 持久化到 MySQL（防止服务重启丢失）
    chunk := &model.ChunkUpload{
        UploadID: uploadID, UserID: userID,
        FileHash: req.FileHash, FileName: req.FileName,
        FileSize: req.FileSize, ChunkSize: chunkSize,
        ChunkCount: chunkCount, ParentID: req.ParentID,
    }
    s.fileDAO.CreateChunkUpload(chunk)

    // 5. Redis 记录分片状态（快速读写）
    key := fmt.Sprintf("chunk:%s", uploadID)
    s.rdb.HSet(ctx, key, "total", chunkCount)
    s.rdb.Expire(ctx, key, 24*time.Hour)  // 24小时过期

    return &InitChunkResp{
        UploadID: uploadID, ChunkSize: chunkSize,
        ChunkCount: chunkCount, UploadedChunks: []int{},
    }, nil
}
```

**设计要点：**
- MySQL 存储上传任务元信息（持久化，防丢失）
- Redis 存储分片完成状态（高性能读写，支持快速查询哪些片已上传）
- 24 小时 TTL 自动清理过期的上传任务

### 5.4 单片上传与自动合并触发

```go
func (s *FileService) UploadChunk(userID int64, uploadID string, chunkIndex int, file multipart.File) error {
    chunk, _ := s.fileDAO.GetChunkUpload(uploadID)

    // 0. 鉴权：确保分片属于当前用户，防止横向越权
    if chunk.UserID != userID {
        return errors.New("无权操作")
    }

    // 1. 保存分片到临时目录: ./tmp/chunks/{upload_id}/{chunk_index}
    tmpDir := filepath.Join(config.Get().Upload.TempDir, uploadID)
    os.MkdirAll(tmpDir, 0755)
    chunkPath := filepath.Join(tmpDir, fmt.Sprintf("%d", chunkIndex))
    dst, _ := os.Create(chunkPath)
    io.Copy(dst, file)

    // 2. 更新 Redis 分片状态
    key := fmt.Sprintf("chunk:%s", uploadID)
    s.rdb.HSet(ctx, key, fmt.Sprintf("chunk_%d", chunkIndex), 1)

    // 3. 检查是否全部上传完成
    uploaded := s.getUploadedChunks(ctx, uploadID, chunk.ChunkCount)
    if len(uploaded) == chunk.ChunkCount {
        // SETNX 分布式锁，防止最后几片并发触发多次合并
        lockKey := fmt.Sprintf("merge_lock:%s", uploadID)
        ok, _ := s.rdb.SetNX(ctx, lockKey, 1, 10*time.Minute).Result()
        if ok {
            go s.mergeChunks(chunk)  // 异步合并！不阻塞当前请求
        }
    }
    return nil
}
```

**关键设计：`go s.mergeChunks(chunk)`**
- 合并操作可能耗时较长（大文件需要顺序读写所有分片）
- 使用 goroutine 异步执行，立即返回"分片上传成功"给前端
- 前端可以通过轮询 `/api/file/upload/status` 查询合并状态

### 5.5 分片合并流程

```go
func (s *FileService) mergeChunks(chunk *model.ChunkUpload) {
    ctx := context.Background()
    doneKey := fmt.Sprintf("upload_done:%s", chunk.UploadID)
    tmpDir := filepath.Join(config.Get().Upload.TempDir, chunk.UploadID)
    mergedPath := filepath.Join(config.Get().Upload.TempDir, chunk.UploadID+"_merged")

    // fail 辅助函数：设置失败状态并清理临时文件，所有错误路径统一收口
    fail := func(reason string) {
        s.rdb.Set(ctx, doneKey, `{"status":"failed"}`, 10*time.Minute)
        s.fileDAO.UpdateChunkStatus(chunk.UploadID, 3)  // status=3 表示失败
        os.Remove(mergedPath)
        os.RemoveAll(tmpDir)
    }

    // 1. 更新状态为 "merging"
    s.fileDAO.UpdateChunkStatus(chunk.UploadID, 1)

    // 2. 按顺序合并所有分片，同时计算 MD5
    merged, err := os.Create(mergedPath)
    if err != nil { fail("创建合并文件失败"); return }
    hasher := md5.New()
    for i := 0; i < chunk.ChunkCount; i++ {
        part, err := os.Open(filepath.Join(tmpDir, strconv.Itoa(i)))
        if err != nil { merged.Close(); fail("读取分片失败"); return }
        io.Copy(io.MultiWriter(merged, hasher), part)  // 同时写文件和计算哈希
        part.Close()
    }
    merged.Close()

    // 3. 校验 MD5（防止传输过程中数据损坏）
    hash := hex.EncodeToString(hasher.Sum(nil))
    if hash != chunk.FileHash {
        fail("MD5校验失败"); return
    }

    // 4. 上传到 MinIO
    objectKey := storage.GetObjectKey(hash)
    f, _ := os.Open(mergedPath)
    defer f.Close()
    if err := storage.Upload(ctx, objectKey, f, chunk.FileSize, "application/octet-stream"); err != nil {
        fail("上传MinIO失败"); return
    }

    // 5. 写入文件池（并发场景下可能已存在，需处理重复键）
    pool := &model.FilePool{Hash: hash, Size: chunk.FileSize, ObjectKey: objectKey, RefCount: 1}
    if err := s.fileDAO.CreateFilePool(pool); err != nil {
        // 并发时另一个 goroutine 已创建，重新查询并增加引用计数
        pool, _ = s.fileDAO.GetFilePoolByHash(hash)
        s.fileDAO.IncrRefCount(pool.ID)
    }
    // ... 创建 UserFile, 更新 UsedSpace（同 InstantUpload 一样在事务内操作）

    // 6. 清理临时文件 + Redis 分片状态
    os.Remove(mergedPath)
    os.RemoveAll(tmpDir)
    s.rdb.Del(ctx, fmt.Sprintf("chunk:%s", chunk.UploadID))

    // 7. 发布完成事件（前端轮询 GetUploadStatus 时读取）
    s.rdb.Set(ctx, doneKey, `{"status":"done"}`, 10*time.Minute)
}
```

**`io.MultiWriter` 的妙用：**
```go
io.Copy(io.MultiWriter(merged, hasher), part)
```
一次读取，同时写入两个目标（合并文件 + MD5 计算器），避免了读两遍文件，性能翻倍。

### 5.6 断点续传原理

```
场景：用户上传 100MB 文件（20个分片），上传到第 12 片时网络中断

第一次上传：
  Redis: chunk:{upload_id} = {chunk_0:1, chunk_1:1, ..., chunk_11:1}
  临时目录: ./tmp/chunks/{upload_id}/0, 1, 2, ..., 11

网络恢复后，前端重新发起上传：
  1. 计算 MD5 → 尝试秒传 → 失败
  2. 初始化分片上传 → 后端发现同 hash 的任务已存在
     → 返回 uploaded_chunks: [0,1,2,...,11]
  3. 前端跳过已上传的分片，从第 12 片继续
```

前端断点续传逻辑：
```javascript
// 4. 逐片上传（支持断点续传，跳过已上传的）
const uploadedSet = new Set(uploaded_chunks || [])
for (let i = 0; i < chunk_count; i++) {
    if (uploadedSet.has(i)) continue  // 跳过已上传的分片
    // ... 上传第 i 片
}
```

**面试点：断点续传的状态为什么存在 Redis 而不是 MySQL？**
> 每上传一个分片就需要更新一次状态，如果用 MySQL 会产生大量 UPDATE 操作，对数据库压力很大。Redis 的 Hash 结构（HSET/HGET）是内存操作，单次操作耗时微秒级，非常适合这种高频读写场景。同时 MySQL 中也保存了上传任务的元信息，即使 Redis 数据丢失（如重启），也可以通过扫描临时目录重建状态。

---

## 6. 虚拟文件系统设计

### 6.1 核心概念：文件元数据与文件内容分离

```
┌─────────────────────────────────────────────────────┐
│                  用户视角（虚拟文件系统）               │
│                                                     │
│  user_files 表                                      │
│  ┌──────┬────────┬──────────┬────────┬──────────┐  │
│  │  ID  │ Name   │ ParentID │ IsDir  │ FileID   │  │
│  ├──────┼────────┼──────────┼────────┼──────────┤  │
│  │  1   │ 文档   │    0     │  true  │   0      │  │
│  │  2   │ a.pdf  │    1     │  false │   101    │──┼──┐
│  │  3   │ b.pdf  │    1     │  false │   101    │──┼──┤ 同一个物理文件
│  │  4   │ 照片   │    0     │  true  │   0      │  │  │
│  │  5   │ c.jpg  │    4     │  false │   102    │──┼──┼──┐
│  └──────┴────────┴──────────┴────────┴──────────┘  │  │  │
└─────────────────────────────────────────────────────┘  │  │
                                                         │  │
┌─────────────────────────────────────────────────────┐  │  │
│                  物理存储（文件池）                     │  │  │
│                                                     │  │  │
│  file_pool 表                                       │  │  │
│  ┌──────┬──────────┬──────────┬──────────┐         │  │  │
│  │  ID  │   Hash   │ RefCount │ ObjectKey│         │  │  │
│  ├──────┼──────────┼──────────┼──────────┤         │  │  │
│  │ 101  │ abc123   │    2     │ ab/c1/...│ ◄───────┼──┘  │
│  │ 102  │ def456   │    1     │ de/f4/...│ ◄───────┼─────┘
│  └──────┴──────────┴──────────┴──────────┘         │
└─────────────────────────────────────────────────────┘
```

**这种设计的好处：**
1. 同一个物理文件可以被多个用户、多个路径引用（秒传的基础）
2. 用户可以自由重命名、移动文件，不影响物理存储
3. 软删除（回收站）只需设置 `deleted_at`，不需要删除物理文件

### 6.2 树形目录结构（邻接表模型）

```
数据库中的存储方式（邻接表）：

ID=1  Name="文档"    ParentID=0  Path="/"
ID=2  Name="工作"    ParentID=1  Path="/文档"
ID=3  Name="报告"    ParentID=2  Path="/文档/工作"
ID=4  Name="a.docx"  ParentID=3  Path="/文档/工作/报告"

对应的树形结构：
根目录 (ParentID=0)
├── 文档/
│   └── 工作/
│       └── 报告/
│           └── a.docx
└── 照片/
    └── c.jpg
```

**文件树构建（递归）：**

```go
func (s *FileService) GetFileTree(userID int64) ([]map[string]interface{}, error) {
    // 一次性查出所有文件夹
    var allDirs []model.UserFile
    db.GetMySQL().Where("user_id = ? AND is_dir = true", userID).
        Order("path ASC").Find(&allDirs)
    // 递归构建树
    return s.buildTree(allDirs, 0), nil
}

func (s *FileService) buildTree(dirs []model.UserFile, parentID int64) []map[string]interface{} {
    var result []map[string]interface{}
    for _, d := range dirs {
        if d.ParentID == parentID {
            node := map[string]interface{}{
                "id":       d.ID,
                "name":     d.Name,
                "children": s.buildTree(dirs, d.ID),  // 递归
            }
            result = append(result, node)
        }
    }
    return result
}
```

**面试点：邻接表 vs 路径枚举 vs 嵌套集？**

| 模型 | 查子节点 | 查所有后代 | 移动节点 | 本项目选择 |
|------|---------|-----------|---------|-----------|
| 邻接表 (ParentID) | O(1) 查询 | 需要递归 | 改 ParentID 即可 | ✅ 采用 |
| 路径枚举 (Path) | LIKE 查询 | LIKE 'path%' | 需要更新所有子节点路径 | 辅助使用 |
| 嵌套集 (Left/Right) | 范围查询 | 范围查询 | 需要重建大量节点 | 未采用 |

本项目同时使用了邻接表（ParentID）和路径枚举（Path），兼顾了查询效率和路径展示需求。

### 6.3 软删除（回收站机制）

```go
// model/file.go
type UserFile struct {
    // ...
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`  // 软删除字段
}

// dao/file_dao.go
func (d *FileDAO) SoftDelete(id, userID int64) error {
    // GORM 的 Delete 方法会自动设置 deleted_at 而不是真正删除
    return d.db().Where("id = ? AND user_id = ?", id, userID).Delete(&model.UserFile{}).Error
}
```

**GORM 软删除原理：**
- 定义了 `gorm.DeletedAt` 字段后，所有 `Delete` 操作变为 `UPDATE SET deleted_at = NOW()`
- 所有 `Find/First` 查询自动加上 `WHERE deleted_at IS NULL` 条件
- 需要查询已删除记录时使用 `db.Unscoped()`

---

## 7. 文件分享系统

### 7.1 分享创建流程

```
用户点击"分享" → 选择有效期/提取码/访问限制 → 创建分享

POST /api/share/create
{
    "user_file_id": 5,
    "expire_days": 7,      // 0=永久, 1/7/30天
    "max_views": 100,       // 0=无限
    "has_pwd": true
}

后端处理：
1. 验证文件归属（确保是自己的文件）
2. 生成分享码：crypto/rand → 16位十六进制字符串
3. 生成提取码：4位随机字母数字（如 "a3k9"）
4. 计算过期时间：time.Now().AddDate(0, 0, expireDays)
5. 写入 shares 表

返回：
{
    "share_code": "a1b2c3d4e5f6g7h8",
    "extract_pwd": "a3k9",
    "share_url": "/s/a1b2c3d4e5f6g7h8"
}
```

### 7.2 分享访问的安全校验

```go
func (s *ShareService) AccessShare(req *AccessShareReq) (*ShareDetail, int64, error) {
    // 1. 查询分享记录（只查 status=1 的有效分享）
    share, err := s.shareDAO.GetByCode(req.ShareCode)
    if err != nil {
        return nil, 0, errors.New("分享不存在或已取消")
    }

    // 2. 三重校验
    // ① 是否过期
    if share.ExpireAt != nil && share.ExpireAt.Before(time.Now()) {
        return nil, 0, errors.New("分享已过期")
    }
    // ② 提取码是否正确
    if share.ExtractPwd != "" && share.ExtractPwd != req.ExtractPwd {
        return nil, 0, errors.New("提取码错误")
    }
    // ③ 分享是否已被取消（通过 status 字段，在 DAO 层 WHERE status=1 已过滤）

    // 3. 原子性增加访问计数，同时检查 max_views（防止并发超限）
    // UPDATE shares SET view_count=view_count+1 WHERE id=? AND (max_views=0 OR view_count<max_views)
    result := db.GetMySQL().Model(&model.Share{}).
        Where("id = ? AND (max_views = 0 OR view_count < max_views)", share.ID).
        UpdateColumn("view_count", gorm.Expr("view_count + 1"))
    if result.Error != nil {
        return nil, 0, result.Error
    }
    if result.RowsAffected == 0 {
        return nil, 0, errors.New("分享已达到最大访问次数")
    }

    // 4. 返回文件信息
    return &ShareDetail{FileName, FileSize, IsDir, ShareBy, ExpireAt}, fileID, nil
}
```

### 7.3 分享下载（公开接口）

```
访问者                              后端
 │  GET /api/share/download/a1b2?pwd=a3k9  │
 │ ──────────────────────────────────────► │
 │                                         │── 1. AccessShare 校验（同上）
 │                                         │── 2. 查 FilePool 获取 ObjectKey
 │                                         │── 3. 从 MinIO 读取文件流
 │  ◄────────────────────────────────────  │
 │  Content-Disposition: attachment;       │
 │  filename="movie.mp4"                   │
 │  (文件二进制流)                           │
```

**面试点：分享链接的安全性如何保证？**
> 1. 分享码使用 `crypto/rand`（密码学安全随机数）生成，不可预测
> 2. 提取码机制防止链接泄露后被随意访问
> 3. 过期时间和访问次数限制控制分享的生命周期
> 4. 用户可以随时取消分享（status 置为 0）
> 5. 分享接口是公开的（不需要登录），但下载需要通过完整的校验链

---

## 8. 数据库设计与表关系

### 8.1 ER 关系图

```
┌──────────┐     1:N      ┌──────────────┐     N:1      ┌──────────┐
│  users   │─────────────►│  user_files  │─────────────►│ file_pool│
│          │              │              │              │          │
│ id       │              │ id           │              │ id       │
│ username │              │ user_id (FK) │              │ hash     │
│ password │              │ parent_id    │              │ size     │
│ email    │              │ file_id (FK) │              │ object_key│
│ total_   │              │ name         │              │ ref_count│
│  space   │              │ is_dir       │              │ mime_type│
│ used_    │              │ size         │              └──────────┘
│  space   │              │ path         │
└──────────┘              │ deleted_at   │
     │                    └──────────────┘
     │ 1:N                       │ 1:1
     ▼                           ▼
┌──────────┐              ┌──────────────┐
│  shares  │              │chunk_uploads │
│          │              │              │
│ id       │              │ id           │
│ user_id  │              │ upload_id    │
│ user_    │              │ user_id      │
│  file_id │              │ file_hash    │
│ share_   │              │ file_name    │
│  code    │              │ chunk_count  │
│ extract_ │              │ chunk_size   │
│  pwd     │              │ status       │
│ expire_at│              └──────────────┘
│ max_views│
│ view_    │
│  count   │
│ status   │
└──────────┘
```

### 8.2 关键索引设计

```sql
-- users 表
UNIQUE INDEX idx_username (username)    -- 登录查询
UNIQUE INDEX idx_email (email)          -- 邮箱唯一性

-- user_files 表
INDEX idx_user_id (user_id)             -- 按用户查文件
INDEX idx_parent_id (parent_id)         -- 按目录查子文件
INDEX idx_file_id (file_id)             -- 关联文件池
INDEX idx_deleted_at (deleted_at)       -- 软删除过滤

-- file_pool 表
UNIQUE INDEX idx_hash (hash)            -- 秒传查询（核心索引）

-- chunk_uploads 表
UNIQUE INDEX idx_upload_id (upload_id)  -- 分片上传查询

-- shares 表
UNIQUE INDEX idx_share_code (share_code) -- 分享码查询
INDEX idx_user_id (user_id)              -- 我的分享列表
```

### 8.3 自动建表（GORM AutoMigrate）

```go
// pkg/db/mysql.go
mysqlDB.AutoMigrate(
    &model.User{},
    &model.UserFile{},
    &model.FilePool{},
    &model.ChunkUpload{},
    &model.Share{},
)
```

GORM 的 `AutoMigrate` 会根据 struct 的 tag 自动创建/更新表结构，开发阶段非常方便。生产环境建议使用专门的数据库迁移工具（如 golang-migrate）。

---

## 9. 前后端交互与中间件

### 9.1 路由设计（RESTful 风格）

```go
// router/router.go
func Setup(r *gin.Engine) {
    r.Use(middleware.CORSMiddleware())  // 全局 CORS

    // 公开接口（无需登录）
    pub := r.Group("/api")
    {
        pub.POST("/user/register", userAPI.Register)
        pub.POST("/user/login", userAPI.Login)
        pub.POST("/share/access", shareAPI.Access)      // 访问分享
        pub.GET("/share/download/:code", shareAPI.Download) // 下载分享文件
    }

    // 需要登录的接口
    auth := r.Group("/api", middleware.AuthMiddleware())
    {
        auth.GET("/user/info", userAPI.Info)
        auth.POST("/file/mkdir", fileAPI.Mkdir)
        auth.GET("/file/list", fileAPI.List)
        // ... 其他需要鉴权的接口
    }
}
```

**设计要点：**
- 公开接口和鉴权接口通过不同的路由组区分
- 分享的访问和下载是公开的（任何人都可以通过分享链接访问）
- 中间件以洋葱模型执行：`CORS → Auth → Handler → Auth → CORS`

### 9.2 CORS 中间件

```go
func CORSMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Header("Access-Control-Allow-Origin", "*")
        c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
        c.Header("Access-Control-Allow-Headers", "Content-Type,Authorization")
        c.Header("Access-Control-Expose-Headers",
            "Content-Disposition,Content-Length,Accept-Ranges,Content-Range")

        // 预检请求直接返回 204
        if c.Request.Method == http.MethodOptions {
            c.AbortWithStatus(http.StatusNoContent)
            return
        }
        c.Next()
    }
}
```

**面试点：为什么需要 CORS？**
> 浏览器的同源策略（Same-Origin Policy）禁止前端 JS 访问不同源的 API。开发环境中前端运行在 `localhost:3000`，后端在 `localhost:8080`，端口不同属于跨域。CORS 头告诉浏览器"允许这个跨域请求"。`Expose-Headers` 特别重要——默认情况下前端 JS 无法读取 `Content-Disposition` 等响应头，必须显式暴露。

### 9.3 统一响应格式

```go
// pkg/resp/response.go
type Response struct {
    Code int         `json:"code"`          // 0=成功，非0=失败
    Msg  string      `json:"msg"`           // 提示信息
    Data interface{} `json:"data,omitempty"` // 业务数据（成功时返回）
}

// 成功
func OK(c *gin.Context, data interface{}) {
    c.JSON(200, Response{Code: 0, Msg: "success", Data: data})
}

// 业务失败（HTTP 200，但 code 非 0）
func Fail(c *gin.Context, code int, msg string) {
    c.JSON(200, Response{Code: code, Msg: msg})
}

// 未授权（HTTP 401）
func Unauthorized(c *gin.Context) {
    c.JSON(401, Response{Code: 401, Msg: "未登录或登录已过期"})
}
```

**设计哲学：**
- HTTP 状态码只用于表示"传输层"状态（200=请求到达了，401=未授权，400=参数错误）
- 业务状态码（code 字段）表示"业务层"状态（1001=用户名已存在，2001=文件夹已存在...）
- 前端拦截器统一处理：`code !== 0` 时弹出错误提示

---

## 10. Redis 的使用场景

### 10.1 本项目中 Redis 的四个用途

```
┌─────────────────────────────────────────────────────┐
│                    Redis 使用场景                     │
├─────────────────────────────────────────────────────┤
│                                                     │
│  1. 分片上传状态追踪                                  │
│     Key:  chunk:{upload_id}                         │
│     Type: Hash                                      │
│     Fields: total=20, chunk_0=1, chunk_1=1, ...     │
│     TTL:  24 hours                                  │
│     用途: 记录每个分片是否已上传，支持断点续传查询       │
│                                                     │
│  2. 合并互斥锁（防止重复合并）                         │
│     Key:  merge_lock:{upload_id}                    │
│     Type: String (SETNX)                            │
│     TTL:  10 minutes                                │
│     用途: 最后一批分片并发到达时只触发一次 mergeChunks  │
│                                                     │
│  3. 上传完成事件通知                                  │
│     Key:  upload_done:{upload_id}                   │
│     Type: String (JSON)                             │
│     Value: {"status":"done"} / {"status":"failed"}  │
│     TTL:  10 minutes                                │
│     用途: 前端轮询 GetUploadStatus 查询合并是否完成    │
│                                                     │
│  4. 连接健康检查                                      │
│     启动时 PING 检测 Redis 是否可用                   │
│                                                     │
└─────────────────────────────────────────────────────┘
```

### 10.2 为什么选择 Redis Hash 存储分片状态？

```
方案对比：

方案A: MySQL 存储每个分片状态
  chunk_status 表: (upload_id, chunk_index, status)
  问题: 100个分片 = 100条记录，每上传一片就 INSERT/UPDATE 一次
  性能: 毫秒级（磁盘IO）

方案B: Redis Hash（本项目采用）
  HSET chunk:{id} chunk_0 1
  HSET chunk:{id} chunk_1 1
  问题: Redis 重启会丢失（但可以通过扫描临时目录重建）
  性能: 微秒级（内存操作），快 1000 倍

方案C: Redis Bitmap
  SETBIT chunk:{id} 0 1
  SETBIT chunk:{id} 1 1
  优点: 更省内存（1个分片只占1bit）
  缺点: 不如 Hash 直观，本项目分片数不多，Hash 足够
```

---

## 11. 前端架构设计

### 11.1 技术栈与项目结构

```
web/src/
├── main.js          # 入口：注册 Vue/Pinia/Router/ElementPlus
├── App.vue          # 根组件（只有 <router-view />）
├── api/
│   ├── http.js      # Axios 实例（拦截器、baseURL、超时）
│   └── index.js     # 所有 API 函数（按模块分组）
├── router/
│   └── index.js     # 路由配置 + 导航守卫
├── stores/
│   └── user.js      # Pinia 用户状态（token、userInfo）
├── utils/
│   ├── format.js    # 格式化工具（文件大小、时间、图标）
│   └── uploader.js  # 分片上传核心逻辑
└── views/
    ├── Login.vue    # 登录/注册页
    ├── Layout.vue   # 主布局（顶栏+侧栏+内容区）
    ├── Files.vue    # 文件管理页（核心页面）
    ├── MyShare.vue  # 我的分享列表
    └── ShareAccess.vue  # 分享访问页（公开）
```

### 11.2 路由设计与导航守卫

```javascript
const routes = [
    { path: '/login', component: Login },
    {
        path: '/',
        component: Layout,
        redirect: '/files',
        meta: { requiresAuth: true },  // 需要登录
        children: [
            { path: 'files', component: Files },
            { path: 'share', component: MyShare },
        ],
    },
    { path: '/s/:code', component: ShareAccess },  // 公开分享页
]

// 全局前置守卫
router.beforeEach((to, from, next) => {
    const token = localStorage.getItem('token')
    if (to.meta.requiresAuth && !token) {
        next('/login')  // 未登录 → 跳转登录页
    } else {
        next()
    }
})
```

**路由结构：**
- `/login` — 公开，无需登录
- `/s/:code` — 公开，分享访问页
- `/files` 和 `/share` — 嵌套在 Layout 下，需要登录

### 11.3 状态管理（Pinia）

```javascript
export const useUserStore = defineStore('user', () => {
    const userInfo = ref(null)
    const token = ref(localStorage.getItem('token') || '')

    const setToken = (t) => {
        token.value = t
        localStorage.setItem('token', t)  // 持久化到 localStorage
    }

    const fetchUserInfo = async () => {
        const res = await getUserInfo()
        userInfo.value = res.data  // 包含 used_space, total_space 等
    }

    const spacePercent = () => {
        if (!userInfo.value) return 0
        return Math.round((userInfo.value.used_space / userInfo.value.total_space) * 100)
    }

    return { userInfo, token, setToken, fetchUserInfo, logout, spacePercent }
})
```

**面试点：为什么用 Pinia 而不是 Vuex？**
> Pinia 是 Vue 3 的官方推荐状态管理库，相比 Vuex 的优势：
> - 更简洁的 API（不需要 mutations）
> - 完整的 TypeScript 支持
> - 支持 Composition API 风格
> - 更好的代码分割（每个 store 独立）

### 11.4 文件下载的实现技巧

```javascript
const handleDownload = (row) => {
    const token = localStorage.getItem('token')
    const url = `/api/file/download/${row.id}`

    // 不能直接 window.open(url)，因为无法携带 Authorization Header
    // 解决方案：用 fetch 带 token 下载，转为 Blob URL
    fetch(url, { headers: { Authorization: `Bearer ${token}` } })
        .then(res => {
            if (!res.ok) throw new Error('下载失败')  // 检查 HTTP 状态码
            return res.blob()
        })
        .then(blob => {
            const blobUrl = URL.createObjectURL(blob)
            const a = document.createElement('a')
            a.href = blobUrl
            a.download = row.name  // 指定下载文件名
            a.click()
            URL.revokeObjectURL(blobUrl)  // 释放内存
        })
        .catch(() => ElMessage.error('下载失败'))
}
```

**为什么不能直接用 `<a href="/api/file/download/1">`？**
> 因为下载接口需要 JWT 鉴权，而 `<a>` 标签和 `window.open` 发起的请求无法自定义 Header。所以需要用 `fetch` 手动携带 Token，将响应转为 Blob，再通过动态创建 `<a>` 标签触发下载。

---

## 12. 面试高频问题与参考回答

### Q1: 请介绍一下你的网盘项目

> 这是一个基于 Go (Gin) + Vue 3 + MinIO 的全功能网盘系统。核心功能包括：用户注册登录（JWT 鉴权）、文件上传下载（支持分片上传和断点续传）、秒传（基于 MD5 文件去重）、文件夹管理（虚拟文件系统）、文件分享（链接+提取码+过期时间）。后端采用四层架构（API-Service-DAO-Model），数据存储使用 MySQL + Redis + MinIO 三件套。

### Q2: 秒传是怎么实现的？

> 秒传的核心是内容寻址存储。前端使用 SparkMD5 分片计算文件的 MD5 哈希值，然后发送给后端。后端在 file_pool 表中查询是否已存在相同哈希的文件。如果存在，说明之前已经有人上传过完全相同的文件，此时只需要增加引用计数并创建一条新的用户文件记录，无需重复上传文件内容。用户感知上就是"瞬间完成"。

### Q3: 分片上传和断点续传是怎么做的？

> 分片上传分为三个阶段：初始化（计算分片数、生成 uploadID、Redis 记录状态）→ 逐片上传（每片 5MB，保存到临时目录，Redis 标记已完成）→ 自动合并（最后一片上传完成后触发异步 goroutine 合并所有分片，校验 MD5，上传到 MinIO）。
>
> 断点续传的关键是：初始化时返回已上传的分片列表（从 Redis 读取），前端跳过这些分片，只上传缺失的部分。Redis Hash 结构天然适合这种"标记哪些片已完成"的场景。

### Q4: 为什么文件存储用 MinIO 而不是直接存本地？

> 三个原因：① 扩展性——MinIO 支持分布式部署，本地文件系统受限于单机磁盘；② 标准化——MinIO 兼容 S3 API，未来可以无缝迁移到 AWS S3 或其他云存储；③ 可靠性——MinIO 支持纠删码，数据有冗余保护，本地存储是单点故障。

### Q5: 数据库是怎么设计的？为什么要分 user_files 和 file_pool 两张表？

> 这是"元数据与内容分离"的设计。user_files 是虚拟文件系统，记录每个用户看到的文件目录结构（文件名、路径、父目录等）；file_pool 是物理文件池，按 MD5 去重存储，一个物理文件可以被多个用户文件引用。这种设计支持秒传（通过 hash 查重）、节省存储空间（相同文件只存一份）、用户操作不影响物理存储（重命名/移动只改 user_files）。

### Q6: JWT 鉴权的流程是什么？有什么优缺点？

> 登录时后端用 HS256 算法签发 JWT（包含 userID、过期时间），前端存储在 localStorage。每次请求通过 Axios 拦截器自动在 Header 中携带 `Bearer {token}`。后端 Gin 中间件解析验证 Token，将用户信息注入 Context。
>
> 优点：无状态，不需要服务端存储 session，天然支持分布式。缺点：无法主动失效（除非引入 Redis 黑名单），Token 泄露后在过期前一直有效。

### Q7: Redis 在项目中的作用是什么？

> 主要用于分片上传的状态管理，共三处：① Hash 结构记录每个分片是否已上传完成，支持断点续传查询；② SETNX 实现合并互斥锁——当最后几片并发到达时，只有第一个抢到锁的 goroutine 才触发 mergeChunks，防止重复合并；③ String 存储上传完成/失败事件，前端轮询 GetUploadStatus 接口获取合并结果。选择 Redis 而不是 MySQL 是因为这些都是高频读写的临时数据，Redis 的内存操作比 MySQL 的磁盘 IO 快几个数量级。

### Q8: 文件分享的安全性是怎么保证的？

> 四重保护：① 分享码使用 crypto/rand 密码学安全随机数生成，不可预测；② 可选的提取码机制，防止链接泄露后被随意访问；③ 过期时间限制分享的生命周期；④ 最大访问次数限制防止被大量传播。用户还可以随时取消分享。

### Q9: 前端大文件上传时如何避免内存溢出？

> 两个关键技术：① MD5 计算使用 SparkMD5 的增量模式，每次只读取 5MB 到内存，计算完立即释放；② 分片上传使用 `File.slice(start, end)` 切割文件，浏览器不会将整个文件加载到内存，而是按需读取对应的字节范围。所以无论文件多大，内存占用始终在 5MB 左右。

### Q10: 如果要把这个项目改造成微服务架构，你会怎么拆？

> 可以拆为四个服务：
> - auth-service：用户注册登录、JWT 签发验证
> - file-meta-service：文件元数据管理（虚拟文件系统、文件池）
> - transfer-service：上传下载（分片管理、MinIO 交互），可水平扩展
> - share-service：分享管理
>
> 服务间通过 gRPC 通信，引入消息队列（如 RabbitMQ）解耦分片合并等异步任务，使用 API Gateway 统一入口和鉴权。

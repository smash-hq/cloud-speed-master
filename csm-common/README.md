# CSM Common (通用包)

## 简介

为所有微服务提供标准化的底层工具封装，确保技术栈统一。

**定位：** 纯依赖库，不包含任何业务逻辑、数据库操作或框架特定代码。

---

## 核心组件

### 1. Logger (日志组件)

基于 zap 的高性能结构化日志库，**支持自动初始化**。

**功能特性:**

- ✅ 自动初始化（无需手动调用 Init）
- ✅ 支持多级别日志 (Debug, Info, Warn, Error, DPanic, Panic, Fatal)
- ✅ 自定义时间格式和 JSON 编码器
- ✅ 自动添加调用者信息和堆栈追踪
- ✅ 线程安全（sync.Once 保证单次初始化）

**配置说明:**

| 字段         | 类型     | 说明                         | 默认值    |
|------------|--------|----------------------------|--------|
| Level      | string | 日志级别：debug/info/warn/error | "info" |
| Filename   | string | 日志文件路径（空表示 stdout）         | ""     |
| MaxSize    | int    | 单个文件最大大小 (MB)              | -      |
| MaxBackups | int    | 保留旧文件的最大数量                 | -      |
| MaxAge     | int    | 文件保留天数                     | -      |
| Compress   | bool   | 是否压缩                       | false  |

---

### 2. Response (通用响应)

统一的 HTTP 响应格式封装。

**功能特性:**

- 标准化响应格式：`{code, message, data}`
- 预定义常用错误码
- 支持分页响应
- 便捷的成功/失败响应方法
- 自动识别 errorx 错误类型

---

### 3. DB (数据库组件)

基于 GORM v2 的数据库连接管理，**支持多服务配置不同的数据库**。

**功能特性:**

- ✅ 自动初始化数据库连接
- ✅ 支持 PostgreSQL（MySQL 待实现）
- ✅ 连接池管理（MaxOpen, MaxIdle, MaxLife）
- ✅ 自动创建不存在的数据库
- ✅ 支持按服务名选择不同数据库

**配置说明:**

```yaml
db:
  driver: "postgres"      # 数据库类型：postgres, mysql
  dsn: "postgres://user:pass@localhost:5432/mydb?sslmode=disable"
  max_open: 100           # 最大打开连接数
  max_idle: 10            # 最大空闲连接数
  max_life: 3600          # 连接最大生命周期（秒）
```

**使用示例:**

```go
import (
    "csm-common/db"
    "csm-common/global"
)

// 初始化
db.InitDB()
defer db.CloseDB()

// 使用默认连接
global.CSMDB.Where("id = ?", 1).First(&user)

// 自动迁移表结构
db.AutoMigrate(&User{}, &Order{}...)
```

---

### 4. Redis (缓存组件) **[NEW]**

基于 go-redis v9 的 Redis 客户端封装，**每个微服务独立配置自己的 Redis DB**。

**功能特性:**

- ✅ 自动初始化 Redis 连接
- ✅ 连接池管理（PoolSize, MinIdle）
- ✅ 超时控制（DialTimeout, ReadTimeout, WriteTimeout）
- ✅ **每个服务独立配置 DB 编号（数据隔离）**
- ✅ 健康检查支持

**配置说明:**

```yaml
redis:
  host: "localhost"
  port: "6379"
  password: ""              # 可选
  db: 0                     # 【重要】当前服务使用的 Redis DB 编号（0-15）
  pool_size: 100            # 连接池大小
  min_idle: 10              # 最小空闲连接数
  dial_timeout: 5           # 连接超时（秒）
  read_timeout: 3           # 读取超时（秒）
  write_timeout: 3          # 写入超时（秒）
```

**使用示例:**

```go
import (
"csm_ctx"
    "csm-common/db_redis"
    "time"
)

ctx := context.Background()

// 初始化（每个微服务根据自己的配置初始化自己的 Redis DB）
db_redis.InitRedis(ctx)
defer db_redis.CloseRedis(ctx)

// 获取 Redis 客户端（直接使用配置的 DB）
client := db_redis.GetRedis()
client.Set(ctx, "key", "value", time.Hour)

// 健康检查
if err := db_redis.HealthCheck(ctx); err != nil {
    log.Fatal("Redis health check failed", err)
}
```

**设计说明：**

- ✅ **每个微服务独立配置** - 每个服务有自己的 application.yaml，自己配置 `redis.db`
- ✅ **数据隔离** - User Service 配置 `db: 0`，Billing Service 配置 `db: 1`，互不干扰
- ✅ **简单直接** - 不需要统一管理所有服务的 DB 映射，各服务自己决定
- ✅ **灵活性强** - 可以随时修改某个服务的 DB 配置，不影响其他服务

---

## 在微服务中引用

```go
// 在微服务的 go.mod 中
require csm-common v0.1.0

// 开发时使用本地路径
replace csm-common = >../csm-common
```

---

## 设计原则

1. **无依赖**: 不依赖任何数据库、缓存、消息队列等具体实现
2. **自动初始化**: Logger 组件支持零配置自动初始化
3. **框架无关**: 不包含特定框架（如 Gin、gRPC）的绑定代码
4. **通用性**: 只提供通用的工具和组件，由各微服务自行组合使用
5. **轻量级**: 保持最小依赖集，避免引入不必要的第三方库

---

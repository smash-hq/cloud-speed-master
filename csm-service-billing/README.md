# CSM Billing Service

## 简介

云平台最核心的商业化引擎，处理金钱相关的逻辑。

## 功能特性

- **余额管理**: 查询用户余额、余额详情（包含统计信息）
- **订单系统**: 创建订单、查询订单、列出订单
- **扣费系统**: 实时扣费、扣款记录查询
- **充值系统**: 支持多渠道充值（支付宝、微信、银行转账）
- **退款系统**: 订单退款处理
- **交易流水**: 完整的交易流水记录

## 目录结构

```
csm-service-billing/
├── cmd/
│   └── main.go              # 主程序入口
├── config/
│   └── config.go            # 配置加载
├── internal/
│   ├── model/
│   │   ├── db.go            # 数据库初始化
│   │   └── models.go        # 数据模型
│   └── service/
│       ├── billing.go       # 计费服务实现
│       └── utils.go         # 工具函数
├── database/
│   └── migration.sql        # 数据库迁移脚本
├── application.yaml         # 配置文件
└── go.mod
```

## 数据库设计

### 用户余额表 (user_balance)

- id: 主键
- user_id: 用户 ID（唯一索引）
- balance: 余额（分）
- frozen_balance: 冻结余额（分）
- currency: 货币类型（CNY, USD）
- version: 乐观锁版本号

### 用户订单表 (user_order)

- id: 主键
- user_id: 用户 ID
- order_no: 订单号（唯一）
- amount: 金额（分）
- status: 状态（0:待支付，1:已支付，2:已取消，3:退款）
- description: 订单描述
- paid_at: 支付时间
- product_type: 产品类型
- product_id: 产品 ID

### 扣款记录表 (deduction_record)

- id: 主键
- user_id: 用户 ID
- amount: 扣款金额（分）
- business_type: 业务类型（compute, storage, network）
- resource_id: 关联资源 ID
- order_no: 关联订单号
- description: 扣款描述
- status: 状态（0:处理中，1:成功，2:失败）
- finished_at: 完成时间

### 交易流水表 (transaction)

- id: 主键
- user_id: 用户 ID
- amount: 金额（正数为收入，负数为支出）
- type: 类型（recharge, deduction, refund, transfer）
- business_type: 业务类型
- order_no: 关联订单号
- description: 交易描述
- balance_before: 交易前余额
- balance_after: 交易后余额
- status: 状态

### 充值记录表 (recharge_record)

- id: 主键
- user_id: 用户 ID
- amount: 充值金额（分）
- channel: 充值渠道（alipay, wechat, bank_transfer）
- transaction_no: 第三方交易号
- status: 状态
- processed_at: 处理时间

### 退款记录表 (refund_record)

- id: 主键
- user_id: 用户 ID
- order_id: 原订单 ID
- order_no: 原订单号
- refund_amount: 退款金额（分）
- reason: 退款原因
- status: 状态
- processed_at: 处理时间

## 配置

### 配置文件 (application.yaml)

服务启动时会从当前目录加载 `application.yaml` 配置文件：

**PostgreSQL 配置示例：**

```yaml
# gRPC 服务配置
grpc_port: 50053

# 数据库配置
db:
  driver: postgres
  dsn: "host=pgsql-server port=5432  user=postgres password=your_password dbname=csm_billing sslmode=disable TimeZone=Asia/Shanghai"
  max_open: 100        # 最大打开连接数
  max_idle: 10         # 最大空闲连接数
  max_life: 3600       # 连接最大生命周期（秒）
```

**MySQL 配置示例：**

```yaml
db:
  driver: mysql
  dsn: "root:password@tcp(127.0.0.1:3306)/csm_billing?charset=utf8mb4&parseTime=True&loc=Local"
```

### 命令行参数

可以通过 `-config` 参数指定配置文件路径：

```bash
go run ./cmd -config /path/to/config.yaml
```

如果未指定配置文件或配置文件不存在，服务将使用默认配置。

## 运行服务

```bash
cd csm-service-billing

# 安装依赖
go mod tidy

# 运行服务
go run ./cmd
```

服务启动后:

- gRPC 端口：50053

## 自动建库建表

服务启动时会自动执行以下操作：

1. **检查数据库是否存在**：如果 `csm_billing` 数据库不存在，会自动创建
2. **创建数据库表**：使用 GORM 的 AutoMigrate 功能创建所有必需的表

只需确保 MySQL 服务器可访问，无需手动执行 SQL 脚本。

## API 使用示例

### 1. 查询余额

```go
conn, _ := grpc.Dial("localhost:50053", grpc.WithTransportCredentials(insecure.NewCredentials()))
defer conn.Close()

client := pb.NewBillingServiceClient(conn)

resp, err := client.GetBalance(ctx, &pb.GetBalanceRequest{
    UserId: 1,
})
```

### 2. 查询余额详情

```go
resp, err := client.GetBalanceDetail(ctx, &pb.GetBalanceDetailRequest{
    UserId: 1,
})
// resp.Detail.TotalRecharge - 累计充值
// resp.Detail.TotalConsumption - 累计消费
// resp.Detail.TodayConsumption - 今日消费
// resp.Detail.MonthConsumption - 本月消费
```

### 3. 创建订单

```go
resp, err := client.CreateOrder(ctx, &pb.CreateOrderRequest{
    UserId:      1,
    Amount:      9900, // 99 元
    Description: "购买云服务器",
    ProductType: "compute",
    ProductId:   1001,
})
```

### 4. 扣费

```go
resp, err := client.Charge(ctx, &pb.ChargeRequest{
    UserId:   1,
    OrderId:  order.Id,
    OrderNo:  order.OrderNo,
})
```

### 5. 充值

```go
resp, err := client.Recharge(ctx, &pb.RechargeRequest{
    UserId:        1,
    Amount:        100000, // 1000 元
    Channel:       "alipay",
    TransactionNo: "ALI20240101123456",
})
```

### 6. 查询扣款记录

```go
resp, err := client.ListDeductions(ctx, &pb.ListDeductionsRequest{
    UserId:       1,
    BusinessType: "compute",
    Status:       1,
    Pagination: &pb.PaginationRequest{
        Page:     1,
        PageSize: 10,
    },
})
```

### 7. 查询交易流水

```go
resp, err := client.ListTransactions(ctx, &pb.ListTransactionsRequest{
UserId: 1,
Type:   "recharge",
Pagination: &pb.PaginationRequest{
Page:     1,
PageSize: 10,
},
})
```

## 架构说明

```
┌─────────────┐     gRPC      ┌──────────────────┐
│   Gateway   │ ◄──────────►  │  Billing Service │
│  Console    │               │   (gRPC: 50053)  │
└─────────────┘               └──────────────────┘
                                      │
                                      │
                                      ▼
                               ┌─────────────┐
                               │   MySQL     │
                               │  Database   │
                               └─────────────┘
```

## 核心特性

### 1. 事务原子性

- 使用数据库事务保证扣费、充值、退款的原子性
- 使用悲观锁（SELECT FOR UPDATE）防止并发下的余额超扣

### 2. 乐观锁机制

- 用户余额表使用 version 字段实现乐观锁
- 防止并发更新导致的数据不一致

### 3. 完整的审计日志

- 所有资金变动都有对应的交易流水记录
- 记录交易前后的余额，便于对账和排查问题

### 4. 幂等性设计

- 订单号唯一，防止重复扣费
- 充值记录使用第三方交易号，防止重复充值

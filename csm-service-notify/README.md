# CSM Notify Service

通知服务，提供短信、邮件通知功能（gRPC 接口）。

## 功能特性

- **邮件通知**: 使用 Google Gmail SMTP 服务发送邮件
- **短信通知**: 集成 Google Firebase SMS（演示模式）
- **站内信**: 系统内部消息通知和存储

## 目录结构

```
csm-service-notify/
├── cmd/
│   └── main.go              # 主程序入口
├── internal/
│   └── service/
│       ├── email.go         # 邮件服务 (Gmail)
│       ├── sms.go           # 短信服务 (Firebase)
│       └── notify.go        # 通知服务实现
└── go.mod
```

## 配置

### 环境变量

```bash
# Gmail 配置
export GMAIL_USERNAME=your-email@gmail.com
export GMAIL_PASSWORD=your-app-password  # 应用专用密码，不是登录密码
```

### Gmail 应用专用密码获取步骤

1. 启用两步验证：https://myaccount.google.com/security
2. 生成应用专用密码：https://myaccount.google.com/apppasswords
3. 选择"邮件"和你的设备
4. 复制生成的 16 位密码

## 运行服务

```bash
cd csm-service-notify

# 设置环境变量
export GMAIL_USERNAME=your-email@gmail.com
export GMAIL_PASSWORD=your-app-password

# 运行服务
go run ./cmd
```

服务启动后:

- gRPC 端口：50052

## API 使用示例

### 1. 发送邮件

```go
conn, _ := grpc.Dial("localhost:50052", grpc.WithTransportCredentials(insecure.NewCredentials()))
defer conn.Close()

client := pb.NewNotifyServiceClient(conn)

resp, err := client.SendEmail(ctx, &pb.SendEmailRequest{
UserId:  1,
Email:   "user@example.com",
Type:    pb.EmailType_EMAIL_TYPE_NOTIFY,
Subject: "测试邮件",
Body:    "这是一封测试邮件的内容",
IsHtml:  false,
})
```

### 2. 发送短信验证码

```go
resp, err := client.SendSms(ctx, &pb.SendSmsRequest{
UserId: 1,
Phone:  "13800138000",
Type:   pb.SmsType_SMS_TYPE_VERIFY_CODE,
Params: map[string]string{"code": "123456"},
})
```

### 3. 发送站内信

```go
resp, err := client.SendInternalMessage(ctx, &pb.SendInternalMessageRequest{
UserId:  1,
Title:   "系统通知",
Content: "您的资源已准备就绪",
Type:    pb.InternalMessageType_MESSAGE_TYPE_SYSTEM,
})
```

## HTTP API 接口（通过 gateway-console）

gateway-console 提供了 HTTP 接口来调用通知服务：

### 发送短信

```bash
curl -X POST http://localhost:8080/api/notify/sms \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "phone": "13800138000",
    "type": "verify_code",
    "code": "123456"
  }'
```

### 发送邮件

```bash
curl -X POST http://localhost:8080/api/notify/email \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "email": "user@example.com",
    "type": "notify",
    "subject": "测试邮件",
    "body": "邮件内容",
    "is_html": false
  }'
```

### 发送站内信

```bash
curl -X POST http://localhost:8080/api/notify/internal \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "title": "系统通知",
    "content": "您的资源已准备就绪",
    "type": "system"
  }'
```

### 列出站内信

```bash
curl -X GET "http://localhost:8080/api/notify/internal?user_id=1&page=1&page_size=10"
```

## 架构说明

```
┌─────────────┐     gRPC      ┌──────────────────┐
│   Gateway   │ ◄──────────►  │  Notify Service  │
│  Console    │               │   (gRPC: 50052)  │
└─────────────┘
```

- **Notify Service**: 只负责 gRPC 接口，提供邮件、短信发送能力

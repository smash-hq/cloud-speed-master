# CSM Protocol (契约中心)

## 简介

CSM 平台的单一事实来源 (Single Source of Truth)，存放所有微服务的 gRPC IDL 定义。

## 目录结构

```
csm-protocol/
├── proto/               # .proto 源文件定义
│   ├── common.proto     # 通用消息定义
│   ├── user.proto       # 用户服务定义
│   ├── billing.proto    # 计费服务定义
│   ├── notify.proto     # 通知服务定义
│   └── resource.proto   # 资源服务定义
├── pb/                  # 自动生成的 Go 代码（由 make gen 生成）
├── Makefile             # 代码生成脚本
├── go.mod
└── README.md
```

## 快速开始

### 1. 安装依赖工具

**方式一：使用 Makefile（推荐）**

```bash
make install-tools
```

**方式二：手动安装**

```bash
# 安装 protoc-gen-go
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.31.0

# 安装 protoc-gen-go-grpc
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.3.0

# 安装 protoc（protobuf 编译器）
# macOS
brew install protobuf

# Ubuntu/Debian
apt-get install -y protobuf-compiler

# Windows
# 从 https://github.com/protocolbuffers/protobuf/releases 下载并安装
```

### 2. 生成 Go 代码

```bash
# 检查工具并生成代码
make gen

# 或只生成代码（假设工具已安装）
make
```

### 3. 验证生成

```bash
ls pb/
# 应该看到：
# common.pb.go
# user.pb.go
# user_grpc.pb.go
# billing.pb.go
# billing_grpc.pb.go
# ...
```

## 使用流程

### 开发新服务

1. **在 proto/ 下添加新的 .proto 文件**

```protobuf
// proto/product.proto
syntax = "proto3";
package csm.product;
option go_package = "csm-protocol/pb";

service ProductService {
  rpc GetProduct(GetProductRequest) returns (GetProductResponse);
}

message Product {
  int64 id = 1;
  string name = 2;
}

message GetProductRequest {
  int64 product_id = 1;
}

message GetProductResponse {
  Product product = 1;
}
```

2. **运行 make gen 生成代码**

```bash
make gen
```

3. **提交代码并打 Tag**

```bash
git add .
git commit -m "Add product service definition"
git tag v1.1.0
git push origin v1.1.0
```

4. **在其他微服务中引用**

```bash
# 在 csm-service-product 的 go.mod 中
require github.com/cloud-speed/csm-protocol v1.1.0
```

### 修改现有定义

```bash
# 1. 修改 proto 文件
vim proto/user.proto

# 2. 重新生成代码
make gen

# 3. 验证变更
git diff pb/

# 4. 提交并更新版本号
git add .
git commit -m "Update user service: add phone field"
git tag v1.1.1
git push origin v1.1.1
```

## Makefile 命令说明

| 命令                   | 说明            |
|----------------------|---------------|
| `make` 或 `make all`  | 检查工具并生成代码（默认） |
| `make gen`           | 生成 Go 代码      |
| `make clean`         | 清理生成的代码       |
| `make install-tools` | 安装必要的工具       |
| `make check-tools`   | 检查工具是否已安装     |
| `make lint`          | 验证 proto 文件语法 |
| `make format`        | 格式化 proto 文件  |
| `make help`          | 显示帮助信息        |

## Proto 文件规范

### 包命名

- 格式：`csm.<service>`
- 示例：`csm.user`, `csm.billing`

### Go 包路径

- 统一使用：`github.com/cloud-speed/csm-protocol/pb`

### 消息命名

- 使用 PascalCase（大驼峰）
- 示例：`User`, `GetUserRequest`

### 字段命名

- 使用 snake_case（小写下划线）
- 示例：`user_id`, `created_at`

### 服务命名

- 使用 PascalCase，以 Service 结尾
- 示例：`UserService`, `BillingService`

### RPC 方法命名

- 使用 PascalCase
- 使用动词开头：Get, Create, Update, Delete, List
- 示例：`GetUser`, `CreateOrder`

## 版本管理

### 语义化版本 (SemVer)

- **MAJOR.MINOR.PATCH** (e.g., `v1.1.0`)
- **MAJOR**: 不兼容的 API 变更
- **MINOR**: 向后兼容的功能新增
- **PATCH**: 向后兼容的问题修正

### 版本更新指南

```bash
# 查看当前版本
git describe --tags

# 打新版本标签
git tag v1.2.0

# 推送标签
git push origin v1.2.0

# 删除标签（如果需要）
git tag -d v1.2.0
git push origin :refs/tags/v1.2.0
```

## 在各微服务中使用

```go
package main

import (
	"google.golang.org/grpc"

	pb "csm-protocol/pb"
)

func main() {
	// 连接 gRPC 服务
	conn, err := grpc.Dial("localhost:9090", grpc.WithInsecure())
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	// 创建客户端
	client := pb.NewUserServiceClient(conn)

	// 调用 RPC 方法
	resp, err := client.GetUser(context.Background(), &pb.GetUserRequest{
		UserId: 123,
	})
	if err != nil {
		panic(err)
	}

	// 使用响应
	println(resp.User.Name)
}
```

## 常见问题

### Q: 为什么生成的代码要提交到 Git？

A: 方便其他服务直接通过 `go get` 引用，无需每个开发者都安装 protoc。

### Q: 如何查看生成的代码？

A: 查看 `pb/` 目录下的 `.pb.go` 和 `_grpc.pb.go` 文件。

### Q: 如何添加新的服务定义？

A: 在 `proto/` 下创建新的 `.proto` 文件，然后运行 `make gen`。

### Q: 版本冲突怎么办？

A: 使用 `go get -u github.com/cloud-speed/csm-protocol@latest` 更新到最新版本。

## 相关文档

- [Protocol Buffers 官方文档](https://developers.google.com/protocol-buffers)
- [gRPC Go 官方文档](https://grpc.io/docs/languages/go/)
- [Protobuf Go 语言风格指南](https://developers.google.com/protocol-buffers/docs/style)

# CSM Gateway (Admin/Console)

## 简介

平台的流量入口，负责将 RESTful 请求转换为内部 gRPC 调用。

## 职责

- **Auth**: Console 对接用户 JWT，Admin 对接 LDAP/OA。
- **Limit**: 基于 Redis 的分布式频率限制。
- **Swagger**: 自动生成面向前端的接口文档。

## 运行

`go run cmd/main.go --config=configs/config.yaml`
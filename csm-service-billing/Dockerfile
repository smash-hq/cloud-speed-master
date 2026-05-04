# --- 构建阶段 ---
FROM registry.cn-chengdu.aliyuncs.com/senvicrush/go:1.26 as builder

LABEL MAINTAINER="smash.qi.huang@gmail.com"

WORKDIR /app

# 设置环境变量
ENV GOPROXY=https://goproxy.cn,direct
ENV GO111MODULE=on
ENV CGO_ENABLED=0

# 1. 复制所有相关的本地模块（确保上下文包含这些目录）
COPY csm-common/ ./csm-common/
COPY csm-protocol/ ./csm-protocol/
COPY csm-service-billing/ ./csm-service-billing/

# 2. 进入主程序目录
WORKDIR /app/csm-service-billing

# 3. 下载依赖
RUN go mod download

# 4. 构建二进制文件
RUN go build -o /app/server ./cmd/main.go

# --- 运行阶段 ---
FROM registry.cn-chengdu.aliyuncs.com/senvicrush/alpine:latest as runtime

LABEL MAINTAINER="smash.qi.huang@gmail.com"

# --- 核心修改点：增加时区支持 ---
# 安装 tzdata 软件包并设置默认时区环境变量
RUN apk add --no-cache tzdata
ENV TZ=Asia/Shanghai

# 创建非 root 用户提高安全性
RUN adduser -D -s /bin/sh appuser

WORKDIR /home/app

# 从 builder 阶段复制可执行文件和配置文件
COPY --from=builder /app/server .
COPY --from=builder /app/csm-service-billing/application.yaml .

# 权限处理
RUN chown -R appuser:appuser /home/app && chmod +x server

USER appuser

# Billing 服务通常作为 gRPC Server 运行，暴露 50051
EXPOSE 50053

CMD ["./server"]
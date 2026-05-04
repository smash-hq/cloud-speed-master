# --- 构建阶段 ---
FROM registry.cn-chengdu.aliyuncs.com/senvicrush/go:1.26 as builder

LABEL MAINTAINER="smash.qi.huang@gmail.com"

WORKDIR /app

# 设置环境变量
ENV GOPROXY=https://goproxy.cn,direct
ENV GO111MODULE=on
ENV CGO_ENABLED=0

# 1. 复制所有相关的本地模块
COPY csm-common/ ./csm-common/
COPY csm-protocol/ ./csm-protocol/
COPY csm-gateway-console/ ./csm-gateway-console/

# 2. 进入主程序目录
WORKDIR /app/csm-gateway-console

# 3. 下载依赖
# 此时 go.mod 中的 replace ../csm-common 会正确指向 /app/csm-common
RUN go mod download

# 4. 构建二进制文件
RUN go build -o /app/server ./cmd/main.go

# --- 运行阶段 ---
FROM registry.cn-chengdu.aliyuncs.com/senvicrush/alpine:latest as runtime

LABEL MAINTAINER="smash.qi.huang@gmail.com"

# 安装 tzdata 软件包并设置默认时区环境变量
RUN apk add --no-cache tzdata && \
    ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
    echo "Asia/Shanghai" > /etc/timezone
ENV TZ=Asia/Shanghai

# 创建非 root 用户提高安全性
RUN adduser -D -s /bin/sh appuser

WORKDIR /home/app

# 从 builder 阶段复制可执行文件和配置文件
COPY --from=builder /app/server .
COPY --from=builder /app/csm-gateway-console/application.yaml .

# 权限处理
RUN chown -R appuser:appuser /home/app && chmod +x server

USER appuser

EXPOSE 8080

CMD ["./server"]
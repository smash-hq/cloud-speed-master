# CSM Gateway Console Makefile
# 用于构建、测试和生成文档

.PHONY: all build clean swagger swagger-gen help run

# 变量定义
BINARY_NAME := console.exe
GO := go
SWAG := swag
BUILD_DIR := ./build

# 默认目标
all: build

# 构建可执行文件
build:
	@echo "Building $(BINARY_NAME)..."
	$(GO) build -o $(BINARY_NAME) ./cmd
	@echo "Build completed!"

# 清理构建文件
clean:
	@echo "Cleaning build artifacts..."
	rm -f $(BINARY_NAME)
	rm -rf $(BUILD_DIR)
	@echo "Clean completed!"

# 生成 Swagger 文档
swagger: swagger-gen
	@echo "Swagger documentation generated in docs/"

swagger-gen:
	@echo "Generating Swagger documentation..."
	swag init --parseDependency --parseInternal --dir ./cmd,./internal/handler
	@echo "Swagger generation completed!"

# 运行服务（开发模式）
run: build
	@echo "Starting server in development mode..."
	./$(BINARY_NAME) -config ./application.yaml

# 运行服务（生产模式）
run-prod: build
	@echo "Starting server in production mode..."
	GIN_MODE=release ./$(BINARY_NAME) -config ./application.yaml

# 格式化代码
fmt:
	@echo "Formatting code..."
	go fmt ./...
	@echo "Formatting completed!"

# 代码检查
lint:
	@echo "Running linter..."
	golangci-lint run
	@echo "Linting completed!"

# 运行测试
test:
	@echo "Running tests..."
	go test -v ./...
	@echo "Tests completed!"

# 安装依赖
deps:
	@echo "Installing dependencies..."
	go mod tidy
	@echo "Dependencies installed!"

# 显示帮助信息
help:
	@echo "CSM Gateway Console Makefile"
	@echo ""
	@echo "Usage:"
	@echo "  make          - Build the executable (default)"
	@echo "  make build    - Build the executable"
	@echo "  make clean    - Remove build artifacts"
	@echo "  make swagger  - Generate Swagger documentation"
	@echo "  make run      - Run the server in development mode"
	@echo "  make run-prod - Run the server in production mode"
	@echo "  make fmt      - Format Go code"
	@echo "  make lint     - Run linter"
	@echo "  make test     - Run tests"
	@echo "  make deps     - Install dependencies"
	@echo "  make help     - Show this help message"
	@echo ""
	@echo "Quick Start:"
	@echo "  1. make deps      # Install dependencies"
	@echo "  2. make swagger   # Generate Swagger docs"
	@echo "  3. make build     # Build executable"
	@echo "  4. make run       # Start server"
	@echo "  5. Open http://localhost:8080/swagger/index.html"

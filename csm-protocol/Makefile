# CSM Protocol Makefile
# 用于生成 gRPC Go 代码

# 变量定义
PROTO_DIR := proto
PB_DIR := pb

# 所有 proto 文件（用于 gen 目标）
PROTO_FILES := $(wildcard $(PROTO_DIR)/*.proto)

# resource 域：resource.proto 及所有 resource_*.proto
RESOURCE_PROTO_FILES := $(wildcard $(PROTO_DIR)/resource*.proto)

# user 域：user.proto 及所有 user_*.proto
USER_PROTO_FILES := $(wildcard $(PROTO_DIR)/user*.proto)

# Go 包路径
GO_PACKAGE := github.com/cloud-speed/csm-protocol/$(PB_DIR)

# 工具版本
PROTOC_VERSION := 29.2
PROTOC_GEN_GO_VERSION := 1.36.1
PROTOC_GEN_GO_GRPC_VERSION := 1.5.1

.PHONY: all gen clean check-tools help notify billing user resource


# 生成单个 proto 文件的辅助函数
define gen_proto
	@echo "  Processing $(1)..."; \
	protoc \
		-I=$(PROTO_DIR) \
		--go_out=$(PB_DIR) \
		--go_opt=paths=source_relative \
		--go-grpc_out=$(PB_DIR) \
		--go-grpc_opt=paths=source_relative \
		$(1);
endef

# 默认目标
all: check-tools gen


# 生成所有 proto 文件
gen: check-tools
	@echo "Generating Go code from all proto files..."
	@for proto in $(PROTO_FILES); do \
		echo "  Processing $$proto..."; \
		protoc \
			-I=$(PROTO_DIR) \
			--go_out=$(PB_DIR) \
			--go_opt=paths=source_relative \
			--go-grpc_out=$(PB_DIR) \
			--go-grpc_opt=paths=source_relative \
			$$proto; \
	done
	@echo "Code generation completed!"
	@echo "Generated files are in $(PB_DIR)/"


# 生成 notify proto
notify: check-tools
	@echo "Generating Go code from notify.proto..."
	$(call gen_proto,$(PROTO_DIR)/notify.proto)
	@echo "Notify proto generation completed!"

# 生成 billing proto
billing: check-tools
	@echo "Generating Go code from billing.proto..."
	$(call gen_proto,$(PROTO_DIR)/billing.proto)
	@echo "Billing proto generation completed!"

# 生成所有 user 域 proto（user.proto + user_*.proto）
# 新增 user_*.proto 时无需修改 Makefile，自动纳入编译
user: check-tools
	@echo "Generating Go code from all user proto files..."
	@for proto in $(USER_PROTO_FILES); do \
		echo "  Processing $$proto..."; \
		protoc \
			-I=$(PROTO_DIR) \
			--go_out=$(PB_DIR) \
			--go_opt=paths=source_relative \
			--go-grpc_out=$(PB_DIR) \
			--go-grpc_opt=paths=source_relative \
			$$proto; \
	done
	@echo "User proto generation completed!"

# 生成所有 resource 域 proto（resource.proto + resource_*.proto）
# 新增 resource_driver_*.proto 时无需修改 Makefile，自动纳入编译
resource: check-tools
	@echo "Generating Go code from all resource proto files..."
	@for proto in $(RESOURCE_PROTO_FILES); do \
		echo "  Processing $$proto..."; \
		protoc \
			-I=$(PROTO_DIR) \
			--go_out=$(PB_DIR) \
			--go_opt=paths=source_relative \
			--go-grpc_out=$(PB_DIR) \
			--go-grpc_opt=paths=source_relative \
			$$proto; \
	done
	@echo "Resource proto generation completed!"

# 清理所有生成的文件
clean:
	@echo "Cleaning generated files..."
	rm -f $(PB_DIR)/*.pb.go $(PB_DIR)/*_grpc.pb.go
	@echo "Clean completed!"

# 清理所有 resource 域生成的文件
clean-resource:
	@echo "Cleaning resource generated files..."
	rm -f $(PB_DIR)/resource*.pb.go $(PB_DIR)/resource*_grpc.pb.go
	@echo "Clean resource completed!"

# 清理单个服务生成的文件
clean-notify:
	@echo "Cleaning notify generated files..."
	rm -f $(PB_DIR)/notify.pb.go $(PB_DIR)/notify_grpc.pb.go
	@echo "Clean notify completed!"

clean-billing:
	@echo "Cleaning billing generated files..."
	rm -f $(PB_DIR)/billing.pb.go $(PB_DIR)/billing_grpc.pb.go
	@echo "Clean billing completed!"

clean-user:
	@echo "Cleaning user generated files..."
	rm -f $(PB_DIR)/user*.pb.go $(PB_DIR)/user*_grpc.pb.go
	@echo "Clean user completed!"

# 显示帮助信息
help:
	@echo "CSM Protocol Makefile"
	@echo ""
	@echo "Usage:"
	@echo "  make gen       - Generate Go code from all proto files"
	@echo "  make notify    - Generate Go code from notify.proto"
	@echo "  make billing   - Generate Go code from billing.proto"
	@echo "  make user      - Generate Go code from user.proto + all user_*.proto"
	@echo "                   (自动包含 user_role, user_policy, user_group, etc.)"
	@echo "  make resource  - Generate Go code from resource.proto + all resource_*.proto"
	@echo "                   (自动包含 resource_driver_vendor, resource_driver_cdn, etc.)"
	@echo "  make clean          - Clean all generated files"
	@echo "  make clean-resource - Clean all resource generated files"
	@echo "  make clean-notify   - Clean notify generated files"
	@echo "  make clean-billing  - Clean billing generated files"
	@echo "  make clean-user     - Clean all user generated files"
	@echo "  make install-tools  - Install required tools"
	@echo "  make check-tools    - Check if required tools are installed"
	@echo "  make lint           - Validate all proto files"
	@echo "  make format         - Format all proto files"
	@echo "  make all            - Check tools and generate all (default)"
	@echo ""
	@echo "Proto 文件命名规范（resource 域）:"
	@echo "  resource.proto                 - 资源元数据（分类、定义、用户资源）"
	@echo "  resource_driver_vendor.proto   - 云厂商账号验证、驱动信息"
	@echo "  resource_driver_cdn.proto      - CDN 站点、缓存、SSL 操作"
	@echo "  resource_driver_dns.proto      - DNS Zone、记录操作"
	@echo "  resource_driver_cert.proto     - 证书上传、查询操作"
	@echo "  resource_driver_storage.proto  - 对象存储、文件系统操作"



# 检查必要工具是否安装
check-tools:
	@echo "Checking required tools..."
	@which protoc > /dev/null || (echo "Error: protoc not found. Please install protobuf compiler." && exit 1)
	@which protoc-gen-go > /dev/null || (echo "Error: protoc-gen-go not found. Run: go install google.golang.org/protobuf/cmd/protoc-gen-go@v$(PROTOC_GEN_GO_VERSION)" && exit 1)
	@which protoc-gen-go-grpc > /dev/null || (echo "Error: protoc-gen-go-grpc not found. Run: go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v$(PROTOC_GEN_GO_GRPC_VERSION)" && exit 1)
	@echo "All required tools are installed."

# 安装必要的工具
install-tools:
	@echo "Installing protoc-gen-go..."
	go install google.golang.org/protobuf/cmd/protoc-gen-go@v$(PROTOC_GEN_GO_VERSION)
	@echo "Installing protoc-gen-go-grpc..."
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v$(PROTOC_GEN_GO_GRPC_VERSION)
	@echo "Tools installation completed!"



# 格式化 proto 文件
format:
	@echo "Formatting proto files..."
	@for proto in $(PROTO_FILES); do \
		clang-format -i $$proto 2>/dev/null || echo "clang-format not found, skipping $$proto"; \
	done

# 验证 proto 文件语法
lint:
	@echo "Linting proto files..."
	@for proto in $(PROTO_FILES); do \
		echo "  Checking $$proto..."; \
		protoc -I=$(PROTO_DIR) --dry-run $$proto 2>&1 || exit 1; \
	done
	@echo "All proto files are valid."

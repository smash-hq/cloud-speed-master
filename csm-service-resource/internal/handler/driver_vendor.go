package handler

import (
	"context"
	"encoding/json"

	"csm-common/errorx"
	"csm-common/log"
	"csm-protocol/pb"

	"github.com/cloud-speed/csm-service-resource/internal/service"
	"github.com/cloud-speed/csm-service-resource/sdk"
	"go.uber.org/zap"
)

// DriverVendorHandler 云厂商驱动基础信息处理器
// 提供驱动的验证、信息查询等基础接口
type DriverVendorHandler struct {
	pb.UnimplementedResourceDriverVendorServiceServer
	accountService *service.AccountService
}

// NewDriverVendorHandler 创建驱动处理器
func NewDriverVendorHandler() *DriverVendorHandler {
	return &DriverVendorHandler{
		accountService: service.NewAccountService(),
	}
}

// ValidateAccount 验证云厂商账号有效性
// 通过 account_id 从数据库获取账号凭证，再调用对应驱动的 Validate 方法
func (h *DriverVendorHandler) ValidateAccount(ctx context.Context, req *pb.ValidateVendorAccountRequest) (*pb.ValidateVendorAccountResponse, error) {
	logger := log.GetLogger().With(zap.String("account_id", req.AccountId))
	logger.Info("ValidateAccount called")

	if req.AccountId == "" {
		return nil, errorx.InvalidParam("account_id is required")
	}

	// 通过 AccountService 获取账号信息（含 credentials、vendor_type）
	accountInfo, err := h.accountService.GetCloudVendorAccount(ctx, req.AccountId)
	if err != nil {
		logger.Error("failed to get account", zap.Error(err))
		return nil, errorx.New(errorx.CodeNotFound, "account not found")
	}

	vendorType := string(accountInfo.VendorType)

	// 检查驱动是否已注册
	if !sdk.IsRegistered(vendorType) {
		logger.Warn("driver not registered", zap.String("vendor", vendorType))
		return &pb.ValidateVendorAccountResponse{
			Header:  newHeader(ctx),
			Valid:   false,
			Message: "driver not registered: " + vendorType,
		}, nil
	}

	// 解析账号 credentials JSON -> map[string]interface{}
	config := make(map[string]interface{})
	if accountInfo.Credentials != "" {
		if err := json.Unmarshal([]byte(accountInfo.Credentials), &config); err != nil {
			logger.Error("failed to parse credentials", zap.Error(err))
			return nil, errorx.New(errorx.CodeInternalError, "failed to parse credentials")
		}
	}

	// 创建驱动实例
	driver, err := sdk.Get(vendorType, config)
	if err != nil {
		logger.Error("failed to create driver", zap.Error(err))
		return &pb.ValidateVendorAccountResponse{
			Header:  newHeader(ctx),
			Valid:   false,
			Message: "failed to create driver: " + err.Error(),
		}, nil
	}

	// 调用驱动 Validate 方法验证账号凭证有效性
	result, err := driver.Validate(ctx)
	if err != nil {
		logger.Error("driver validate failed", zap.Error(err))
		return &pb.ValidateVendorAccountResponse{
			Header:  newHeader(ctx),
			Valid:   false,
			Message: "validate failed: " + err.Error(),
		}, nil
	}

	logger.Info("ValidateAccount completed",
		zap.Bool("valid", result.Valid),
		zap.String("vendor", vendorType))

	return &pb.ValidateVendorAccountResponse{
		Header:  newHeader(ctx),
		Valid:   result.Valid,
		Message: result.Message,
	}, nil
}

// GetDriverInfo 获取驱动基本信息（name、types）
func (h *DriverVendorHandler) GetDriverInfo(ctx context.Context, req *pb.GetVendorDriverInfoRequest) (*pb.GetVendorDriverInfoResponse, error) {
	logger := log.GetLogger().With(zap.String("vendor_type", req.VendorType))
	logger.Info("GetDriverInfo called")

	if req.VendorType == "" {
		return nil, errorx.InvalidParam("vendor_type is required")
	}

	if !sdk.IsRegistered(req.VendorType) {
		return nil, errorx.New(errorx.CodeNotFound, "driver not registered: "+req.VendorType)
	}

	// 用空配置实例化驱动，仅用于读取元信息
	driver, err := sdk.Get(req.VendorType, nil)
	if err != nil {
		return nil, errorx.New(errorx.CodeInternalError, "failed to create driver: "+err.Error())
	}

	types := driver.Types()
	typeStrings := make([]string, len(types))
	for i, t := range types {
		typeStrings[i] = string(t)
	}

	return &pb.GetVendorDriverInfoResponse{
		Header: newHeader(ctx),
		DriverInfo: &pb.VendorDriverInfo{
			Name:  driver.Name(),
			Types: typeStrings,
		},
	}, nil
}

// ListSupportedVendors 列出所有已注册的云厂商及其支持的资源类型
func (h *DriverVendorHandler) ListSupportedVendors(ctx context.Context, req *pb.ListSupportedVendorRequest) (*pb.ListSupportedVendorResponse, error) {
	logger := log.GetLogger()
	logger.Info("ListSupportedVendors called")

	// 厂商显示名称映射
	vendorDisplayNames := map[string]string{
		"aliyun":     "阿里云",
		"aws":        "AWS",
		"tencent":    "腾讯云",
		"cloudflare": "Cloudflare",
		"google":     "Google Cloud",
		"cdnfly":     "CDNFly",
		"cdnetworks": "CDNetworks",
		"dnsla":      "DNSLA",
	}

	registeredDrivers := sdk.ListDrivers()
	vendors := make([]*pb.VendorInfo, 0, len(registeredDrivers))

	for _, driverName := range registeredDrivers {
		driver, err := sdk.Get(driverName, nil)
		if err != nil {
			logger.Warn("failed to instantiate driver", zap.String("driver", driverName), zap.Error(err))
			continue
		}

		types := driver.Types()
		typeStrings := make([]string, len(types))
		for i, t := range types {
			typeStrings[i] = string(t)
		}

		displayName := vendorDisplayNames[driverName]
		if displayName == "" {
			displayName = driver.Name()
		}

		vendors = append(vendors, &pb.VendorInfo{
			Code:  driverName,
			Name:  displayName,
			Types: typeStrings,
		})
	}

	logger.Info("ListSupportedVendors completed", zap.Int("count", len(vendors)))

	return &pb.ListSupportedVendorResponse{
		Header:  newHeader(ctx),
		Vendors: vendors,
	}, nil
}

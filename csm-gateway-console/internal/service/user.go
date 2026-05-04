package service

import (
	"context"
	"csm-common/enums"
	"csm-common/errorx"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"csm-common/auth"
	"csm-common/db_redis"
	"csm-common/log"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-gateway-console/internal/client"
	"github.com/cloud-speed/csm-gateway-console/internal/dto"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// blacklistKey 黑名单 Redis key，以 JTI 为维度，仅在登出时写入
func blacklistKey(jti string) string {
	return fmt.Sprintf("logout:%s", jti)
}

const (
	registerEnabledKey                  = "user.register.enabled"
	registerEmailVerificationEnabledKey = "user.register.email_verification_enabled"
	keyUserEmailForceRequired           = "user.email.force_required"
	passwordResetEmailVerificationKey   = "user.password_reset.email_verification_enabled"
)

// UserService 用户服务
type UserService struct {
	turnstileService *TurnstileService
	timeout          time.Duration
}

// NewUserService 创建用户服务
func NewUserService() *UserService {
	turnstileService, err := NewTurnstileService()
	if err != nil {
		log.GetLogger().Error(err.Error())
	}
	return &UserService{
		turnstileService: turnstileService,
		timeout:          60 * time.Second,
	}
}

// Close 关闭用户服务使用的资源（Turnstile HTTP 客户端）
func (s *UserService) Close() error {
	if s.turnstileService != nil {
		return s.turnstileService.Close()
	}
	return nil
}

// getClients 获取全局 gRPC 客户端
func (s *UserService) getClients() *client.Clients {
	return client.GetClients()
}

// withTimeout 添加超时控制
func (s *UserService) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, s.timeout)
}

// getBoolSysSetting 获取布尔类型系统配置，不存在时返回默认值
func (s *UserService) getBoolSysSetting(ctx context.Context, key string, defaultValue bool) (bool, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().UserSysSettingService.GetSysSetting(ctx, &pb.GetSysSettingRequest{SettingKey: key})
	if err != nil {
		if strings.Contains(err.Error(), "系统设置不存在") {
			return defaultValue, nil
		}
		log.GetLogger().Error("[系统设置] 获取配置失败", zap.String("key", key), zap.Error(err))
		return false, err
	}
	if resp == nil || resp.SysSetting == nil {
		return defaultValue, nil
	}

	switch strings.ToLower(resp.SysSetting.SettingValue) {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return defaultValue, nil
	}
}

// ValidateRegisterBySysSetting 按系统配置校验注册逻辑
func (s *UserService) ValidateRegisterBySysSetting(ctx context.Context, req *dto.RegisterRequest) error {
	registerEnabled, err := s.getBoolSysSetting(ctx, registerEnabledKey, true)
	if err != nil {
		return err
	}
	if !registerEnabled {
		return errorx.New(errorx.CodeForbidden, "当前未开放注册")
	}

	emailVerificationEnabled, err := s.getBoolSysSetting(ctx, registerEmailVerificationEnabledKey, false)
	if err != nil {
		return err
	}

	if emailVerificationEnabled && req.RegisterType != 1 {
		return errorx.New(errorx.CodeForbidden, "当前注册需通过邮箱验证码完成")
	}
	if !emailVerificationEnabled && req.RegisterType == 1 {
		return errorx.New(errorx.CodeForbidden, "当前未开启注册邮箱验证")
	}

	return nil
}

// GetCaptcha 获取图像验证码
func (s *UserService) GetCaptcha(ctx context.Context) (*pb.GetCaptchaResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().UserService.GetCaptcha(ctx, &pb.GetCaptchaRequest{})
	if err != nil {
		log.GetLogger().Error("[验证码] 获取图像验证码错误 ", zap.Error(err))
		return nil, err
	}

	return resp, nil
}

// LoginByUsername 用户名登录
func (s *UserService) LoginByUsername(ctx context.Context, req *dto.LoginRequest) (*pb.LoginResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().UserService.LoginByUsername(ctx, &pb.LoginByUsernameReq{
		Username:  req.Identifier,
		Password:  req.Password,
		CaptchaId: req.CaptchaId,
		Captcha:   req.Captcha,
	})
	if err != nil {
		log.GetLogger().Error("[登录] 用户名登录失败", zap.String("username", req.Identifier), zap.Error(err))
		return nil, err
	}

	return resp, nil
}

// LoginByEmail 邮箱登录
func (s *UserService) LoginByEmail(ctx context.Context, req *dto.LoginRequest) (*pb.LoginResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().UserService.LoginByEmail(ctx, &pb.LoginByEmailReq{
		Email:      req.Identifier,
		Password:   req.Password,
		CaptchaId:  req.CaptchaId,
		Captcha:    req.Captcha,
		VerifyCode: req.VerifyCode,
	})
	if err != nil {
		log.GetLogger().Error("[登录] 邮箱登录失败", zap.String("email", req.Identifier), zap.Error(err))
		return nil, err
	}

	return resp, nil
}

// LoginByPhone 手机号登录
func (s *UserService) LoginByPhone(ctx context.Context, req *dto.LoginRequest) (*pb.LoginResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().UserService.LoginByPhone(ctx, &pb.LoginByPhoneReq{
		Phone:      req.Identifier,
		Password:   req.Password,
		CaptchaId:  req.CaptchaId,
		Captcha:    req.Captcha,
		VerifyCode: req.VerifyCode,
	})
	if err != nil {
		log.GetLogger().Error("[登录] 手机号登录失败", zap.String("phone", req.Identifier), zap.Error(err))
		return nil, err
	}

	return resp, nil
}

// Logout 用户登出：将 token 的 JTI 写入 Redis 黑名单，TTL = token 剩余有效期
func (s *UserService) Logout(ctx context.Context, token string) error {
	ctxWithTimeout, cancel := s.withTimeout(ctx)
	defer cancel()

	claims, err := auth.ParseToken(token)
	if err != nil {
		return errorx.New(errorx.CodeUnauthorized, "无效的 token")
	}

	ttl := time.Until(claims.ExpiresAt.Time)
	if ttl <= 0 {
		// token 已自然过期，无需写入黑名单
		return nil
	}

	rdb := db_redis.GetRedis()
	if err := rdb.Set(ctx, blacklistKey(claims.ID), "1", ttl).Err(); err != nil {
		log.GetLogger().Error("[登出] 写入黑名单失败", zap.String("jti", claims.ID), zap.Error(err))
		return errorx.New(errorx.CodeInternalError, "登出失败，请稍后重试")
	}

	_, _ = s.getClients().UserService.Logout(ctxWithTimeout, &pb.LogoutRequest{})

	log.GetLogger().Info("[登出] 登出成功", zap.String("user_id", claims.UserID), zap.String("jti", claims.ID))
	return nil
}

// GetUser 获取用户信息
func (s *UserService) GetUser(ctx context.Context) (*pb.GetUserResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().UserService.GetUser(ctx, &pb.GetUserRequest{})
	if err != nil {
		log.GetLogger().Error("[用户] 获取用户信息失败", zap.Error(err))
		return nil, err
	}

	if resp.User == nil {
		return nil, errorx.New(errorx.CodeNotFound, "用户不存在")
	}

	return resp, nil
}

// GetUserByUserId 通过用户 ID 查询用户信息
func (s *UserService) GetUserByUserId(ctx context.Context, userID string) (*dto.UserVO, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().UserService.GetUserByUserId(ctx, &pb.GetUserByUserIdRequest{UserId: userID})
	if err != nil {
		log.GetLogger().Error("[用户] 通过 ID 查询用户信息失败", zap.String("user_id", userID), zap.Error(err))
		return nil, err
	}

	return dto.ToUserVO(resp.User), nil
}

// ListUsers 查询用户列表
func (s *UserService) ListUsers(ctx context.Context, req *dto.ListUsersRequest) (*pb.ListUsersResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().UserService.ListUsers(ctx, &pb.ListUsersRequest{
		Pagination: &pb.PaginationRequest{
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		Username: req.Username,
		Status:   req.Status,
		Email:    req.Email,
		GroupId:  req.GroupId,
		UserId:   req.UserId,
		UserType: req.UserType,
	})
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// ChangePassword 修改密码
func (s *UserService) ChangePassword(ctx context.Context, req *dto.ChangePasswordRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := s.getClients().UserService.ChangePassword(ctx, &pb.ChangePasswordRequest{
		OldPassword:   req.OldPassword,
		NewPassword:   req.NewPassword,
		ReNewPassword: req.ReNewPassword,
		VerifyType:    req.VerifyType,
		VerifyCode:    req.VerifyCode,
	})
	if err != nil {
		log.GetLogger().Error("[修改密码] 修改密码失败", zap.Error(err))
		return err
	}

	return nil
}

// UpdateUser 更新用户
func (s *UserService) UpdateUser(ctx context.Context, userID string, req *dto.UpdateUserRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := s.getClients().UserService.UpdateUser(ctx, &pb.UpdateUserRequest{
		UserId:      userID,
		Status:      req.Status,
		LoginStatus: req.LoginStatus,
		UserType:    req.UserType,
		Remark:      req.Remark,
	})
	if err != nil {
		log.GetLogger().Error("[用户] 更新用户失败", zap.String("user_id", userID), zap.Error(err))
		return err
	}

	return nil
}

// DeleteUser 删除用户
func (s *UserService) DeleteUser(ctx context.Context, userID string) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := s.getClients().UserService.DeleteUser(ctx, &pb.DeleteUserRequest{
		UserId: userID,
	})
	if err != nil {
		log.GetLogger().Error("[用户] 删除用户失败", zap.String("user_id", userID), zap.Error(err))
		return err
	}

	return nil
}

// AdminCreateUser 管理端创建用户
func (s *UserService) AdminCreateUser(ctx context.Context, req *dto.AdminCreateUserRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().UserService.AdminCreateUser(ctx, &pb.AdminCreateUserRequest{
		Username:   req.Username,
		Email:      req.Email,
		Phone:      req.Phone,
		Password:   req.Password,
		RePassword: req.RePassword,
		Remark:     req.Remark,
		UserType:   req.UserType,
		GroupId:    req.GroupId,
	})
	if err != nil {
		log.GetLogger().Error("[管理端创建用户] 失败", zap.String("username", req.Username), zap.Error(err))
		return err
	}

	// 初始化用户余额账户（信用体系）
	if resp != nil && resp.UserId != "" {
		userID, parseErr := uuid.Parse(resp.UserId)
		if parseErr == nil {
			_, initErr := s.getClients().BillingService.InitUserBalance(ctx, &pb.InitUserBalanceRequest{
				UserId: resp.UserId,
			})
			if initErr != nil {
				log.GetLogger().Error("[管理端创建用户] 初始化余额账户失败",
					zap.String("user_id", userID.String()),
					zap.Error(initErr))
				// 不返回错误，用户已创建成功，余额初始化失败不影响主流程
			}
		}
	}

	return nil
}

// RegisterByCaptcha 图形验证码注册（registerType=0）
func (s *UserService) RegisterByCaptcha(ctx context.Context, req *dto.RegisterRequest) error {
	if req.CaptchaId == "" || req.Captcha == "" {
		return errorx.New(errorx.CodeInvalidParam, "图形验证码不能为空")
	}

	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().UserService.CreateUser(ctx, &pb.CreateUserRequest{
		Username:   req.Username,
		Email:      req.Email,
		Phone:      req.Phone,
		Password:   req.Password,
		RePassword: req.RePassword,
		CaptchaId:  req.CaptchaId,
		Captcha:    req.Captcha,
	})
	if err != nil {
		log.GetLogger().Error("[注册] 图形验证码注册失败", zap.String("username", req.Username), zap.Error(err))
		return err
	}

	// 初始化用户余额账户（信用体系）
	if resp != nil && resp.UserId != "" {
		_, initErr := s.getClients().BillingService.InitUserBalance(ctx, &pb.InitUserBalanceRequest{
			UserId: resp.UserId,
		})
		if initErr != nil {
			log.GetLogger().Error("[注册] 初始化余额账户失败",
				zap.String("user_id", resp.UserId),
				zap.Error(initErr))
			// 不返回错误，用户已注册成功，余额初始化失败不影响主流程
		}
	}

	return nil
}

// RegisterByEmailCode 邮箱验证码注册（registerType=1），网关层校验验证码，无需图形验证码
func (s *UserService) RegisterByEmailCode(ctx context.Context, req *dto.RegisterRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()
	if req.VerifyCode == "" {
		return errorx.New(errorx.CodeInvalidParam, "邮箱验证码不能为空")
	}

	rdb := db_redis.GetRedis()
	key := registerCodeKey(req.Email)

	stored, err := rdb.Get(ctx, key).Result()
	if err != nil {
		return errorx.New(errorx.CodeInvalidParam, "验证码已过期或不存在，请重新获取")
	}
	if stored != req.VerifyCode {
		return errorx.New(errorx.CodeInvalidParam, "验证码错误")
	}
	rdb.Del(ctx, key)

	resp, err := s.getClients().UserService.CreateUserByEmailCode(ctx, &pb.CreateUserByEmailCodeRequest{
		Username:   req.Username,
		Email:      req.Email,
		Phone:      req.Phone,
		Password:   req.Password,
		RePassword: req.RePassword,
	})
	if err != nil {
		log.GetLogger().Error("[注册] 邮箱验证码注册失败", zap.String("username", req.Username), zap.Error(err))
		return err
	}

	// 初始化用户余额账户（信用体系）
	if resp != nil && resp.UserId != "" {
		_, initErr := s.getClients().BillingService.InitUserBalance(ctx, &pb.InitUserBalanceRequest{
			UserId: resp.UserId,
		})
		if initErr != nil {
			log.GetLogger().Error("[注册] 初始化余额账户失败",
				zap.String("user_id", resp.UserId),
				zap.Error(initErr))
			// 不返回错误，用户已注册成功，余额初始化失败不影响主流程
		}
	}

	return nil
}

// AdminChangePassword 管理员修改用户密码
func (s *UserService) AdminChangePassword(ctx context.Context, req *dto.AdminChangePasswordRequest) error {
	ctx, cancelFunc := context.WithTimeout(ctx, s.timeout)
	defer cancelFunc()

	_, err := client.GetClients().UserService.AdminChangePassword(ctx, &pb.AdminChangePasswordRequest{
		UserId:        req.UserId,
		NewPassword:   req.NewPassword,
		ReNewPassword: req.ReNewPassword,
	})
	if err != nil {
		return err
	}

	return nil
}

// AdminGenerateTicket 管理员生成代登录 ticket
func (s *UserService) AdminGenerateTicket(ctx context.Context, adminID, adminName, targetUserID string) (string, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().UserService.AdminGenerateTicket(ctx, &pb.AdminGenerateTicketRequest{
		TargetUserId: targetUserID,
		AdminId:      adminID,
		AdminName:    adminName,
	})
	if err != nil {
		return "", err
	}

	return resp.RedirectUrl, nil
}

// RedeemTicket 兑换 ticket 获取用户 JWT
func (s *UserService) RedeemTicket(ctx context.Context, ticket string) (string, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().UserService.RedeemTicket(ctx, &pb.RedeemTicketRequest{Ticket: ticket})
	if err != nil {
		return "", err
	}

	return resp.Token, nil
}

// CreateLoginLog 创建登录日志
func (s *UserService) CreateLoginLog(ctx context.Context, req *pb.CreateLoginLogRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := s.getClients().UserService.CreateLoginLog(ctx, req)
	return err
}

// ListLoginLogs 查询登录日志
func (s *UserService) ListLoginLogs(ctx context.Context, req *dto.ListLoginLogsRequest) (*pb.ListLoginLogsResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	startTime, err := req.GetStartTimeUnix()
	if err != nil {
		return nil, err
	}
	endTime, err := req.GetEndTimeUnix()
	if err != nil {
		return nil, err
	}

	return s.getClients().UserService.ListLoginLogs(ctx, &pb.ListLoginLogsRequest{
		Pagination: &pb.PaginationRequest{
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		UserId:       req.UserId,
		LoginStatus:  req.LoginStatus,
		LoginType:    req.LoginType,
		TerminalType: req.TerminalType,
		Ip:           req.Ip,
		StartTime:    startTime,
		EndTime:      endTime,
	})
}

// CreateOperationLog 创建操作日志
func (s *UserService) CreateOperationLog(ctx context.Context, req *pb.CreateOperationLogRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := s.getClients().UserService.CreateOperationLog(ctx, req)
	return err
}

// ListOperationLogs 查询操作日志
func (s *UserService) ListOperationLogs(ctx context.Context, req *dto.ListOperationLogsRequest) (*pb.ListOperationLogsResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	startTime, err := req.GetStartTimeUnix()
	if err != nil {
		return nil, err
	}
	endTime, err := req.GetEndTimeUnix()
	if err != nil {
		return nil, err
	}

	return s.getClients().UserService.ListOperationLogs(ctx, &pb.ListOperationLogsRequest{
		Pagination: &pb.PaginationRequest{
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		UserId:          req.UserId,
		TargetUserId:    req.TargetUserId,
		Module:          req.Module,
		Action:          req.Action,
		TerminalType:    req.TerminalType,
		VisibilityScope: req.VisibilityScope,
		StartTime:       startTime,
		EndTime:         endTime,
	})
}

// SendRegisterEmailCode 发送注册验证码到邮箱，验证码写入 Redis，有效期 5 分钟
func (s *UserService) SendRegisterEmailCode(ctx context.Context, req *dto.SendRegisterEmailCodeRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	// 检查邮箱是否已被注册
	existingUser, _ := s.getClients().UserService.GetUserByIdentifier(ctx, &pb.GetUserByIdentifierRequest{Email: req.Email})
	if existingUser != nil && existingUser.GetUser() != nil && existingUser.GetUser().Email != "" {
		return errorx.New(errorx.CodeAlreadyExists, "该邮箱已被注册")
	}

	code := genCode()

	// 邮箱验证码限流
	limit, msg := CheckRateLimit(ctx, req.Email, req.IP)
	if !limit {
		return errorx.New(errorx.CodeForbidden, msg)
	}

	// 验证 Cloudflare Turnstile
	turnstile, err := s.turnstileService.VerifyTurnstile(req.TurnstileToken, req.IP)
	if err != nil {
		return errorx.New(errorx.CodeForbidden, err.Error())
	}
	if !turnstile.Success {
		return errorx.New(errorx.CodeForbidden, "验证失败")
	}

	err = db_redis.GetRedis().Set(ctx, registerCodeKey(req.Email), code, 5*time.Minute).Err()
	if err != nil {
		log.GetLogger().Error("[注册验证码] 写入 Redis 失败", zap.String("email", req.Email), zap.Error(err))
		return errorx.New(errorx.CodeInternalError, "发送验证码失败，请稍后重试")
	}

	_, err = s.getClients().NotifyService.SendEmail(ctx, &pb.SendEmailRequest{
		Email:        req.Email,
		TemplateType: string(enums.TemplateRegisterCodeType),
		Lang:         "zh-CN",
		Variables: map[string]string{
			"Username":   req.Username,
			"VerifyCode": code,
			"ExpireMin":  "5",
		},
	})
	if err != nil {
		log.GetLogger().Error("[注册验证码] 发送邮件失败", zap.String("email", req.Email), zap.Error(err))
		return errorx.New(errorx.CodeInternalError, "发送验证码失败，请稍后重试")
	}

	log.GetLogger().Info("[注册验证码] 发送成功", zap.String("email", req.Email), zap.String("code", code))
	return nil
}

// registerCodeKey 注册验证码 Redis key
func registerCodeKey(email string) string {
	return fmt.Sprintf("register:code:%s", email)
}

// resetPasswordCodeKey 重置密码验证码 Redis key
func resetPasswordCodeKey(email string) string {
	return fmt.Sprintf("reset_password:code:%s", email)
}

// findUserByEmail 通过邮箱精确查找用户
func (s *UserService) findUserByEmail(ctx context.Context, email string) (*pb.User, error) {
	res, err := s.getClients().UserService.GetUserByIdentifier(ctx, &pb.GetUserByIdentifierRequest{
		Email: email,
	})
	if err != nil {
		log.GetLogger().Error("[用户] 通过邮箱查询用户失败", zap.String("email", email), zap.Error(err))
		return nil, err
	}
	if res.User == nil || strings.TrimSpace(res.User.Id) == "" {
		return nil, errorx.New(errorx.CodeNotFound, "该邮箱未绑定任何账号")
	}
	return res.User, nil
}

// SendResetPasswordEmailCode 发送重置密码验证码
func (s *UserService) SendResetPasswordEmailCode(ctx context.Context, req *dto.SendResetPasswordEmailCodeRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	enabled, err := s.getBoolSysSetting(ctx, passwordResetEmailVerificationKey, false)
	if err != nil {
		return err
	}
	if !enabled {
		return errorx.New(errorx.CodeServiceUnavailable, "当前暂不支持重置密码，请联系管理员")
	}

	user, err := s.findUserByEmail(ctx, req.Email)
	if err != nil {
		return err
	}

	code := genCode()
	limit, msg := CheckRateLimit(ctx, req.Email, req.IP)
	if !limit {
		return errorx.New(errorx.CodeForbidden, msg)
	}

	err = db_redis.GetRedis().Set(ctx, resetPasswordCodeKey(req.Email), code, 5*time.Minute).Err()
	if err != nil {
		log.GetLogger().Error("[重置密码验证码] 写入 Redis 失败", zap.String("email", req.Email), zap.Error(err))
		return errorx.New(errorx.CodeInternalError, "发送重置密码验证码失败，请稍后重试")
	}

	_, err = s.getClients().NotifyService.SendEmail(ctx, &pb.SendEmailRequest{
		Email:        req.Email,
		TemplateType: string(enums.TemplateRegisterCodeType),
		Lang:         "zh-CN",
		Variables: map[string]string{
			"Username":   user.Username,
			"VerifyCode": code,
			"ExpireMin":  "5",
		},
	})
	if err != nil {
		log.GetLogger().Error("[重置密码验证码] 发送邮件失败", zap.String("email", req.Email), zap.Error(err))
		return errorx.New(errorx.CodeInternalError, "发送重置密码验证码失败，请稍后重试")
	}

	log.GetLogger().Info("[重置密码验证码] 发送成功", zap.String("email", req.Email))
	return nil
}

// ResetPassword 重置密码
func (s *UserService) ResetPassword(ctx context.Context, req *dto.ResetPasswordRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	enabled, err := s.getBoolSysSetting(ctx, passwordResetEmailVerificationKey, false)
	if err != nil {
		return err
	}
	if !enabled {
		return errorx.New(errorx.CodeServiceUnavailable, "当前暂不支持重置密码，请联系管理员")
	}
	if req.NewPassword != req.ReNewPassword {
		return errorx.New(errorx.CodeInvalidParam, "两次输入的新密码不一致")
	}

	stored, err := db_redis.GetRedis().Get(ctx, resetPasswordCodeKey(req.Email)).Result()
	if err != nil {
		return errorx.New(errorx.CodeInvalidParam, "验证码已过期或不存在，请重新获取")
	}
	if stored != req.VerifyCode {
		return errorx.New(errorx.CodeInvalidParam, "验证码错误")
	}

	user, err := s.findUserByEmail(ctx, req.Email)
	if err != nil {
		return err
	}

	_, err = s.getClients().UserService.AdminChangePassword(ctx, &pb.AdminChangePasswordRequest{
		UserId:        user.Id,
		NewPassword:   req.NewPassword,
		ReNewPassword: req.ReNewPassword,
	})
	if err != nil {
		log.GetLogger().Error("[重置密码] 调用用户服务失败", zap.String("email", req.Email), zap.Error(err))
		return err
	}

	db_redis.GetRedis().Del(ctx, resetPasswordCodeKey(req.Email))
	log.GetLogger().Info("[重置密码] 重置成功", zap.String("email", req.Email), zap.String("user_id", user.Id))
	return nil
}

// genCode 生成随机 6 位数字验证码
func genCode() string {
	return fmt.Sprintf("%06d", rand.Intn(1000000))
}

// GetUserStats 获取用户统计信息
func (s *UserService) GetUserStats(ctx context.Context) (*pb.GetUserStatsResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().UserService.GetUserStats(ctx, &pb.GetUserStatsRequest{})
	if err != nil {
		log.GetLogger().Error("[用户统计] 获取用户统计信息失败", zap.Error(err))
		return nil, err
	}

	return resp, nil
}

// CheckRateLimit 检查是否允许发送
// 返回值：bool (是否允许), error
func CheckRateLimit(ctx context.Context, email string, ip string) (bool, string) {
	// 1. 检查邮箱限制 (例如：60秒内只能发1次)
	emailKey := fmt.Sprintf("limit:email:%s", email)
	rdb := db_redis.GetRedis()
	_, err := rdb.Get(ctx, emailKey).Result()
	if err == nil {
		return false, "您的邮箱请求次数过多，请稍后再试"
	}

	// 2. 检查 IP 限制 (例如：1小时内同一个 IP 最多发 10 次)
	ipKey := fmt.Sprintf("limit:ip:%s", ip)
	ipCount, _ := rdb.Get(ctx, ipKey).Int()
	if ipCount >= 10 {
		return false, "您的 IP 请求次数过多，请稍后再试"
	}

	// 锁定邮箱 60 秒
	rdb.Set(ctx, emailKey, "locked", 60*time.Second)

	// 增加 IP 计数
	pipe := rdb.TxPipeline()
	pipe.Incr(ctx, ipKey)
	pipe.Expire(ctx, ipKey, 1*time.Hour) // 1小时后重置 IP 计数
	_, _ = pipe.Exec(ctx)

	return true, ""
}

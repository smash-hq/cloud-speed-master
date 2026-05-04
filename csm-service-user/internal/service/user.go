package service

import (
	"context"
	"csm-common/auth"
	"csm-common/csm_cfg"
	"csm-common/csm_ctx"
	"csm-common/enums"
	"csm-common/errorx"
	"csm-common/global"
	"csm-common/log"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-service-user/cons"
	"github.com/cloud-speed/csm-service-user/internal/model"
	"github.com/cloud-speed/csm-service-user/utils/captcha"
	"github.com/google/uuid"
	"github.com/mojocn/base64Captcha"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UserService 用户服务
type UserService struct {
	pb.UnimplementedUserServiceServer
	db     *gorm.DB
	logger *log.Logger
}

// NewUserService 创建用户服务实例
func NewUserService() *UserService {
	return &UserService{
		db:     global.CSMDB,
		logger: log.GetLogger(),
	}
}

// GetCaptcha 获取图像验证码
func (s *UserService) GetCaptcha(ctx context.Context, req *pb.GetCaptchaRequest) (*pb.GetCaptchaResponse, error) {

	// TODO 防爆：按客户端 IP 计数，超过阈值后强制开启验证码

	// TODO openCaptcha==0 表示始终开启；否则当请求次数超过阈值时才开启

	// TODO　验证码防爆以及 验证码开启

	// 生成验证码图像
	driver := base64Captcha.NewDriverDigit(cons.CaptchaImgHeight, cons.CaptchaImgWidth, cons.CaptchaKeyLong, cons.CaptchaMaxSkew, cons.CaptchaDotCount)
	store := captcha.NewDefaultRedisStore().UseWithCtx(ctx)
	c := base64Captcha.NewCaptcha(driver, store)

	id, b64s, _, err := c.Generate()
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[验证码] 生成验证码失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "生成验证码失败")
	}

	s.logger.WithTraceID(ctx).Info("[验证码] 生成成功")

	return &pb.GetCaptchaResponse{
		CaptchaId:     id,
		CaptchaImage:  b64s,
		CaptchaLength: cons.CaptchaKeyLong,
		OpenCaptcha:   true, // TODO　是否开启验证码先写死
	}, nil
}

// LoginByUsername 用户名登录 密码登录
func (s *UserService) LoginByUsername(ctx context.Context, req *pb.LoginByUsernameReq) (*pb.LoginResponse, error) {
	if req.Username == "" || req.Password == "" {
		return nil, errorx.New(10010, "用户名或密码不能为空")
	}
	return s.doLogin(ctx, req.CaptchaId, req.Captcha, "username", req.Username, func(user *model.Users) error {
		return s.verifyPasswordWithLock(ctx, user, req.Password)
	})
}

// LoginByEmail 邮箱登录（密码与邮箱验证码至少提供一个）
func (s *UserService) LoginByEmail(ctx context.Context, req *pb.LoginByEmailReq) (*pb.LoginResponse, error) {
	if req.Email == "" {
		return nil, errorx.New(10010, "邮箱不能为空")
	}
	if req.Password == "" && req.VerifyCode == "" {
		return nil, errorx.New(10010, "密码或邮箱验证码不能同时为空")
	}
	return s.doLogin(ctx, req.CaptchaId, req.Captcha, "email", req.Email, func(user *model.Users) error {
		if req.VerifyCode != "" {
			// TODO 校验邮箱验证码 req.VerifyCode
			return nil
		}
		return s.verifyPasswordWithLock(ctx, user, req.Password)
	})
}

// LoginByPhone 手机号登录（密码与短信验证码至少提供一个）
func (s *UserService) LoginByPhone(ctx context.Context, req *pb.LoginByPhoneReq) (*pb.LoginResponse, error) {
	if req.Phone == "" {
		return nil, errorx.New(10010, "手机号不能为空")
	}
	if req.Password == "" && req.VerifyCode == "" {
		return nil, errorx.New(10010, "密码或短信验证码不能同时为空")
	}
	return s.doLogin(ctx, req.CaptchaId, req.Captcha, "phone_number", req.Phone, func(user *model.Users) error {
		if req.VerifyCode != "" {
			// TODO 校验短信验证码 req.VerifyCode
			return nil
		}
		return s.verifyPasswordWithLock(ctx, user, req.Password)
	})
}

// doLogin 登录公共流程：校验图形验证码 → 查用户 → 检查锁定 → 执行凭证校验 → 返回 token
func (s *UserService) doLogin(ctx context.Context, captchaId, captchaVal, field, identifier string, verifyCredential func(*model.Users) error) (*pb.LoginResponse, error) {
	err := s.verifyCaptcha(ctx, captchaId, captchaVal)
	if err != nil {
		return nil, err
	}
	// username 支持username、email 密码登录
	var user *model.Users
	if field == "username" {
		err = s.db.Where("username = ? or email = ?", identifier, identifier).First(&user).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errorx.New(10013, "用户不存在")
			}
			s.logger.WithTraceID(ctx).Error("[登录] 查询用户失败", zap.String(field, identifier), zap.Error(err))
			return nil, err
		}
	} else {
		user, err = s.findUser(ctx, field, identifier)
		if err != nil {
			return nil, err
		}
	}

	if err = s.checkLock(ctx, user); err != nil {
		return nil, err
	}
	if err = verifyCredential(user); err != nil {
		return nil, err
	}
	// 更新登录信息
	err = s.updateLoginInfo(ctx, user)
	return s.buildLoginResponse(ctx, user)
}

// Logout 用户登出
func (s *UserService) Logout(ctx context.Context, req *pb.LogoutRequest) (*pb.LogoutResponse, error) {
	userID := csm_ctx.GetUserID(ctx)
	s.logger.WithTraceID(ctx).Info("[登出] 用户登出", zap.String("user_id", userID))
	return &pb.LogoutResponse{}, nil
}

// GetUser 获取用户信息
func (s *UserService) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {

	var u model.Users
	userID := csm_ctx.GetUserID(ctx)
	err := s.db.Model(&model.Users{}).Where("id = ?", userID).First(&u).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[用户] 获取用户信息失败", zap.Error(err))
		return nil, err
	}

	roleIds := make([]string, 0)
	err = global.CSMDB.Model(&model.UserRole{}).Where("user_id = ?", userID).Select("role_id").Find(&roleIds).Error
	if err != nil {
		s.logger.WithTraceID(ctx).ErrorF("[用户] 获取用户角色id信息错误err:%v", err)
		return nil, err
	}

	return &pb.GetUserResponse{User: modelUserToPb(&u), RoleIds: roleIds}, nil
}

// CreateUser 创建用户
func (s *UserService) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	log.GetLogger().Info("创建用户请求参数", zap.String("username", req.Username), zap.String("email", req.Email))

	// 校验请求参数
	err := checkCreateUserReq(req)
	if err != nil {
		return nil, err
	}

	// TODO 判断是否开启注册

	// TODO 判断邮箱是否开启和验证
	open_captcha := true
	if open_captcha {
		if req.CaptchaId == "" || req.Captcha == "" {
			return nil, errorx.New(10003, "验证码错误")
		}
		// 判断图像验证码
		store := captcha.NewDefaultRedisStore()
		ok := store.Verify(req.CaptchaId, req.Captcha, true)
		if !ok {
			return nil, errorx.New(1004, "验证码错误")
		}
	}

	// 密码加密
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errorx.New(errorx.CodeInternalError, "密码加密失败")
	}

	// 创建用户
	user := &model.Users{
		Username:    req.Username,
		PhoneNumber: &req.Phone,
		Password:    string(hashedPassword),
		Email:       req.Email,
	}
	err = s.db.Model(&model.Users{}).Create(&user).Error
	if err != nil {
		s.logger.ErrorF("[用户服务] username:%s email:%s 创建用户错误err:%s", req.Username, req.Email, err)
		return nil, err
	}

	log.GetLogger().Info("[用户服务] 创建用户成功", zap.String("user_id", user.ID.String()), zap.String("username", user.Username))

	return &pb.CreateUserResponse{UserId: user.ID.String()}, nil
}

// CreateUserByEmailCode 邮箱验证码注册（网关层已完成验证码校验，无需图形验证码）
func (s *UserService) CreateUserByEmailCode(ctx context.Context, req *pb.CreateUserByEmailCodeRequest) (*pb.CreateUserResponse, error) {
	log.GetLogger().Info("[邮箱验证码注册] 创建用户", zap.String("username", req.Username), zap.String("email", req.Email))

	if req.Email == "" || req.Password == "" || req.RePassword == "" {
		return nil, errorx.New(10000, "email或密码为空")
	}
	if req.Password != req.RePassword {
		return nil, errorx.New(10001, "两次密码不一致")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errorx.New(errorx.CodeInternalError, "密码加密失败")
	}

	user := &model.Users{
		Username:    req.Username,
		PhoneNumber: &req.Phone,
		Password:    string(hashedPassword),
		Email:       req.Email,
	}
	// 验证邮箱地址是否已存在
	var count int64
	if err = s.db.Model(&model.Users{}).Where("email = ?", req.Email).Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, errorx.New(10002, "邮箱已存在")
	}
	if err = s.db.Model(&model.Users{}).Create(&user).Error; err != nil {
		s.logger.ErrorF("[用户服务] username:%s email:%s 邮箱验证码注册创建用户错误err:%s", req.Username, req.Email, err)
		return nil, err
	}

	log.GetLogger().Info("[邮箱验证码注册] 创建用户成功", zap.String("user_id", user.ID.String()), zap.String("username", user.Username))
	return &pb.CreateUserResponse{UserId: user.ID.String()}, nil
}

// AdminCreateUser 管理端创建用户（无需验证码）
func (s *UserService) AdminCreateUser(ctx context.Context, req *pb.AdminCreateUserRequest) (*pb.AdminCreateUserResponse, error) {
	if req.Username == "" || req.Email == "" {
		return nil, errorx.New(10000, "用户名和邮箱不能为空")
	}
	if req.Password == "" || req.RePassword == "" {
		return nil, errorx.New(10000, "密码不能为空")
	}
	if req.Password != req.RePassword {
		return nil, errorx.New(10001, "两次密码不一致，请检查")
	}

	// 检查用户名是否已存在
	var count int64
	if err := s.db.WithContext(ctx).Model(&model.Users{}).Where("username = ?", req.Username).Count(&count).Error; err != nil {
		s.logger.WithTraceID(ctx).Error("[管理端创建用户] 查询用户名失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "创建用户失败")
	}
	if count > 0 {
		return nil, errorx.New(10020, "用户名已存在")
	}

	// 检查邮箱是否已存在
	if err := s.db.WithContext(ctx).Model(&model.Users{}).Where("email = ?", req.Email).Count(&count).Error; err != nil {
		s.logger.WithTraceID(ctx).Error("[管理端创建用户] 查询邮箱失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "创建用户失败")
	}
	if count > 0 {
		return nil, errorx.New(10021, "邮箱已存在")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errorx.New(errorx.CodeInternalError, "密码加密失败")
	}

	creatorID := csm_ctx.GetUserID(ctx)
	user := &model.Users{
		Username: req.Username,
		Email:    req.Email,
		Password: string(hashedPassword),
	}
	if req.Phone != "" {
		user.PhoneNumber = &req.Phone
	}
	if req.Remark != "" {
		user.Remark = &req.Remark
	}
	if creatorID != "" {
		if creatorUUID, parseErr := uuid.Parse(creatorID); parseErr == nil {
			user.CreatorID = &creatorUUID
		}
	}
	if req.UserType != "" {
		user.UserType = req.UserType
	}

	// 校验并绑定分组
	var groupUUID uuid.UUID
	if req.GroupId != "" {
		groupUUID, err = uuid.Parse(req.GroupId)
		if err != nil {
			return nil, errorx.New(10040, "分组 ID 格式错误")
		}
		var groupCount int64
		if err = s.db.WithContext(ctx).Model(&model.UserGroup{}).Where("id = ?", groupUUID).Count(&groupCount).Error; err != nil {
			s.logger.WithTraceID(ctx).Error("[管理端创建用户] 查询分组失败", zap.String("group_id", req.GroupId), zap.Error(err))
			return nil, errorx.New(errorx.CodeInternalError, "创建用户失败")
		}
		if groupCount == 0 {
			return nil, errorx.New(10041, "分组不存在")
		}
	}

	// 用户创建 + 分组绑定在同一事务中
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}
		if req.GroupId != "" {
			relation := &model.UserGroupRelation{
				UserID:  user.ID,
				GroupID: groupUUID,
			}
			if err := tx.Create(relation).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[管理端创建用户] 创建用户失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "创建用户失败")
	}

	s.logger.WithTraceID(ctx).Info("[管理端创建用户] 创建用户成功", zap.String("user_id", user.ID.String()), zap.String("username", user.Username))
	return &pb.AdminCreateUserResponse{UserId: user.ID.String()}, nil
}

// UpdateUser 更新用户状态或登录状态
func (s *UserService) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UpdateUserResponse, error) {
	if req.UserId == "" {
		return nil, errorx.New(10030, "用户 ID 不能为空")
	}
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, errorx.New(10030, "用户 ID 格式错误")
	}
	var user model.Users
	if err := global.CSMDB.WithContext(ctx).Model(&model.Users{}).Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, errorx.New(10013, "用户不存在")
	}
	if user.Username == enums.AdminUser {
		return nil, errorx.ErrPermissionDenied
	}

	updates := make(map[string]interface{})
	if req.Status != "" {
		updates["status"] = req.Status
	}
	if req.LoginStatus != "" {
		updates["login_status"] = req.LoginStatus
	}
	if req.UserType != "" {
		updates["user_type"] = req.UserType
	}
	if req.Remark != "" {
		updates["remark"] = req.Remark
	}
	if len(updates) == 0 {
		return &pb.UpdateUserResponse{}, nil
	}

	result := s.db.WithContext(ctx).Model(&model.Users{}).Where("id = ?", req.UserId).Updates(updates)
	if result.Error != nil {
		s.logger.WithTraceID(ctx).Error("[用户] 更新用户失败", zap.String("user_id", req.UserId), zap.Error(result.Error))
		return nil, errorx.New(errorx.CodeInternalError, "更新用户失败")
	}
	if result.RowsAffected == 0 {
		return nil, errorx.New(10013, "用户不存在")
	}

	s.logger.WithTraceID(ctx).Info("[用户] 更新用户成功", zap.String("user_id", req.UserId))
	return &pb.UpdateUserResponse{}, nil
}

// DeleteUser 删除用户 禁用用户才可以进行删除
func (s *UserService) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*pb.DeleteUserResponse, error) {
	log.GetLogger().Info("Delete user request", zap.String("user_id", req.UserId))

	var u model.Users
	err := global.CSMDB.Where("id = ?", req.UserId).First(&u).Error
	if err != nil {
		log.GetLogger().ErrorF("[用户] 删除用户 获取用户信息错误err:%v", err)
		return nil, err
	}
	if u.Status == "enable" {
		return nil, errorx.New(10014, "请先禁用，再删除")
	}

	// 使用事务保证原子性：删除用户及关联记录
	err = global.CSMDB.Transaction(func(tx *gorm.DB) error {
		// 软删除用户
		res := tx.Delete(&u)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errorx.New(10013, "用户不存在")
		}

		// 删除用户分组关联记录
		if err := tx.Where("user_id = ?", u.ID).Delete(&model.UserGroupRelation{}).Error; err != nil {
			log.GetLogger().ErrorF("[用户] 删除用户分组关联失败 err:%v", err)
			// 不返回错误，继续删除其他关联
		}

		// 删除用户角色关联记录
		if err := tx.Where("user_id = ?", u.ID).Delete(&model.UserRole{}).Error; err != nil {
			log.GetLogger().ErrorF("[用户] 删除用户角色关联失败 err:%v", err)
		}

		return nil
	})

	if err != nil {
		s.logger.WithTraceID(ctx).Error("[用户] 删除用户失败", zap.String("user_id", req.UserId), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "删除用户失败")
	}

	s.logger.WithTraceID(ctx).Info("[用户] 删除用户成功", zap.String("user_id", req.UserId))
	return nil, nil
}

// ListUserIds 获取用户 ID 列表，group_id 不为空时返回该分组下的用户 ID，否则返回所有用户 ID
func (s *UserService) ListUserIds(ctx context.Context, req *pb.ListUserIdsRequest) (*pb.ListUserIdsResponse, error) {
	var userIDs []string

	if req.GroupId != "" {
		// 按分组查询关联表，取出 user_id
		err := s.db.WithContext(ctx).
			Model(&model.UserGroupRelation{}).
			Where("group_id = ?", req.GroupId).
			Order("created_at DESC").
			Pluck("user_id", &userIDs).Error
		if err != nil {
			s.logger.WithTraceID(ctx).Error("[用户] 按分组查询用户 ID 失败", zap.String("group_id", req.GroupId), zap.Error(err))
			return nil, errorx.New(errorx.CodeInternalError, "查询用户ID失败")
		}
	} else {
		// 返回所有用户 ID
		err := s.db.WithContext(ctx).
			Model(&model.Users{}).
			Order("created_at DESC").
			Pluck("id", &userIDs).Error
		if err != nil {
			s.logger.WithTraceID(ctx).Error("[用户] 查询所有用户 ID 失败", zap.Error(err))
			return nil, errorx.New(errorx.CodeInternalError, "查询用户ID失败")
		}
	}

	return &pb.ListUserIdsResponse{UserIds: userIDs}, nil
}

// ListUsers 列出用户
func (s *UserService) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	page := int32(1)
	pageSize := int32(10)
	if req.Pagination != nil {
		if req.Pagination.Page > 0 {
			page = req.Pagination.Page
		}
		if req.Pagination.PageSize > 0 {
			pageSize = req.Pagination.PageSize
		}
	}

	query := s.db.Model(&model.Users{})
	if req.Username != "" {
		query = query.Where("username LIKE ?", "%"+req.Username+"%")
	}
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}
	if req.Email != "" {
		query = query.Where("email LIKE ?", "%"+req.Email+"%")
	}
	if req.GroupId != "" {
		query = query.Joins("JOIN user_group_relations ON user_group_relations.user_id = users.id and user_group_relations.deleted_at is null").
			Where("user_group_relations.group_id = ?", req.GroupId)
	}
	if req.UserId != "" {
		query = query.Where("id = ?", req.UserId)
	}
	if req.UserType != "" {
		query = query.Where("user_type = ?", req.UserType)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		s.logger.WithTraceID(ctx).Error("[用户] 查询用户列表总数失败", zap.Error(err))
		return nil, err
	}

	var users []model.Users
	offset := (page - 1) * pageSize
	err := query.Offset(int(offset)).Limit(int(pageSize)).Order("created_at DESC").Find(&users).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[用户] 查询用户列表失败", zap.Error(err))
		return nil, err
	}

	// 批量查询用户的分组信息
	userIDs := make([]string, 0, len(users))
	for i := range users {
		userIDs = append(userIDs, users[i].ID.String())
	}

	type userGroupInfo struct {
		UserID    string
		GroupID   string
		GroupName string
	}
	var groupInfos []userGroupInfo
	if len(userIDs) > 0 {
		err = s.db.WithContext(ctx).
			Table("user_group_relations").
			Select("user_group_relations.user_id, user_group_relations.group_id, user_groups.name AS group_name").
			Joins("JOIN user_groups ON user_groups.id = user_group_relations.group_id AND user_groups.deleted_at IS NULL").
			Where("user_group_relations.user_id IN ? AND user_group_relations.deleted_at IS NULL", userIDs).
			Scan(&groupInfos).Error
		if err != nil {
			s.logger.WithTraceID(ctx).Error("[用户] 批量查询用户分组失败", zap.Error(err))
			return nil, err
		}
	}

	// 构建 userID → groupInfo 映射
	groupMap := make(map[string]*userGroupInfo, len(groupInfos))
	for i := range groupInfos {
		if _, ok := groupMap[groupInfos[i].UserID]; !ok {
			groupMap[groupInfos[i].UserID] = &groupInfos[i]
		}
	}

	// 类型转换，填充分组信息
	pbUsers := make([]*pb.User, 0, len(users))
	for i := range users {
		pbUser := modelUserToPb(&users[i])
		if g, ok := groupMap[users[i].ID.String()]; ok {
			pbUser.GroupId = g.GroupID
			pbUser.GroupName = g.GroupName
		}
		pbUsers = append(pbUsers, pbUser)
	}

	return &pb.ListUsersResponse{
		Users: pbUsers,
		Pagination: &pb.PaginationResponse{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: int32((total + int64(pageSize) - 1) / int64(pageSize)),
		},
	}, nil
}

func (s *UserService) queryUserByIdentifier(ctx context.Context, userID, email string) (*model.Users, error) {
	if userID == "" && email == "" {
		return nil, errorx.New(10030, "用户ID或邮箱不能为空")
	}

	query := s.db.WithContext(ctx)
	if userID != "" {
		query = query.Where("id = ?", userID)
	} else {
		query = query.Where("email = ?", email)
	}

	var u model.Users
	err := query.First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.New(10013, "用户不存在")
		}
		s.logger.WithTraceID(ctx).Error("[用户] 查询用户信息失败", zap.String("user_id", userID), zap.String("email", email), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "查询用户信息失败")
	}

	return &u, nil
}

func (s *UserService) fillUserGroupInfo(ctx context.Context, pbUser *pb.User, userID string) error {
	var groupInfo struct {
		GroupID   string
		GroupName string
	}
	err := s.db.WithContext(ctx).
		Table("user_group_relations").
		Select("user_group_relations.group_id, user_groups.name AS group_name").
		Joins("JOIN user_groups ON user_groups.id = user_group_relations.group_id AND user_groups.deleted_at IS NULL").
		Where("user_group_relations.user_id = ? AND user_group_relations.deleted_at IS NULL", userID).
		Limit(1).
		Scan(&groupInfo).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[用户] 查询用户分组失败", zap.String("user_id", userID), zap.Error(err))
		return errorx.New(errorx.CodeInternalError, "查询用户信息失败")
	}

	pbUser.GroupId = groupInfo.GroupID
	pbUser.GroupName = groupInfo.GroupName
	return nil
}

// GetUserByUserId 通过用户 ID 查询用户信息
func (s *UserService) GetUserByUserId(ctx context.Context, req *pb.GetUserByUserIdRequest) (*pb.GetUserByUserIdResponse, error) {
	u, err := s.queryUserByIdentifier(ctx, req.UserId, "")
	if err != nil {
		return nil, err
	}

	pbUser := modelUserToPb(u)
	err = s.fillUserGroupInfo(ctx, pbUser, u.ID.String())
	if err != nil {
		return nil, err
	}

	return &pb.GetUserByUserIdResponse{User: pbUser}, nil
}

// GetUserByIdentifier 通过 user_id 或 email 查询用户信息
func (s *UserService) GetUserByIdentifier(ctx context.Context, req *pb.GetUserByIdentifierRequest) (*pb.GetUserByIdentifierResponse, error) {
	u, err := s.queryUserByIdentifier(ctx, req.UserId, req.Email)
	if err != nil {
		return nil, err
	}

	pbUser := modelUserToPb(u)
	err = s.fillUserGroupInfo(ctx, pbUser, u.ID.String())
	if err != nil {
		return nil, err
	}

	return &pb.GetUserByIdentifierResponse{User: pbUser}, nil
}

// ChangePassword 修改密码
func (s *UserService) ChangePassword(ctx context.Context, req *pb.ChangePasswordRequest) (*pb.ChangePasswordResponse, error) {
	if req.OldPassword == "" {
		return nil, errorx.New(10062, "旧密码不能为空")
	}
	if req.NewPassword == "" || req.ReNewPassword == "" {
		return nil, errorx.New(10060, "新密码不能为空")
	}
	if req.NewPassword != req.ReNewPassword {
		return nil, errorx.New(10061, "两次输入的新密码不一致")
	}

	userID := csm_ctx.GetUserID(ctx)

	// 查询用户
	var u model.Users
	err := s.db.WithContext(ctx).Where("id = ?", userID).First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.New(10013, "用户不存在")
		}
		s.logger.WithTraceID(ctx).Error("[修改密码] 查询用户失败", zap.String("user_id", userID), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "修改密码失败")
	}

	verifyType := req.VerifyType
	if verifyType == "" {
		verifyType = "password"
	}

	switch verifyType {
	case "password":
		// 旧密码校验
		err = bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.OldPassword))
		if err != nil {
			return nil, errorx.New(10063, "旧密码错误")
		}
	case "email":
		// 校验邮箱验证码 req.VerifyCode (暂时不要支持)
		return nil, errorx.New(10064, "邮箱验证方式暂未开放")
	case "phone":
		//  校验手机验证码 req.VerifyCode (暂时不要支持)
		return nil, errorx.New(10065, "手机验证方式暂未开放")
	default:
		return nil, errorx.New(10066, "不支持的验证方式")
	}

	// 加密新密码
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[修改密码] 密码加密失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "修改密码失败")
	}

	err = s.db.WithContext(ctx).Model(&u).Update("password", string(hashed)).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[修改密码] 更新密码失败", zap.String("user_id", userID), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "修改密码失败")
	}

	s.logger.WithTraceID(ctx).Info("[修改密码] 修改密码成功", zap.String("user_id", userID))
	return &pb.ChangePasswordResponse{}, nil
}

// AdminChangePassword 管理员修改用户密码
func (s *UserService) AdminChangePassword(ctx context.Context, req *pb.AdminChangePasswordRequest) (*pb.AdminChangePasswordResponse, error) {
	if req.UserId == "" {
		return nil, errorx.New(10071, "用户ID不能为空")
	}
	if req.NewPassword == "" {
		return nil, errorx.New(10071, "密码不能为空")
	}
	if req.NewPassword != req.ReNewPassword {
		return nil, errorx.New(10073, "两次输入的新密码不一致")
	}

	// 查询用户
	var u model.Users
	err := s.db.WithContext(ctx).Where("id = ?", req.UserId).First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.New(10013, "用户不存在")
		}
		s.logger.WithTraceID(ctx).Error("[修改密码] 查询用户失败", zap.String("user_id", req.UserId), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "修改密码失败")
	}

	password, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		log.GetLogger().ErrorF("[管理员修改密码] 获取加密密码错误 err:%v", err)
		return nil, err
	}

	err = s.db.Model(&u).Update("password", string(password)).Error
	if err != nil {
		log.GetLogger().ErrorF("[管理员修改密码] 更新到数据库错误 err:%v", err)
		return nil, err
	}

	return &pb.AdminChangePasswordResponse{}, nil
}

// ticketPayload Redis 中存储的 ticket 数据
type ticketPayload struct {
	UserID    string `json:"userId"`
	AdminID   string `json:"adminId"`
	AdminName string `json:"adminName"`
}

// AdminGenerateTicket 管理员生成代登录 ticket（一次性，60 秒有效）
func (s *UserService) AdminGenerateTicket(ctx context.Context, req *pb.AdminGenerateTicketRequest) (*pb.AdminGenerateTicketResponse, error) {
	if req.TargetUserId == "" {
		return nil, errorx.New(10091, "目标用户 ID 不能为空")
	}

	// 查询目标用户
	var u model.Users
	if err := s.db.WithContext(ctx).Where("id = ?", req.TargetUserId).First(&u).Error; err != nil {
		log.GetLogger().Error("[代登录] 查询目标用户失败", zap.String("userId", req.TargetUserId), zap.Error(err))
		return nil, err
	}

	// 校验用户状态
	//if u.Status != "enable" {
	//	return nil, errorx.New(10093, "目标用户已被禁用")
	//}
	//if u.LoginStatus == cons.LoginLockedStatus {
	//	return nil, errorx.New(10094, "目标用户账号已被锁定")
	//}
	if u.UserType == "operator" {
		return nil, errorx.New(10095, "不允许代登录管理员账号")
	}

	// 生成 ticket
	ticket := uuid.New().String()

	// 序列化存储数据
	payload, _ := json.Marshal(ticketPayload{
		UserID:    req.TargetUserId,
		AdminID:   req.AdminId,
		AdminName: req.AdminName,
	})

	// 存入 Redis，TTL=60s，一次性使用
	key := fmt.Sprintf("admin:ticket:%s", ticket)
	if err := global.CSMRedis.Set(ctx, key, string(payload), 60*time.Second).Err(); err != nil {
		log.GetLogger().Error("[代登录] 存储 ticket 失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "生成代登录凭证失败")
	}

	// 读取配置中的跳转地址前缀，拼接完整 redirect URL
	endpoint := csm_cfg.GetConfig().Service.Endpoint
	redirectURL := endpoint + ticket

	log.GetLogger().Info("[代登录] ticket 已生成",
		zap.String("adminId", req.AdminId),
		zap.String("adminName", req.AdminName),
		zap.String("targetUserId", req.TargetUserId),
		zap.String("redirectUrl", redirectURL))

	return &pb.AdminGenerateTicketResponse{RedirectUrl: redirectURL}, nil
}

// RedeemTicket 兑换 ticket 获取目标用户的 JWT
func (s *UserService) RedeemTicket(ctx context.Context, req *pb.RedeemTicketRequest) (*pb.RedeemTicketResponse, error) {
	if req.Ticket == "" {
		return nil, errorx.New(10096, "ticket 不能为空")
	}

	key := fmt.Sprintf("admin:ticket:%s", req.Ticket)

	// 原子 GET+DEL，防止并发重放攻击
	val, err := global.CSMRedis.GetDel(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, errorx.New(10097, "ticket 无效或已过期")
		}
		log.GetLogger().Error("[代登录] 兑换 ticket 失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "兑换失败，请稍后重试")
	}

	// 解析 ticket 数据
	var payload ticketPayload
	err = json.Unmarshal([]byte(val), &payload)
	if err != nil {
		log.GetLogger().Error("[代登录] ticket 数据格式异常", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "ticket 数据异常")
	}

	// 获取目标用户最新信息
	var u model.Users
	err = s.db.WithContext(ctx).Where("id = ?", payload.UserID).First(&u).Error
	if err != nil {
		log.GetLogger().Error("[代登录] 查询目标用户失败", zap.String("userId", payload.UserID), zap.Error(err))
		return nil, err
	}

	// 再次校验状态（防止 ticket 生成后用户状态变更）
	//if u.Status != "enable" {
	//	return nil, errorx.New(10093, "目标用户已被禁用")
	//}
	//if u.LoginStatus == cons.LoginLockedStatus {
	//	return nil, errorx.New(10094, "目标用户账号已被锁定")
	//}

	// 生成 JWT，IsAdminLogin=true 确保后续所有操作日志对用户不可见
	token, err := auth.GenerateTokenWithExpiry(auth.BaseClaims{
		UserID:       u.ID.String(),
		Status:       u.Status,
		Username:     u.Username,
		Email:        u.Email,
		UserType:     u.UserType,
		LoginStatus:  u.LoginStatus,
		IsAdminLogin: true,
	}, 2*time.Hour)
	if err != nil {
		log.GetLogger().Error("[代登录] 生成 token 失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "生成 token 失败")
	}

	log.GetLogger().Info("[代登录] token 已生成",
		zap.String("adminId", payload.AdminID),
		zap.String("adminName", payload.AdminName),
		zap.String("targetUserId", payload.UserID))

	return &pb.RedeemTicketResponse{Token: token}, nil
}

// GetUserStats 获取用户统计信息
func (s *UserService) GetUserStats(ctx context.Context, req *pb.GetUserStatsRequest) (*pb.GetUserStatsResponse, error) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	type StatsResult struct {
		TotalUsers    int64
		LoggedInToday int64
	}

	var result StatsResult
	if err := s.db.WithContext(ctx).Model(&model.Users{}).
		Select("COUNT(*) AS total_users, SUM(CASE WHEN last_login_at >= ? THEN 1 ELSE 0 END) AS logged_in_today", todayStart).
		Scan(&result).Error; err != nil {
		s.logger.WithTraceID(ctx).Error("[用户统计] 查询用户统计信息失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "查询用户统计信息失败")
	}

	notLoggedInToday := result.TotalUsers - result.LoggedInToday
	if notLoggedInToday < 0 {
		notLoggedInToday = 0
	}

	s.logger.WithTraceID(ctx).Info("[用户统计] 查询用户统计信息成功",
		zap.Int64("total_users", result.TotalUsers),
		zap.Int64("logged_in_today", result.LoggedInToday),
		zap.Int64("not_logged_in_today", notLoggedInToday))

	return &pb.GetUserStatsResponse{
		TotalUsers:       result.TotalUsers,
		LoggedInToday:    result.LoggedInToday,
		NotLoggedInToday: notLoggedInToday,
	}, nil
}

// verifyCaptcha 校验图形验证码
func (s *UserService) verifyCaptcha(ctx context.Context, captchaId, captchaVal string) error {
	store := captcha.NewDefaultRedisStore().UseWithCtx(ctx)
	if !store.Verify(captchaId, captchaVal, true) {
		return errorx.New(10011, "图形验证码错误")
	}
	return nil
}

// findUser 按字段查询用户，统一处理未找到和查询失败
func (s *UserService) findUser(ctx context.Context, field, value string) (*model.Users, error) {
	var user model.Users
	err := s.db.Where(field+" = ?", value).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.New(10013, "用户不存在")
		}
		s.logger.WithTraceID(ctx).Error("[登录] 查询用户失败", zap.String(field, value), zap.Error(err))
		return nil, err
	}
	return &user, nil
}

// checkLock 检查账号是否处于锁定状态，锁定期已过则自动解锁
func (s *UserService) checkLock(ctx context.Context, user *model.Users) error {
	if user.LoginStatus != cons.LoginLockedStatus {
		return nil
	}
	// 锁定期未到期
	if user.LockedUntil != nil && time.Now().Before(*user.LockedUntil) {
		return errorx.New(10015, "因账号错误次数过多，账号已锁定，请联系在线客服")
	}
	// 锁定已过期，自动解锁
	if err := s.db.Model(user).Updates(map[string]interface{}{
		"login_status":          cons.LoginNormalStatus,
		"failed_login_attempts": 0,
		"locked_until":          nil,
	}).Error; err != nil {
		s.logger.WithTraceID(ctx).Error("[登录] 自动解锁失败", zap.Error(err))
	}
	user.LoginStatus = cons.LoginNormalStatus
	user.FailedLoginAttempts = 0
	user.LockedUntil = nil
	return nil
}

// verifyPasswordWithLock 校验 bcrypt 密码，并根据结果更新失败次数或锁定状态
func (s *UserService) verifyPasswordWithLock(ctx context.Context, user *model.Users, plain string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(plain)); err == nil {
		return nil
	}

	user.FailedLoginAttempts++
	updates := map[string]interface{}{"failedLoginAttempts": user.FailedLoginAttempts}

	if user.FailedLoginAttempts >= cons.LoginMaxFailAttempts {
		lockedUntil := time.Now().Add(cons.LoginLockDuration)
		user.LoginStatus = cons.LoginLockedStatus
		user.LockedUntil = &lockedUntil
		updates["login_status"] = cons.LoginLockedStatus
		updates["locked_until"] = lockedUntil
	}

	if dbErr := s.db.Model(user).Updates(updates).Error; dbErr != nil {
		s.logger.WithTraceID(ctx).Error("[登录] 更新登录失败信息失败", zap.Error(dbErr))
	}

	if user.LoginStatus == cons.LoginLockedStatus {
		return errorx.New(10015, "因账号错误次数过多，账号已锁定，请联系在线客服")
	}
	remaining := cons.LoginMaxFailAttempts - user.FailedLoginAttempts
	return errorx.New(10014, fmt.Sprintf(
		"%d分钟内密码错误次数超过%d次账号将被锁定，您还剩余次数%d次",
		int(cons.LoginLockDuration.Minutes()),
		cons.LoginMaxFailAttempts,
		remaining,
	))
}

// buildLoginResponse 更新最后登录时间、重置失败次数，生成 token
func (s *UserService) buildLoginResponse(ctx context.Context, user *model.Users) (*pb.LoginResponse, error) {
	now := time.Now()
	if err := s.db.Model(user).Updates(map[string]interface{}{
		"lastLoginAt":         now,
		"failedLoginAttempts": 0,
	}).Error; err != nil {
		s.logger.WithTraceID(ctx).Error("[登录] 更新登录时间失败", zap.Error(err))
	}
	var isAdmin = false
	if user.UserType == "operator" {
		isAdmin = true
	}

	token, err := auth.GenerateToken(auth.BaseClaims{
		UserID:       user.ID.String(),
		Status:       user.Status,
		Username:     user.Username,
		Email:        user.Email,
		UserType:     user.UserType,
		LoginStatus:  user.LoginStatus,
		IsAdminLogin: isAdmin,
	})
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[登录] 生成 token 失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "生成 token 失败")
	}
	s.logger.WithTraceID(ctx).Info("[登录] 登录成功", zap.String("user_id", user.ID.String()))
	return &pb.LoginResponse{Token: token}, nil
}

func (s *UserService) updateLoginInfo(ctx context.Context, user *model.Users) error {
	return s.db.Model(user).Updates(map[string]interface{}{
		"last_login_at":         time.Now(),
		"failed_login_attempts": 0,
	}).Error
}

// modelUserToPb 将 model.Users 转换为 pb.User
func modelUserToPb(u *model.Users) *pb.User {
	var phone, remark, lastLoginAt, lockedUntil, creatorID string
	if u.PhoneNumber != nil {
		phone = *u.PhoneNumber
	}
	if u.Remark != nil {
		remark = *u.Remark
	}
	if u.LastLoginAt != nil {
		lastLoginAt = u.LastLoginAt.Format(time.DateTime)
	}
	if u.LockedUntil != nil {
		lockedUntil = u.LockedUntil.Format(time.DateTime)
	}
	if u.CreatorID != nil {
		creatorID = u.CreatorID.String()
	}
	return &pb.User{
		Id:             u.ID.String(),
		CreatedAt:      u.CreatedAt.Format(time.DateTime),
		UpdatedAt:      u.UpdatedAt.Format(time.DateTime),
		Status:         u.Status,
		Username:       u.Username,
		Email:          u.Email,
		Phone:          phone,
		UserType:       u.UserType,
		IsRamUser:      u.IsRamUser,
		CreatorId:      creatorID,
		LoginStatus:    u.LoginStatus,
		LastLoginAt:    lastLoginAt,
		LockedUntil:    lockedUntil,
		AccessKeyCount: int64(u.AccessKeyCount),
		Remark:         remark,
	}
}

// 创建用户请求参数校验
func checkCreateUserReq(req *pb.CreateUserRequest) error {
	if req.Email == "" || req.Password == "" || req.RePassword == "" {
		return errorx.New(10000, "email或密码为空")
	}

	// 检查手机号
	//if req.Phone == "" {
	//	return errorx.New(1002, "手机号不能为空")
	//}

	// 判断两次密码是否一致
	if req.Password != req.RePassword {
		return errorx.New(10001, "两次密码不一致,请检查")
	}

	return nil
}

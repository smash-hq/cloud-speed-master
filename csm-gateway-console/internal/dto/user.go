package dto

import (
	"csm-common/errorx"
	"csm-common/utils"
	"csm-protocol/pb"
)

// LoginRequest 登录请求参数
// LoginType: 0=用户名登录 1=邮箱登录 2=手机号登录
type LoginRequest struct {
	LoginType  int    `json:"loginType"`                     // 登录方式
	Identifier string `json:"identifier" binding:"required"` // 账号标识：用户名 / 邮箱 / 手机号
	Password   string `json:"password"`                      // 密码
	CaptchaId  string `json:"captchaId"`                     // 图形验证码 ID
	Captcha    string `json:"captcha"`                       // 图形验证码
	VerifyCode string `json:"verifyCode"`                    // 邮箱验证码 / 短信验证码
}

// CaptchaResponse 验证码响应
type CaptchaResponse struct {
	CaptchaId     string `json:"captchaId"`
	PicPath       string `json:"picPath"`
	CaptchaLength int    `json:"captchaLength"`
	OpenCaptcha   bool   `json:"openCaptcha"`
}

// ListUsersRequest 查询用户列表请求参数
type ListUsersRequest struct {
	Page     int32  `form:"page"`
	PageSize int32  `form:"pageSize"`
	Username string `form:"username"`
	Status   string `form:"status"`
	Email    string `form:"email"`
	GroupId  string `form:"groupId"`
	UserId   string `form:"userId"`
	UserType string `form:"userType"`
}

// UpdateUserRequest 更新用户请求参数
type UpdateUserRequest struct {
	UserId      string `json:"userId"`
	Status      string `json:"status"`
	LoginStatus string `json:"loginStatus"`
	UserType    string `json:"userType"`
	Remark      string `json:"remark"`
}

// ChangePasswordRequest 修改密码请求参数
// VerifyType: password=旧密码验证(默认) email=邮箱验证码(预留) phone=手机验证码(预留)
type ChangePasswordRequest struct {
	OldPassword   string `json:"oldPassword"`
	NewPassword   string `json:"newPassword" binding:"required,min=6"`
	ReNewPassword string `json:"reNewPassword" binding:"required,min=6"`
	VerifyType    string `json:"verifyType"`
	VerifyCode    string `json:"verifyCode"`
}

// RegisterRequest 注册请求参数
// RegisterType: 0=图形验证码注册 1=邮箱验证码注册
type RegisterRequest struct {
	RegisterType int    `json:"registerType"` // 注册方式
	Username     string `json:"username" binding:"required"`
	Email        string `json:"email" binding:"required,email"`
	Phone        string `json:"phone"`
	Password     string `json:"password" binding:"required,min=6"`
	RePassword   string `json:"rePassword" binding:"required,min=6"`
	CaptchaId    string `json:"captchaId"`  // 图形验证码 ID（registerType=0 时必填）
	Captcha      string `json:"captcha"`    // 图形验证码（registerType=0 时必填）
	VerifyCode   string `json:"verifyCode"` // 邮箱验证码（registerType=1 时必填）
}

func (r *RegisterRequest) Check() error {
	if !utils.IsUsernameValid(r.Username) {
		return errorx.InvalidParam("不合法参数 %s", r.Username)
	}
	if r.Phone != "" {
		if !utils.IsValidPhone(r.Phone) {
			return errorx.InvalidParam("不合法参数 %s", r.Phone)
		}
	}
	return nil
}

// UserVO 用户响应视图
type UserVO struct {
	Id             string `json:"id"`
	CreatedAt      string `json:"createdAt"`
	UpdatedAt      string `json:"updatedAt"`
	Status         string `json:"status"`
	Username       string `json:"username"`
	Email          string `json:"email"`
	Phone          string `json:"phone"`
	UserType       string `json:"userType"`
	IsRamUser      bool   `json:"isRamUser"`
	CreatorId      string `json:"creatorId"`
	LoginStatus    string `json:"loginStatus"`
	LastLoginAt    string `json:"lastLoginAt"`
	LockedUntil    string `json:"lockedUntil"`
	AccessKeyCount int64  `json:"accessKeyCount"`
	Remark         string `json:"remark"`
	GroupId        string `json:"groupId"`
	GroupName      string `json:"groupName"`
}

// UserInfoVO 获取用户信息响应视图
type UserInfoVO struct {
	User    *UserVO  `json:"user"`
	RoleIds []string `json:"roleIds"`
}

// AdminCreateUserRequest 管理端创建用户请求参数
type AdminCreateUserRequest struct {
	Username   string `json:"username" binding:"required"`
	Email      string `json:"email" binding:"required,email"`
	Phone      string `json:"phone" binding:"omitempty,numeric,len=11"`
	Password   string `json:"password" binding:"required,min=6"`
	RePassword string `json:"rePassword" binding:"required,min=6"`
	Remark     string `json:"remark"`
	UserType   string `json:"userType"`
	GroupId    string `json:"groupId"`
}

// AdminChangePasswordRequest 管理员修改用户密码请求
type AdminChangePasswordRequest struct {
	UserId        string `json:"userId"`
	NewPassword   string `json:"newPassword" binding:"required,min=6"`
	ReNewPassword string `json:"reNewPassword" binding:"required,min=6"`
}

// AdminGenerateTicketRequest 管理员生成代登录 ticket 请求
type AdminGenerateTicketRequest struct {
	UserId string `json:"userId" binding:"required"`
}

// AdminGenerateTicketResponse 管理员生成代登录 ticket 响应
type AdminGenerateTicketResponse struct {
	RedirectUrl string `json:"redirectUrl"`
}

// RedeemTicketRequest 兑换 ticket 请求
type RedeemTicketRequest struct {
	Ticket string `form:"ticket" json:"ticket" binding:"required"`
}

// RedeemTicketResponse 兑换 ticket 响应
type RedeemTicketResponse struct {
	Token string `json:"token"`
}

// SendRegisterEmailCodeRequest 发送注册验证码请求
type SendRegisterEmailCodeRequest struct {
	Email          string `json:"email" binding:"required,email"`
	Username       string `json:"username" binding:"required"`
	IP             string
	TurnstileToken string `json:"turnstileToken" binding:"required"`
}

func (r *SendRegisterEmailCodeRequest) Check() error {
	if !utils.IsUsernameValid(r.Username) {
		return errorx.InvalidParam("不合法参数 %s", r.Username)
	}
	return nil
}

// SendResetPasswordEmailCodeRequest 发送重置密码验证码请求
type SendResetPasswordEmailCodeRequest struct {
	Email string `json:"email" binding:"required,email"`
	IP    string
}

// ResetPasswordRequest 重置密码请求
type ResetPasswordRequest struct {
	//Username      string `json:"username" binding:"required"`
	Email         string `json:"email" binding:"required,email"`
	VerifyCode    string `json:"verifyCode" binding:"required"`
	NewPassword   string `json:"newPassword" binding:"required,min=6"`
	ReNewPassword string `json:"reNewPassword" binding:"required,min=6"`
}

// ToUserVO pb.User → UserVO
func ToUserVO(u *pb.User) *UserVO {
	if u == nil {
		return nil
	}
	return &UserVO{
		Id:             u.Id,
		CreatedAt:      u.CreatedAt,
		UpdatedAt:      u.UpdatedAt,
		Status:         u.Status,
		Username:       u.Username,
		Email:          u.Email,
		Phone:          u.Phone,
		UserType:       u.UserType,
		IsRamUser:      u.IsRamUser,
		CreatorId:      u.CreatorId,
		LoginStatus:    u.LoginStatus,
		LastLoginAt:    u.LastLoginAt,
		LockedUntil:    u.LockedUntil,
		AccessKeyCount: u.AccessKeyCount,
		Remark:         u.Remark,
		GroupId:        u.GroupId,
		GroupName:      u.GroupName,
	}
}

// ToUserInfoVO pb.GetUserResponse → UserInfoVO
func ToUserInfoVO(resp *pb.GetUserResponse) *UserInfoVO {
	if resp == nil {
		return nil
	}
	return &UserInfoVO{
		User:    ToUserVO(resp.User),
		RoleIds: resp.RoleIds,
	}
}

// UserStatsResponse 用户统计信息响应
type UserStatsResponse struct {
	TotalUsers       int64 `json:"totalUsers"`       // 总用户数
	LoggedInToday    int64 `json:"loggedInToday"`    // 今日已登录用户数
	NotLoggedInToday int64 `json:"notLoggedInToday"` // 今日未登录用户数
}

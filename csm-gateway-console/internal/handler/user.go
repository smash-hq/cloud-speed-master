package handler

import (
	"strings"

	"csm-common/csm_ctx"
	"csm-common/response"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-gateway-console/internal/dto"
	"github.com/cloud-speed/csm-gateway-console/internal/service"
	"github.com/gin-gonic/gin"
)

// UserHandler 用户相关 HTTP 处理器
type UserHandler struct {
	*BaseHandler
	userService *service.UserService
}

// NewUserHandler 创建用户处理器
func NewUserHandler() *UserHandler {
	return &UserHandler{
		BaseHandler: NewBaseHandler(),
		userService: service.NewUserService(),
	}
}

// Close 关闭用户处理器使用的资源（UserService 包含 Turnstile HTTP 客户端）
func (h *UserHandler) Close() error {
	if h.userService != nil {
		return h.userService.Close()
	}
	return nil
}

// GetCaptcha 获取图像验证码
// @Summary      获取图像验证码
// @Description  获取图像验证码，登录和注册时携带 captchaId 和用户输入的验证码进行校验
// @Tags         用户管理
// @Produce      json
// @Success      200  {object}  response.Response{data=dto.CaptchaResponse}  "获取成功"
// @Failure      500  {object}  response.Response                            "服务器内部错误"
// @Router       /api/user/captcha [get]
func (h *UserHandler) GetCaptcha(c *gin.Context) {
	resp, err := h.userService.GetCaptcha(c.Request.Context())
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, dto.CaptchaResponse{
		CaptchaId:     resp.CaptchaId,
		PicPath:       resp.CaptchaImage,
		CaptchaLength: int(resp.CaptchaLength),
		OpenCaptcha:   resp.OpenCaptcha,
	})
}

// Login 用户登录
// @Summary      用户登录
// @Description  支持用户名、邮箱、手机号三种登录方式，通过 loginType 区分：0=用户名 1=邮箱 2=手机号
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        body  body      dto.LoginRequest                          true  "登录请求参数"
// @Success      200   {object}  response.Response{data=pb.LoginResponse}  "登录成功，返回 token"
// @Failure      400   {object}  response.Response                         "请求参数错误"
// @Failure      500   {object}  response.Response                         "服务器内部错误"
// @Router       /api/user/login [post]
func (h *UserHandler) Login(ctx *gin.Context) {
	var req dto.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(ctx, "请求参数错误："+err.Error())
		return
	}

	var res *pb.LoginResponse
	var err error

	switch req.LoginType {
	case 0:
		res, err = h.userService.LoginByUsername(ctx, &req)
	case 1:
		res, err = h.userService.LoginByEmail(ctx, &req)
	case 2:
		res, err = h.userService.LoginByPhone(ctx, &req)
	default:
		response.FailWithBadRequest(ctx, "不支持的登录方式")
		return
	}

	if err != nil {
		response.FailWithError(ctx, err)
		return
	}

	response.SuccessWithMessage(ctx, "登录成功", res)
}

// Logout 用户登出
// @Summary      用户登出
// @Description  使当前 token 失效，加入黑名单，后续携带该 token 的请求将被拒绝
// @Tags         用户管理
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  response.Response  "登出成功"
// @Failure      400  {object}  response.Response  "无效的认证格式"
// @Failure      401  {object}  response.Response  "未授权"
// @Failure      500  {object}  response.Response  "服务器内部错误"
// @Router       /api/user/logout [post]
func (h *UserHandler) Logout(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		response.FailWithBadRequest(c, "无效的认证格式")
		return
	}

	if err := h.userService.Logout(c.Request.Context(), parts[1]); err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "登出成功", nil)
}

// GetUserInfo 获取当前用户信息
// @Summary      获取当前用户信息
// @Description  获取当前登录用户的详细信息及已绑定的角色 ID 列表，用户 ID 从 JWT token 中解析
// @Tags         用户管理
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  response.Response{data=pb.GetUserResponse}  "获取成功"
// @Failure      401  {object}  response.Response                           "未授权"
// @Failure      500  {object}  response.Response                           "服务器内部错误"
// @Router       /api/user/info [get]
func (h *UserHandler) GetUserInfo(ctx *gin.Context) {
	user, err := h.userService.GetUser(ctx.Request.Context())
	if err != nil {
		response.FailWithError(ctx, err)
		return
	}

	response.Success(ctx, dto.ToUserInfoVO(user))
}

// GetUserById 通过用户 ID 查询用户信息
// @Summary      通过用户 ID 查询用户信息
// @Description  根据指定的用户 ID 查询该用户的详细信息
// @Tags         用户管理
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string             true  "用户 ID（UUID）"
// @Success      200  {object}  response.Response  "查询成功"
// @Failure      400  {object}  response.Response  "请求参数错误"
// @Failure      401  {object}  response.Response  "未授权"
// @Failure      404  {object}  response.Response  "用户不存在"
// @Failure      500  {object}  response.Response  "服务器内部错误"
// @Router       /api/user/{id} [get]
func (h *UserHandler) GetUserById(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		response.FailWithBadRequest(c, "用户 ID 不能为空")
		return
	}

	userVO, err := h.userService.GetUserByUserId(c.Request.Context(), userID)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, userVO)
}

// ListUsers 查询用户列表
// @Summary      查询用户列表
// @Description  分页查询用户列表，支持按用户名、邮箱、状态过滤
// @Tags         用户管理
// @Produce      json
// @Security     BearerAuth
// @Param        page      query     int     false  "页码，默认 1"
// @Param        pageSize  query     int     false  "每页数量，默认 10"
// @Param        username  query     string  false  "用户名（模糊匹配）"
// @Param        email     query     string  false  "邮箱（模糊匹配）"
// @Param        status    query     string  false  "状态过滤"
// @Success      200       {object}  response.Response{data=response.PageData}  "查询成功"
// @Failure      400       {object}  response.Response                          "请求参数错误"
// @Failure      401       {object}  response.Response                          "未授权"
// @Failure      500       {object}  response.Response                          "服务器内部错误"
// @Router       /api/user/list [get]
func (h *UserHandler) ListUsers(c *gin.Context) {
	var req dto.ListUsersRequest
	if err := c.ShouldBind(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	resp, err := h.userService.ListUsers(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	voList := make([]*dto.UserVO, 0, len(resp.Users))
	for _, u := range resp.Users {
		voList = append(voList, dto.ToUserVO(u))
	}
	response.SuccessPage(c, voList, resp.Pagination.Total, int64(req.Page), int64(req.PageSize))
}

// ChangePassword 修改密码
// @Summary      修改密码
// @Description  修改当前登录用户的密码，默认使用旧密码验证，邮箱/手机验证码方式预留
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.ChangePasswordRequest  true  "修改密码请求参数"
// @Success      200   {object}  response.Response           "修改成功"
// @Failure      400   {object}  response.Response           "请求参数错误"
// @Failure      401   {object}  response.Response           "未授权"
// @Failure      500   {object}  response.Response           "服务器内部错误"
// @Router       /api/user/change-password [put]
func (h *UserHandler) ChangePassword(c *gin.Context) {
	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	if err := h.userService.ChangePassword(c.Request.Context(), &req); err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "修改密码成功", nil)
}

// UpdateUser 更新用户
// @Summary      更新用户
// @Description  更新指定用户的状态或登录状态
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      string                true  "用户 ID（UUID）"
// @Param        body  body      dto.UpdateUserRequest  true  "更新请求参数"
// @Success      200   {object}  response.Response      "更新成功"
// @Failure      400   {object}  response.Response      "请求参数错误"
// @Failure      401   {object}  response.Response      "未授权"
// @Failure      500   {object}  response.Response      "服务器内部错误"
// @Router       /admin/api/user/{id} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		response.FailWithBadRequest(c, "用户 ID 不能为空")
		return
	}

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	if err := h.userService.UpdateUser(c.Request.Context(), userID, &req); err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// DeleteUser 删除用户
// @Summary      删除用户
// @Description  删除用户
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      string                true  "用户 ID（UUID）"
// @Param        body  body      dto.UpdateUserRequest  true  "删除请求参数"
// @Success      200   {object}  response.Response      "删除成功"
// @Failure      400   {object}  response.Response      "请求参数错误"
// @Failure      401   {object}  response.Response      "未授权"
// @Failure      500   {object}  response.Response      "服务器内部错误"
// @Router       /admin/api/user/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		response.FailWithBadRequest(c, "用户 ID 不能为空")
		return
	}

	err := h.userService.DeleteUser(c.Request.Context(), userID)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// AdminCreateUser 管理端创建用户
// @Summary      管理端创建用户
// @Description  管理员直接创建用户账号，无需验证码
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.AdminCreateUserRequest  true  "创建用户请求参数"
// @Success      200   {object}  response.Response            "创建成功"
// @Failure      400   {object}  response.Response            "请求参数错误"
// @Failure      401   {object}  response.Response            "未授权"
// @Failure      500   {object}  response.Response            "服务器内部错误"
// @Router       /admin/api/user [post]
func (h *UserHandler) AdminCreateUser(c *gin.Context) {
	var req dto.AdminCreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	if err := h.userService.AdminCreateUser(c.Request.Context(), &req); err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "创建成功", nil)
}

// Register 用户注册
// @Summary      用户注册
// @Description  注册新用户账号，通过 registerType 区分：0=图形验证码注册 1=邮箱验证码注册
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        body  body      dto.RegisterRequest  true  "注册请求参数"
// @Success      200   {object}  response.Response    "注册成功"
// @Failure      400   {object}  response.Response    "请求参数错误"
// @Failure      500   {object}  response.Response    "服务器内部错误"
// @Router       /api/user/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	err := req.Check()
	if err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	if err := h.userService.ValidateRegisterBySysSetting(c.Request.Context(), &req); err != nil {
		response.FailWithError(c, err)
		return
	}

	switch req.RegisterType {
	case 0:
		err = h.userService.RegisterByCaptcha(c.Request.Context(), &req)
	case 1:
		err = h.userService.RegisterByEmailCode(c.Request.Context(), &req)
	default:
		response.FailWithBadRequest(c, "不支持的注册方式")
		return
	}

	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "注册成功", nil)
}

// AdminChangePassword 管理员修改密码
func (h *UserHandler) AdminChangePassword(c *gin.Context) {
	var req dto.AdminChangePasswordRequest
	if err := c.ShouldBind(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	err := h.userService.AdminChangePassword(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "修改成功", nil)
}

// AdminGenerateTicket 管理员生成代登录 ticket
func (h *UserHandler) AdminGenerateTicket(c *gin.Context) {
	var req dto.AdminGenerateTicketRequest
	if err := c.ShouldBind(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	adminID := csm_ctx.GetUserID(c.Request.Context())
	adminName := csm_ctx.GetUserName(c.Request.Context())

	ticket, err := h.userService.AdminGenerateTicket(c.Request.Context(), adminID, adminName, req.UserId)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, dto.AdminGenerateTicketResponse{RedirectUrl: ticket})
}

// SendRegisterEmailCode 发送注册验证码
func (h *UserHandler) SendRegisterEmailCode(c *gin.Context) {
	var req dto.SendRegisterEmailCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	err := req.Check()
	if err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	// 获取请求 IP
	req.IP = c.ClientIP()
	if err := h.userService.SendRegisterEmailCode(c.Request.Context(), &req); err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "验证码已发送", nil)
}

// SendResetPasswordEmailCode 发送重置密码验证码
func (h *UserHandler) SendResetPasswordEmailCode(c *gin.Context) {
	var req dto.SendResetPasswordEmailCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	req.IP = c.ClientIP()
	if err := h.userService.SendResetPasswordEmailCode(c.Request.Context(), &req); err != nil {
		response.FailWithError(c, err)
		return
	}
	response.SuccessWithMessage(c, "验证码已发送", nil)
}

// ResetPassword 重置密码
func (h *UserHandler) ResetPassword(c *gin.Context) {
	var req dto.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	if err := h.userService.ResetPassword(c.Request.Context(), &req); err != nil {
		response.FailWithError(c, err)
		return
	}
	response.SuccessWithMessage(c, "重置密码成功", nil)
}

// RedeemTicket 兑换 ticket 获取用户 JWT
func (h *UserHandler) RedeemTicket(c *gin.Context) {
	var req dto.RedeemTicketRequest
	if err := c.ShouldBind(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	token, err := h.userService.RedeemTicket(c.Request.Context(), req.Ticket)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, dto.RedeemTicketResponse{Token: token})
}

// GetUserStats 获取用户统计信息
// @Summary      获取用户统计信息
// @Description  统计所有用户信息：总用户数、今日已登录用户数、今日未登录用户数
// @Tags         用户管理
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  response.Response{data=dto.UserStatsResponse}  "获取成功"
// @Failure      401  {object}  response.Response                               "未授权"
// @Failure      500  {object}  response.Response                               "服务器内部错误"
// @Router       /admin/account/stats [get]
func (h *UserHandler) GetUserStats(c *gin.Context) {
	resp, err := h.userService.GetUserStats(c.Request.Context())
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, dto.UserStatsResponse{
		TotalUsers:       resp.TotalUsers,
		LoggedInToday:    resp.LoggedInToday,
		NotLoggedInToday: resp.NotLoggedInToday,
	})
}

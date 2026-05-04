package handler

import (
	"csm-common/response"

	"github.com/cloud-speed/csm-gateway-console/internal/dto"
	"github.com/cloud-speed/csm-gateway-console/internal/service"
	"github.com/gin-gonic/gin"
)

// AccountHandler 云厂商账号 HTTP 处理器
type AccountHandler struct {
	*BaseHandler
	accountService *service.AccountService
}

// NewAccountHandler 创建账号处理器
func NewAccountHandler() *AccountHandler {
	return &AccountHandler{
		BaseHandler:    NewBaseHandler(),
		accountService: service.NewAccountService(),
	}
}

// ListCloudVendorAccounts 查询云厂商账号列表
// @Summary      查询云厂商账号列表
// @Description  分页查询云厂商账号列表，支持按用户 ID、厂商类型、管理类型、状态等过滤
// @Tags         云厂商账号管理
// @Produce      json
// @Security     BearerAuth
// @Param        page         query     int32   false  "页码，默认 1"
// @Param        pageSize     query     int32   false  "每页数量，默认 10"
// @Param        vendorType   query     string  false  "厂商类型：Aliyun, Tencent, Huawei, Aws, Azure, GCP"
// @Param        manageType   query     int32   false  "管理类型：0-未指定，1-申请新账号，2-托管已有账号"
// @Param        status       query     string  false  "账号状态：Disabled-禁用，Enabled-启用"
// @Param        applyStatus  query     string  false  "申请状态：Pending-待审核，Approved-审核通过，Rejected-审核拒绝，Opening-开通中，Opened-已开通"
// @Success      200          {object}  response.Response{data=response.PageData}  "查询成功"
// @Failure      400          {object}  response.Response                          "请求参数错误"
// @Failure      401          {object}  response.Response                          "未授权"
// @Failure      500          {object}  response.Response                          "服务器内部错误"
// @Router       /resource/account/vendors [get]
func (h *AccountHandler) ListCloudVendorAccounts(c *gin.Context) {
	var req dto.ListCloudVendorAccountsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	resp, err := h.accountService.ListCloudVendorAccounts(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	voList := make([]*dto.CloudVendorAccountVO, 0, len(resp.Accounts))
	for _, acc := range resp.Accounts {
		voList = append(voList, dto.ToCloudVendorAccountVO(acc))
	}

	response.SuccessPage(c, voList, resp.Pagination.Total, int64(req.Page), int64(req.PageSize))
}

// GetCloudVendorAccount 获取云厂商账号详情
// @Summary      获取云厂商账号详情
// @Description  根据账号 ID 获取云厂商账号的详细信息
// @Tags         云厂商账号管理
// @Produce      json
// @Security     BearerAuth
// @Param        id  path      string  true  "账号 ID（UUID 格式）"
// @Success      200  {object}  response.Response{data=dto.CloudVendorAccountVO}  "获取成功"
// @Failure      400  {object}  response.Response                                 "请求参数错误"
// @Failure      401  {object}  response.Response                                 "未授权"
// @Failure      404  {object}  response.Response                                 "账号不存在"
// @Failure      500  {object}  response.Response                                 "服务器内部错误"
// @Router       /resource/account/vendors/:id [get]
func (h *AccountHandler) GetCloudVendorAccount(c *gin.Context) {
	id := c.Param("id")

	resp, err := h.accountService.GetCloudVendorAccount(c.Request.Context(), id)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, dto.ToCloudVendorAccountVO(resp.Account))
}

// CreateCloudVendorAccount 创建云厂商账号（托管模式）
// @Summary      创建云厂商账号（托管模式）
// @Description  托管已有的云厂商账号，需要提供认证信息（JSON 格式）
// @Tags         云厂商账号管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.CreateCloudVendorAccountRequest            true  "账号信息"
// @Success      200   {object}  response.Response{data=dto.CloudVendorAccountVO}  "创建成功"
// @Failure      400   {object}  response.Response                                 "请求参数错误"
// @Failure      401   {object}  response.Response                                 "未授权"
// @Failure      500   {object}  response.Response                                 "服务器内部错误"
// @Router       /resource/account/vendors [post]
func (h *AccountHandler) CreateCloudVendorAccount(c *gin.Context) {
	var req dto.CreateCloudVendorAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	if err := req.ValidateParams(); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	resp, err := h.accountService.CreateCloudVendorAccount(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "账号创建成功", dto.ToCloudVendorAccountVO(resp.Account))
}

// UpdateCloudVendorAccount 更新云厂商账号
// @Summary      更新云厂商账号
// @Description  更新云厂商账号的基本信息或认证信息
// @Tags         云厂商账号管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path    string                                    true  "账号 ID（UUID 格式）"
// @Param        body  body    dto.UpdateCloudVendorAccountRequest       true  "账号信息"
// @Success      200   {object}  response.Response{data=dto.CloudVendorAccountVO}  "更新成功"
// @Failure      400   {object}  response.Response                                 "请求参数错误"
// @Failure      401   {object}  response.Response                                 "未授权"
// @Failure      404   {object}  response.Response                                 "账号不存在"
// @Failure      500   {object}  response.Response                                 "服务器内部错误"
// @Router       /resource/account/vendors/:id [put]
func (h *AccountHandler) UpdateCloudVendorAccount(c *gin.Context) {
	id := c.Param("id")

	var req dto.UpdateCloudVendorAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	if err := req.ValidateParams(); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	req.ID = id

	resp, err := h.accountService.UpdateCloudVendorAccount(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "账号更新成功", dto.ToCloudVendorAccountVO(resp.Account))
}

// DeleteCloudVendorAccount 删除云厂商账号
// @Summary      删除云厂商账号
// @Description  删除指定的云厂商账号（软删除）
// @Tags         云厂商账号管理
// @Produce      json
// @Security     BearerAuth
// @Param        id  path      string  true  "账号 ID（UUID）"
// @Success      200  {object}  response.Response  "删除成功"
// @Failure      400  {object}  response.Response  "请求参数错误"
// @Failure      401  {object}  response.Response  "未授权"
// @Failure      404  {object}  response.Response  "账号不存在"
// @Failure      500  {object}  response.Response  "服务器内部错误"
// @Router       /resource/account/vendors/:id [delete]
func (h *AccountHandler) DeleteCloudVendorAccount(c *gin.Context) {
	id := c.Param("id")

	_, err := h.accountService.DeleteCloudVendorAccount(c.Request.Context(), id)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "账号删除成功", nil)
}

// VerifyCloudVendorAccount 验证云厂商账号
// @Summary      验证云厂商账号
// @Description  验证云厂商账号的认证信息是否有效
// @Tags         云厂商账号管理
// @Produce      json
// @Security     BearerAuth
// @Param        id  path      string                          true  "账号 ID（UUID 格式）"
// @Success      200  {object}  response.Response{data=object}  "验证结果"
// @Failure      400  {object}  response.Response               "请求参数错误"
// @Failure      401  {object}  response.Response               "未授权"
// @Failure      404  {object}  response.Response               "账号不存在"
// @Failure      500  {object}  response.Response               "服务器内部错误"
// @Router       /resource/account/vendors/:id/verify [post]
func (h *AccountHandler) VerifyCloudVendorAccount(c *gin.Context) {
	id := c.Param("id")

	resp, err := h.accountService.VerifyCloudVendorAccount(c.Request.Context(), id)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, gin.H{
		"verified": resp.Verified,
		"message":  resp.Message,
	})
}

// ApplyCloudVendorAccount 申请云厂商账号（平台托管模式）
// @Summary      申请云厂商账号（平台托管模式）
// @Description  申请开通新的云厂商账号，由平台代为管理和开通
// @Tags         云厂商账号管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.ApplyCloudVendorAccountRequest           true  "申请信息"
// @Success      200   {object}  response.Response{data=object}               "申请提交成功"
// @Failure      400   {object}  response.Response                            "请求参数错误"
// @Failure      401   {object}  response.Response                            "未授权"
// @Failure      500   {object}  response.Response                            "服务器内部错误"
// @Router       /resource/account/applies [post]
func (h *AccountHandler) ApplyCloudVendorAccount(c *gin.Context) {
	var req dto.ApplyCloudVendorAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	if err := req.ValidateParams(); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	resp, err := h.accountService.ApplyCloudVendorAccount(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "申请提交成功，请等待审核", gin.H{
		"applyId": resp.Apply.Id,
	})
}

// ListCloudVendorApplies 查询账号申请列表
// @Summary      查询账号申请列表
// @Description  分页查询云厂商账号申请记录，支持按厂商类型和审核状态过滤
// @Tags         云厂商账号管理
// @Produce      json
// @Security     BearerAuth
// @Param        page         query    int32   false  "页码，默认 1"
// @Param        pageSize     query    int32   false  "每页数量，默认 10"
// @Param        vendorType   query    string  false  "厂商类型：Aliyun, Tencent, Huawei, Aws, Azure, GCP"
// @Param        applyStatus  query    string  false  "申请状态：Pending-待审核，Approved-审核通过，Rejected-审核拒绝，Opening-开通中，Opened-已开通"
// @Success      200          {object}  response.Response{data=response.PageData}  "查询成功"
// @Failure      400          {object}  response.Response                          "请求参数错误"
// @Failure      401          {object}  response.Response                          "未授权"
// @Failure      500          {object}  response.Response                          "服务器内部错误"
// @Router       /resource/account/applies [get]
func (h *AccountHandler) ListCloudVendorApplies(c *gin.Context) {
	var req dto.ListCloudVendorAppliesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	resp, err := h.accountService.ListCloudVendorApplies(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	voList := make([]*dto.CloudVendorApplyVO, 0, len(resp.Applies))
	for _, apply := range resp.Applies {
		voList = append(voList, dto.ToCloudVendorApplyVO(apply))
	}

	response.SuccessPage(c, voList, resp.Pagination.Total, int64(req.Page), int64(req.PageSize))
}

// AuditCloudVendorApply 审核账号申请
// @Summary      审核账号申请
// @Description  审核云厂商账号申请，可通过或拒绝
// @Tags         云厂商账号管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path    string                                   true  "申请 ID（UUID 格式）"
// @Param        body  body    dto.AuditCloudVendorApplyRequest         true  "审核信息"
// @Success      200   {object}  response.Response{data=object}         "审核成功"
// @Failure      400   {object}  response.Response                      "请求参数错误"
// @Failure      401   {object}  response.Response                      "未授权"
// @Failure      404   {object}  response.Response                      "申请不存在"
// @Failure      500   {object}  response.Response                      "服务器内部错误"
// @Router       /resource/account/applies/:id/audit [post]
func (h *AccountHandler) AuditCloudVendorApply(c *gin.Context) {
	id := c.Param("id")

	var req dto.AuditCloudVendorApplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	if err := req.ValidateParams(); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	req.ID = id
	resp, err := h.accountService.AuditCloudVendorApply(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "审核成功", gin.H{
		"applyId":     resp.Apply.Id,
		"applyStatus": resp.Apply.ApplyStatus,
	})
}

// InputCloudVendorCredentials 录入云厂商账号密钥
// @Summary      录入云厂商账号密钥（审批后）
// @Description  管理员录入云厂商账号的认证信息（AccessKey/SecretKey 等），录入后系统会自动验证
// @Tags         云厂商账号管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body   body    dto.InputCloudVendorCredentialsRequest          true  "密钥信息"
// @Success      200    {object} response.Response{data=dto.InputCloudVendorCredentialsResponse}  "录入成功"
// @Failure      400    {object} response.Response                              "请求参数错误"
// @Failure      401    {object} response.Response                              "未授权"
// @Failure      404    {object} response.Response                              "账号不存在"
// @Failure      500    {object} response.Response                              "服务器内部错误"
// @Router       /resource/account/credentials [post]
func (h *AccountHandler) InputCloudVendorCredentials(c *gin.Context) {
	var req dto.InputCloudVendorCredentialsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	if err := req.ValidateParams(); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	resp, err := h.accountService.InputCloudVendorCredentials(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, resp)
}

// GetAccountStatistics 获取云厂商账号统计信息
// @Summary      获取云厂商账号统计信息
// @Description  统计所有云厂商账号的数量，支持按厂商类型分类统计和总量统计
// @Tags         云厂商账号管理
// @Produce      json
// @Security     BearerAuth
// @Param        userId  query     string  false  "用户 ID（可选，不传则统计所有账号）"
// @Success      200     {object}  response.Response{data=dto.GetAccountStatisticsResponse}  "获取成功"
// @Failure      400     {object}  response.Response                                        "请求参数错误"
// @Failure      401     {object}  response.Response                                        "未授权"
// @Failure      500     {object}  response.Response                                        "服务器内部错误"
// @Router       /resource/account/vendors/statistics [get]
func (h *AccountHandler) GetAccountStatistics(c *gin.Context) {
	var req dto.GetAccountStatisticsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	resp, err := h.accountService.GetAccountStatistics(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	// 转换为 VO
	vo := &dto.GetAccountStatisticsResponse{
		TotalAccounts:   resp.TotalAccounts,
		TotalByVendor:   dto.ToVendorTypeStatisticVOList(resp.TotalByVendor),
		EnabledCount:    resp.EnabledCount,
		DisabledCount:   resp.DisabledCount,
		VerifiedCount:   resp.VerifiedCount,
		UnverifiedCount: resp.UnverifiedCount,
	}

	response.Success(c, vo)
}

// GetVendorAccountStats 获取云厂商账户统计信息
// @Summary      获取云厂商账户统计信息
// @Description  统计所有云厂商账户信息：总账户数、已验证账户数、按厂商分类的账户数
// @Tags         云厂商账号管理
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  response.Response{data=dto.VendorAccountStatsResponse}  "获取成功"
// @Failure      401  {object}  response.Response                                        "未授权"
// @Failure      500  {object}  response.Response                                        "服务器内部错误"
// @Router       /admin/vendor-account/stats [get]
func (h *AccountHandler) GetVendorAccountStats(c *gin.Context) {
	resp, err := h.accountService.GetAccountStatistics(c.Request.Context(), &dto.GetAccountStatisticsRequest{})
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	// 转换为简洁的统计响应
	vendorBreakdown := make([]*dto.VendorStatItem, 0, len(resp.TotalByVendor))
	for _, v := range resp.TotalByVendor {
		vendorBreakdown = append(vendorBreakdown, &dto.VendorStatItem{
			VendorType: v.VendorType,
			Count:      v.Total,
		})
	}

	response.Success(c, dto.VendorAccountStatsResponse{
		TotalAccounts:    resp.TotalAccounts,
		VerifiedAccounts: resp.VerifiedCount,
		VendorBreakdown:  vendorBreakdown,
	})
}

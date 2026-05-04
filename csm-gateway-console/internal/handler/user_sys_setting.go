package handler

import (
	"csm-common/response"

	"github.com/cloud-speed/csm-gateway-console/internal/dto"
	"github.com/cloud-speed/csm-gateway-console/internal/service"
	"github.com/gin-gonic/gin"
)

// UserSysSettingHandler 系统设置 HTTP 处理器
// 负责管理员侧系统设置的列表、详情、更新接口
type UserSysSettingHandler struct {
	*BaseHandler
	userSysSettingService *service.UserSysSettingService
}

// NewUserSysSettingHandler 创建系统设置处理器
func NewUserSysSettingHandler() *UserSysSettingHandler {
	return &UserSysSettingHandler{
		BaseHandler:           NewBaseHandler(),
		userSysSettingService: service.NewUserSysSettingService(),
	}
}

// GetSysSettingList 获取系统设置列表
// @Summary      获取系统设置列表
// @Description  分页查询系统设置，支持按 settingKey、settingTitle、groupName 过滤
// @Tags         系统设置
// @Produce      json
// @Security     BearerAuth
// @Param        page          query     int     false  "页码，默认 1"
// @Param        pageSize      query     int     false  "每页数量，默认 10"
// @Param        settingKey    query     string  false  "配置唯一标识 Key"
// @Param        settingTitle  query     string  false  "配置名称"
// @Param        groupName     query     string  false  "配置分组"
// @Success      200  {object}  response.Response{data=response.PageData}  "获取成功"
// @Failure      400  {object}  response.Response                          "请求参数错误"
// @Failure      500  {object}  response.Response                          "服务器内部错误"
// @Router       /admin/sys-setting/list [get]
func (h *UserSysSettingHandler) GetSysSettingList(c *gin.Context) {
	var req dto.ListSysSettingRequest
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

	resp, err := h.userSysSettingService.GetSysSettingList(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	list := make([]*dto.SysSettingVO, 0, len(resp.SysSettingIst))
	for _, item := range resp.SysSettingIst {
		list = append(list, &dto.SysSettingVO{
			Id:           item.Id,
			CreatedAt:    item.CreatedAt,
			UpdatedAt:    item.UpdatedAt,
			SettingTitle: item.SettingTitle,
			SettingKey:   item.SettingKey,
			SettingValue: item.SettingValue,
			GroupName:    item.GroupName,
			Description:  item.Description,
			Remark:       item.Remark,
		})
	}
	response.SuccessPage(c, list, resp.Pagination.Total, int64(resp.Pagination.Page), int64(resp.Pagination.PageSize))
}

// GetSysSetting 获取系统设置详情
// @Summary      获取系统设置详情
// @Description  通过 id 查询单个系统设置
// @Tags         系统设置
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "系统设置 ID"
// @Success      200  {object}  response.Response{data=dto.SysSettingVO}  "获取成功"
// @Failure      400  {object}  response.Response                         "请求参数错误"
// @Failure      500  {object}  response.Response                         "服务器内部错误"
// @Router       /admin/sys-setting/{id} [get]
func (h *UserSysSettingHandler) GetSysSetting(c *gin.Context) {
	var req dto.GetSysSettingRequest
	if err := c.ShouldBind(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	resp, err := h.userSysSettingService.GetSysSetting(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}
	response.Success(c, resp)
}

// UpdateSysSetting 更新系统设置
// @Summary      更新系统设置
// @Description  通过 id 更新系统设置的值和备注
// @Tags         系统设置
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      string                       true  "系统设置 ID"
// @Param        body  body      dto.UpdateSysSettingRequest  true  "更新内容"
// @Success      200   {object}  response.Response            "更新成功"
// @Failure      400   {object}  response.Response            "请求参数错误"
// @Failure      500   {object}  response.Response            "服务器内部错误"
// @Router       /admin/sys-setting/{id} [put]
func (h *UserSysSettingHandler) UpdateSysSetting(c *gin.Context) {
	var req dto.UpdateSysSettingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	err := h.userSysSettingService.UpdateSysSetting(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}
	response.SuccessWithMessage(c, "更新成功", nil)
}

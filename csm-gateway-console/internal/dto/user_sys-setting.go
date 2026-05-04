package dto

type ListSysSettingRequest struct {
	Page         int32  `form:"page"`
	PageSize     int32  `form:"pageSize"`
	SettingKey   string `form:"settingKey"`
	SettingTitle string `form:"settingTitle"`
	GroupName    string `form:"groupName"`
}

type GetSysSettingRequest struct {
	Id         string `json:"id" form:"id"`
	SettingKey string `json:"settingKey" form:"settingKey"`
}

type UpdateSysSettingRequest struct {
	Id           string `json:"id" binding:"required"`
	SettingValue string `json:"settingValue" binding:"required"`
	Remark       string `json:"remark"`
}

type SysSettingVO struct {
	Id           string `json:"id"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
	SettingTitle string `json:"settingTitle"`
	SettingKey   string `json:"settingKey"`
	SettingValue string `json:"settingValue"`
	GroupName    string `json:"groupName"`
	Description  string `json:"description"`
	Remark       string `json:"remark"`
}

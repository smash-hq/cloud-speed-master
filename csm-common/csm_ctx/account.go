package csm_ctx

// AccountContext 账户上下文（固定参数）
// 用于在资源操作中传递账户相关信息
type AccountContext struct {
	AccountID string `json:"accountId"` // 云厂商账号 ID（UUID 格式）
	UserID    string `json:"userId"`    // 操作用户ID（UUID 格式）
}

// NewAccountContext 创建账户上下文
func NewAccountContext(accountID, userID string) *AccountContext {
	return &AccountContext{
		AccountID: accountID,
		UserID:    userID,
	}
}

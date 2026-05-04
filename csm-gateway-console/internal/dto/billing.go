package dto

import (
	"csm-common/utils"

	"csm-protocol/pb"
)

// PaginationResponse 分页响应
type PaginationResponse struct {
	Total    int64 `json:"total"`    // 总数
	Page     int64 `json:"page"`     // 页码
	PageSize int64 `json:"pageSize"` // 每页数量
}

// ============ 余额查询相关 ============

// BalanceResponse 余额响应
type BalanceResponse struct {
	UserID         string `json:"userId"`         // 用户 ID
	Balance        string `json:"balance"`        // 可用余额（元，如 "100.00"）
	FreezeAmount   string `json:"freezeAmount"`   // 冻结金额（元，如 "10.00"）
	Currency       string `json:"currency"`       // 货币类型：CNY/USD
	CreditLimit    string `json:"creditLimit"`    // 信用额度（元）
	ConsumedCredit string `json:"consumedCredit"` // 已消耗信用额度（元）
	AvailableFunds string `json:"availableFunds"` // 可用资金（元）
	AlertThreshold string `json:"alertThreshold"` // 警戒线阈值（元）
	AccountStatus  string `json:"accountStatus"`  // 账户状态：normal/balance_warning/credit_warning/overdue_suspended
}

// BalanceDetailResponse 余额详情响应
type BalanceDetailResponse struct {
	Balance *BalanceResponse `json:"balance"` // 余额信息
}

// ============ 订单相关 ============

// OrderResponse 订单响应
type OrderResponse struct {
	OrderID     string `json:"orderId"`     // 订单 ID (UUID)
	OrderNo     string `json:"orderNo"`     // 订单号
	UserID      string `json:"userId"`      // 用户 ID
	Amount      string `json:"amount"`      // 订单金额（元，如 "100.00"）
	Status      string `json:"status"`      // 订单状态：pending/paid/canceled/refunded
	OrderType   string `json:"orderType"`   // 订单类型：recharge/product/refund
	ProductType string `json:"productType"` // 产品类型
	ProductID   string `json:"productId"`   // 产品 ID (UUID)
	Description string `json:"description"` // 订单描述
	PaidAt      string `json:"paidAt"`      // 支付时间 (yyyy-MM-dd HH:mm:ss)
	ExpiredAt   string `json:"expiredAt"`   // 过期时间 (yyyy-MM-dd HH:mm:ss)
	CreatedAt   string `json:"createdAt"`   // 创建时间 (yyyy-MM-dd HH:mm:ss)
}

// CreateOrderRequest 创建订单请求
type CreateOrderRequest struct {
	Amount      string `json:"amount" binding:"required"`    // 订单金额（元，如 "100.00"）
	OrderType   string `json:"orderType" binding:"required"` // 订单类型：recharge/product/refund
	ProductType string `json:"productType"`                  // 产品类型
	ProductID   int64  `json:"productId"`                    // 产品 ID
	Description string `json:"description"`                  // 订单描述
	ExternalID  string `json:"externalId"`                   // 外部幂等 ID
	ExpiredAt   int64  `json:"expiredAt"`                    // 过期时间戳（秒）
}

// ListOrdersRequest 列出订单请求
type ListOrdersRequest struct {
	Status    string `json:"status" form:"status"`       // 订单状态：pending/paid/cancelled/refunded
	OrderType string `json:"orderType" form:"orderType"` // 订单类型：recharge/product/refund
	StartTime string `json:"startTime" form:"startTime"` // 开始时间（格式：2025-07-19）
	EndTime   string `json:"endTime" form:"endTime"`     // 结束时间（格式：2025-07-19）
	Page      int32  `json:"page" form:"page"`           // 页码
	PageSize  int32  `json:"pageSize" form:"pageSize"`   // 每页数量
}

// GetStartTimeUnix 获取开始时间的 Unix 时间戳
func (r *ListOrdersRequest) GetStartTimeUnix() (int64, error) {
	if r.StartTime == "" {
		return 0, nil
	}
	return utils.ParseDateToUnix(r.StartTime)
}

// GetEndTimeUnix 获取结束时间的 Unix 时间戳
func (r *ListOrdersRequest) GetEndTimeUnix() (int64, error) {
	if r.EndTime == "" {
		return 0, nil
	}
	return utils.ParseDateToUnix(r.EndTime)
}

// PayOrderRequest 支付订单请求
type PayOrderRequest struct {
	OrderNo       string `json:"orderNo" binding:"required"`       // 订单号
	PaymentMethod string `json:"paymentMethod" binding:"required"` // 支付方式：balance/alipay/wechat/bank_transfer
	TransactionNo string `json:"transactionNo"`                    // 第三方交易号（第三方支付时必填）
}

// CancelOrderRequest 取消订单请求
type CancelOrderRequest struct {
	OrderNo     string `json:"orderNo"`     // 订单号（从 URL 参数获取）
	Description string `json:"description"` // 取消原因
}

// RefundOrderRequest 退款订单请求
type RefundOrderRequest struct {
	OrderNo      string `json:"orderNo" binding:"required"`     // 原订单号
	RefundAmount string `json:"refundAmount"`                   // 退款金额（元，如 "100.00"，不传则全额退款）
	Description  string `json:"description" binding:"required"` // 退款原因
	ExternalID   string `json:"externalId"`                     // 外部幂等 ID
}

// ConfirmRefundRequest 管理员确认退款请求
type ConfirmRefundRequest struct {
	RefundID string `json:"refundId" binding:"required"` // 退款记录 ID (UUID)
}

// RejectRefundRequest 管理员拒绝退款请求
type RejectRefundRequest struct {
	RefundID string `json:"refundId" binding:"required"` // 退款记录 ID (UUID)
	Reason   string `json:"reason" binding:"required"`   // 拒绝原因
}

// ListRefundRecordsRequest 查询退款记录列表请求
type ListRefundRecordsRequest struct {
	UserID    string `json:"userId" form:"userId"`       // 可选，指定用户
	Status    *int32 `json:"status" form:"status"`       // 退款状态：0-待处理，1-已处理，2-已拒绝
	StartTime string `json:"startTime" form:"startTime"` // 开始时间（格式：2025-07-19）
	EndTime   string `json:"endTime" form:"endTime"`     // 结束时间（格式：2025-07-19）
	Page      int32  `json:"page" form:"page"`           // 页码
	PageSize  int32  `json:"pageSize" form:"pageSize"`   // 每页数量
}

// GetStartTimeUnix 获取开始时间的 Unix 时间戳
func (r *ListRefundRecordsRequest) GetStartTimeUnix() (int64, error) {
	if r.StartTime == "" {
		return 0, nil
	}
	return utils.ParseDateToUnix(r.StartTime)
}

// GetEndTimeUnix 获取结束时间的 Unix 时间戳
func (r *ListRefundRecordsRequest) GetEndTimeUnix() (int64, error) {
	if r.EndTime == "" {
		return 0, nil
	}
	return utils.ParseDateToUnix(r.EndTime)
}

// PayOrderResponse 支付订单响应
type PayOrderResponse struct {
	Order   *OrderResponse   `json:"order"`   // 订单信息
	Balance *BalanceResponse `json:"balance"` // 支付后余额
}

// RefundOrderResponse 退款订单响应
type RefundOrderResponse struct {
	Order        *OrderResponse   `json:"order"`        // 订单信息
	RefundRecord *RefundRecord    `json:"refundRecord"` // 退款记录
	Balance      *BalanceResponse `json:"balance"`      // 退款后余额
}

// RefundRecord 退款记录
type RefundRecord struct {
	RefundID     string `json:"refundId"`     // 退款 ID (UUID)
	UserID       string `json:"userId"`       // 用户 ID
	OrderID      string `json:"orderId"`      // 原订单 ID (UUID)
	OrderNo      string `json:"orderNo"`      // 原订单号
	RefundAmount string `json:"refundAmount"` // 退款金额（元，如 "100.00"）
	Description  string `json:"description"`  // 退款原因
	Status       int32  `json:"status"`       // 退款状态：0:处理中 1:成功 2:失败
	CreatedAt    string `json:"createdAt"`    // 创建时间 (yyyy-MM-dd HH:mm:ss)
	ProcessedAt  string `json:"processedAt"`  // 处理时间 (yyyy-MM-dd HH:mm:ss)
}

// ============ 扣款记录相关 ============

// DeductionRecord 扣款记录
type DeductionRecord struct {
	DeductionID  string `json:"deductionId"`  // 扣款 ID (UUID)
	UserID       string `json:"userId"`       // 用户 ID
	Amount       string `json:"amount"`       // 扣款金额（元，如 "100.00"）
	BusinessType string `json:"businessType"` // 业务类型：compute/storage/network
	ResourceID   string `json:"resourceId"`   // 关联资源 ID
	OrderNo      string `json:"orderNo"`      // 关联订单号
	Status       int32  `json:"status"`       // 扣款状态：0:处理中 1:成功 2:失败
	Description  string `json:"description"`  // 扣款描述
	CreatedAt    string `json:"createdAt"`    // 创建时间 (yyyy-MM-dd HH:mm:ss)
	FinishedAt   string `json:"finishedAt"`   // 完成时间 (yyyy-MM-dd HH:mm:ss)
}

// CreateDeductionRequest 创建扣款请求
type CreateDeductionRequest struct {
	Amount        string `json:"amount" binding:"required"`       // 扣款金额（元，如 "100.00"）
	BusinessType  string `json:"businessType" binding:"required"` // 业务类型：compute/storage/network
	ResourceID    string `json:"resourceId"`                      // 关联资源 ID
	OrderNo       string `json:"orderNo"`                         // 关联订单号
	Description   string `json:"description"`                     // 扣款描述
	TransactionNo string `json:"transactionNo"`                   // 交易流水号
}

// ListDeductionsRequest 查询扣款记录请求
type ListDeductionsRequest struct {
	BusinessType string `json:"businessType" form:"businessType"` // 业务类型
	Status       *int32 `json:"status" form:"status"`             // 扣款状态：0:处理中 1:成功 2:失败
	StartTime    string `json:"startTime" form:"startTime"`       // 开始时间（格式：2025-07-19）
	EndTime      string `json:"endTime" form:"endTime"`           // 结束时间（格式：2025-07-19）
	Page         int32  `json:"page" form:"page"`                 // 页码
	PageSize     int32  `json:"pageSize" form:"pageSize"`         // 每页数量
}

// GetStartTimeUnix 获取开始时间的 Unix 时间戳
func (r *ListDeductionsRequest) GetStartTimeUnix() (int64, error) {
	if r.StartTime == "" {
		return 0, nil
	}
	return utils.ParseDateToUnix(r.StartTime)
}

// GetEndTimeUnix 获取结束时间的 Unix 时间戳
func (r *ListDeductionsRequest) GetEndTimeUnix() (int64, error) {
	if r.EndTime == "" {
		return 0, nil
	}
	return utils.ParseDateToUnix(r.EndTime)
}

// CreateDeductionResponse 创建扣款响应
type CreateDeductionResponse struct {
	Deduction *DeductionRecord `json:"deduction"` // 扣款记录
	Balance   *BalanceResponse `json:"balance"`   // 扣款后余额
}

// ============ 交易流水相关 ============

// Transaction 交易流水
type Transaction struct {
	TransactionID string `json:"transactionId"` // 交易 ID (UUID)
	UserID        string `json:"userId"`        // 用户 ID
	UserName      string `json:"userName"`      // 用户名称
	Amount        string `json:"amount"`        // 交易金额（正数收入，负数支出，元）
	Type          string `json:"type"`          // 交易类型：recharge/deduction/refund/transfer
	BusinessType  string `json:"businessType"`  // 业务类型
	OrderNo       string `json:"orderNo"`       // 关联订单号
	Description   string `json:"description"`   // 交易描述
	BalanceBefore string `json:"balanceBefore"` // 交易前余额（元）
	BalanceAfter  string `json:"balanceAfter"`  // 交易后余额（元）
	Status        int32  `json:"status"`        // 交易状态：0:处理中 1:成功 2:失败
	CreatedAt     string `json:"createdAt"`     // 创建时间 (yyyy-MM-dd HH:mm:ss)
}

// ListTransactionsRequest 查询交易流水请求
type ListTransactionsRequest struct {
	Type      string `json:"type" form:"type"`           // 交易类型：recharge/deduction/refund/transfer
	Status    *int32 `json:"status" form:"status"`       // 交易状态：0:处理中 1:成功 2:失败
	StartTime string `json:"startTime" form:"startTime"` // 开始时间（格式：2025-07-19）
	EndTime   string `json:"endTime" form:"endTime"`     // 结束时间（格式：2025-07-19）
	Page      int32  `json:"page" form:"page"`           // 页码
	PageSize  int32  `json:"pageSize" form:"pageSize"`   // 每页数量
}

// GetStartTimeUnix 获取开始时间的 Unix 时间戳
func (r *ListTransactionsRequest) GetStartTimeUnix() (int64, error) {
	if r.StartTime == "" {
		return 0, nil
	}
	return utils.ParseDateToUnix(r.StartTime)
}

// GetEndTimeUnix 获取结束时间的 Unix 时间戳
func (r *ListTransactionsRequest) GetEndTimeUnix() (int64, error) {
	if r.EndTime == "" {
		return 0, nil
	}
	return utils.ParseDateToUnix(r.EndTime)
}

// ToBalanceResponse 将 pb.Balance 转换为 BalanceResponse
func ToBalanceResponse(pbBalance *pb.Balance) *BalanceResponse {
	if pbBalance == nil {
		return nil
	}

	// 账户状态映射
	statusMap := map[int32]string{
		0: "normal",
		1: "balance_warning",
		2: "credit_warning",
		3: "overdue_suspended",
	}

	return &BalanceResponse{
		UserID:         pbBalance.UserId,
		Balance:        utils.FenToYuanString(pbBalance.Balance),
		FreezeAmount:   utils.FenToYuanString(pbBalance.FrozenBalance),
		Currency:       pbBalance.Currency,
		CreditLimit:    utils.FenToYuanString(pbBalance.CreditLimit),
		ConsumedCredit: utils.FenToYuanString(pbBalance.ConsumedCredit),
		AvailableFunds: utils.FenToYuanString(pbBalance.AvailableFunds),
		AlertThreshold: utils.FenToYuanString(pbBalance.AlertThreshold),
		AccountStatus:  statusMap[pbBalance.AccountStatus],
	}
}

// ToBalanceDetailResponse 将 pb.BalanceDetail 转换为 BalanceDetailResponse
func ToBalanceDetailResponse(pbDetail *pb.BalanceDetail) *BalanceDetailResponse {
	if pbDetail == nil {
		return nil
	}
	return &BalanceDetailResponse{
		Balance: ToBalanceResponse(pbDetail.Balance),
	}
}

// ToOrderResponse 将 pb.Order 转换为 OrderResponse
func ToOrderResponse(pbOrder *pb.Order) *OrderResponse {
	if pbOrder == nil {
		return nil
	}
	return &OrderResponse{
		OrderID:     pbOrder.Id,
		OrderNo:     pbOrder.OrderNo,
		UserID:      pbOrder.UserId,
		Amount:      utils.FenToYuanString(pbOrder.Amount),
		Status:      pbOrder.Status,
		OrderType:   pbOrder.OrderType,
		ProductType: pbOrder.ProductType,
		ProductID:   pbOrder.ProductId,
		Description: pbOrder.Description,
		PaidAt:      utils.UnixToStr(pbOrder.PaidAt),
		ExpiredAt:   utils.UnixToStr(pbOrder.ExpiredAt),
		CreatedAt:   utils.UnixToStr(pbOrder.CreatedAt),
	}
}

// ToDeductionRecord 将 pb.DeductionRecord 转换为 DeductionRecord
func ToDeductionRecord(pbDeduction *pb.DeductionRecord) *DeductionRecord {
	if pbDeduction == nil {
		return nil
	}
	return &DeductionRecord{
		DeductionID:  pbDeduction.Id,
		UserID:       pbDeduction.UserId,
		Amount:       utils.FenToYuanString(pbDeduction.Amount),
		BusinessType: pbDeduction.BusinessType,
		ResourceID:   pbDeduction.ResourceId,
		OrderNo:      pbDeduction.OrderNo,
		Status:       pbDeduction.Status,
		Description:  pbDeduction.Description,
		CreatedAt:    utils.UnixToStr(pbDeduction.CreatedAt),
		FinishedAt:   utils.UnixToStr(pbDeduction.FinishedAt),
	}
}

// ToTransaction 将 pb.Transaction 转换为 Transaction
func ToTransaction(pbTx *pb.Transaction) *Transaction {
	if pbTx == nil {
		return nil
	}
	return &Transaction{
		TransactionID: pbTx.Id,
		UserID:        pbTx.UserId,
		Amount:        utils.FenToYuanString(pbTx.Amount),
		Type:          pbTx.Type,
		BusinessType:  pbTx.BusinessType,
		OrderNo:       pbTx.OrderNo,
		Description:   pbTx.Description,
		BalanceBefore: utils.FenToYuanString(pbTx.BalanceBefore),
		BalanceAfter:  utils.FenToYuanString(pbTx.BalanceAfter),
		Status:        pbTx.Status,
		CreatedAt:     utils.UnixToStr(pbTx.CreatedAt),
	}
}

// ToPayOrderResponse 将支付结果转换为 PayOrderResponse
func ToPayOrderResponse(pbOrder *pb.Order, pbBalance *pb.Balance) *PayOrderResponse {
	return &PayOrderResponse{
		Order:   ToOrderResponse(pbOrder),
		Balance: ToBalanceResponse(pbBalance),
	}
}

// ToRefundOrderResponse 将退款结果转换为 RefundOrderResponse
func ToRefundOrderResponse(pbOrder *pb.Order, pbRefundRecord *pb.RefundRecord, pbBalance *pb.Balance) *RefundOrderResponse {
	return &RefundOrderResponse{
		Order:   ToOrderResponse(pbOrder),
		Balance: ToBalanceResponse(pbBalance),
		RefundRecord: &RefundRecord{
			RefundID:     pbRefundRecord.Id,
			UserID:       pbRefundRecord.UserId,
			OrderID:      pbRefundRecord.OrderId,
			OrderNo:      pbRefundRecord.OrderNo,
			RefundAmount: utils.FenToYuanString(pbRefundRecord.RefundAmount),
			Description:  pbRefundRecord.Description,
			Status:       pbRefundRecord.Status,
			CreatedAt:    utils.UnixToStr(pbRefundRecord.CreatedAt),
			ProcessedAt:  utils.UnixToStr(pbRefundRecord.ProcessedAt),
		},
	}
}

// ToRefundRecordList 将 pb.RefundRecord 列表转换为 RefundRecord 列表
func ToRefundRecordList(pbRecords []*pb.RefundRecord) []*RefundRecord {
	if len(pbRecords) == 0 {
		return nil
	}
	result := make([]*RefundRecord, 0, len(pbRecords))
	for _, r := range pbRecords {
		result = append(result, &RefundRecord{
			RefundID:     r.Id,
			UserID:       r.UserId,
			OrderID:      r.OrderId,
			OrderNo:      r.OrderNo,
			RefundAmount: utils.FenToYuanString(r.RefundAmount),
			Description:  r.Description,
			Status:       r.Status,
			CreatedAt:    utils.UnixToStr(r.CreatedAt),
			ProcessedAt:  utils.UnixToStr(r.ProcessedAt),
		})
	}
	return result
}

// ToCreateDeductionResponse 将扣款结果转换为 CreateDeductionResponse
func ToCreateDeductionResponse(pbDeduction *pb.DeductionRecord, pbBalance *pb.Balance) *CreateDeductionResponse {
	return &CreateDeductionResponse{
		Deduction: ToDeductionRecord(pbDeduction),
		Balance:   ToBalanceResponse(pbBalance),
	}
}

// ToOrderResponseList 将 pb.Order 列表转换为 OrderResponse 列表
func ToOrderResponseList(pbOrders []*pb.Order) []*OrderResponse {
	if len(pbOrders) == 0 {
		return nil
	}
	result := make([]*OrderResponse, 0, len(pbOrders))
	for _, order := range pbOrders {
		result = append(result, ToOrderResponse(order))
	}
	return result
}

// ToDeductionRecordList 将 pb.DeductionRecord 列表转换为 DeductionRecord 列表
func ToDeductionRecordList(pbDeductions []*pb.DeductionRecord) []*DeductionRecord {
	if len(pbDeductions) == 0 {
		return nil
	}
	result := make([]*DeductionRecord, 0, len(pbDeductions))
	for _, deduction := range pbDeductions {
		result = append(result, ToDeductionRecord(deduction))
	}
	return result
}

// ToTransactionList 将 pb.Transaction 列表转换为 Transaction 列表
func ToTransactionList(pbTransactions []*pb.Transaction) []*Transaction {
	if len(pbTransactions) == 0 {
		return nil
	}
	result := make([]*Transaction, 0, len(pbTransactions))
	for _, tx := range pbTransactions {
		result = append(result, ToTransaction(tx))
	}
	return result
}

// ========== 管理员接口相关 DTO ==========

// AdminGetUserBalanceRequest 管理员查看用户余额请求
type AdminGetUserBalanceRequest struct {
	UserID string `json:"userId" binding:"required"` // 目标用户 ID
}

// AdminListUserBalancesRequest 管理员查看所有用户余额列表请求
type AdminListUserBalancesRequest struct {
	UserID   string `json:"userId" form:"userId"`
	Page     int32  `json:"page" form:"page"`         // 页码
	PageSize int32  `json:"pageSize" form:"pageSize"` // 每页数量
}

// UserBalanceInfo 用户余额信息
type UserBalanceInfo struct {
	UserID         string `json:"userId"` // 用户 ID
	UserName       string `json:"userName"`
	Balance        string `json:"balance"`        // 可用余额（元，如 "100.00"）
	FreezeAmount   string `json:"freezeAmount"`   // 冻结金额（元，如 "10.00"）
	Currency       string `json:"currency"`       // 货币类型
	CreditLimit    string `json:"creditLimit"`    // 信用额度（元）
	ConsumedCredit string `json:"consumedCredit"` // 已消耗信用额度（元）
	AvailableFunds string `json:"availableFunds"` // 可用资金（元）
	AlertThreshold string `json:"alertThreshold"` // 提醒阈值（元）
	AccountStatus  string `json:"accountStatus"`  // 账户状态
	CreatedAt      string `json:"createdAt"`      // 创建时间
	UpdatedAt      string `json:"updatedAt"`      // 更新时间
}

// AdminListBalanceRequest 管理员查看所有用户余额列表请求
type AdminListBalanceRequest struct {
	UserId              string `json:"userId" form:"userId"`
	Page                int32  `json:"page" form:"page"`                               // 页码
	PageSize            int32  `json:"pageSize" form:"pageSize"`                       // 每页数量
	InsufficientBalance bool   `json:"insufficientBalance" form:"insufficientBalance"` // 筛选余额不足的用户（余额 <= 0）
}

// AdminListBalanceResponse 管理员查看所有用户余额列表响应
type AdminListBalanceResponse struct {
	Balances   []*UserBalanceInfo  `json:"balances"`   // 余额列表
	Pagination *PaginationResponse `json:"pagination"` // 分页信息
}

// CreditInsufficientUser 信用额度不足用户信息
type CreditInsufficientUser struct {
	UserID         string `json:"userId"`         // 用户 ID
	Balance        int64  `json:"balance"`        // 可用余额（元）
	AvailableFunds int64  `json:"availableFunds"` // 可用资金（元）
	CreditLimit    int64  `json:"creditLimit"`    // 信用额度（元）
	ConsumedCredit int64  `json:"consumedCredit"` // 已消耗信用额度（元）
	AccountStatus  string `json:"accountStatus"`  // 账户状态
}

// GetCreditInsufficientUsersRequest 获取信用额度不足用户请求
type GetCreditInsufficientUsersRequest struct {
	Page     int32 `json:"page" form:"page"`         // 页码，默认 1
	PageSize int32 `json:"pageSize" form:"pageSize"` // 每页数量，默认 100，最大 500
}

// GetCreditInsufficientUsersResponse 获取信用额度不足用户响应
type GetCreditInsufficientUsersResponse struct {
	Users []*CreditInsufficientUser `json:"users"` // 用户列表
}

// ManualCreditWarningResponse 手动检查并发送信用预警响应
type ManualCreditWarningResponse struct {
	FoundUsers       int32  `json:"foundUsers"`       // 找到的用户数量
	Notified         int32  `json:"notified"`         // 已通知的用户数量
	NotificationSent bool   `json:"notificationSent"` // 是否发送了通知
	MessageID        string `json:"messageId"`        // 消息ID
}

// AdminAddBalanceRequest 管理员加余额请求
type AdminAddBalanceRequest struct {
	UserID      string `json:"userId" binding:"required"` // 目标用户 ID
	Amount      string `json:"amount" binding:"required"` // 充值金额（元，如 "100.00"）
	ExternalID  string `json:"externalId"`                // 外部幂等 ID
	Description string `json:"description"`               // 充值说明
}

// AdminDeductBalanceRequest 管理员扣款请求
type AdminDeductBalanceRequest struct {
	UserID      string `json:"userId" binding:"required"` // 目标用户 ID
	Amount      string `json:"amount" binding:"required"` // 扣款金额（元，如 "100.00"）
	OrderNo     string `json:"orderNo"`                   // 订单号（可选）
	Description string `json:"description"`               // 扣款说明
}

// AdminUpdateCreditConfigRequest 管理员调整信用额度请求
type AdminUpdateCreditConfigRequest struct {
	UserID         string `json:"userId" binding:"required"` // 目标用户 ID
	CreditLimit    string `json:"creditLimit"`               // 信用额度（元，如 "1000.00"），不传表示不修改
	AlertThreshold string `json:"alertThreshold"`            // 警戒线阈值（元，如 "-10.00"），不传表示不修改
}

// AdminListTransactionsRequest 管理员查看交易流水请求（支持按用户筛选）
type AdminListTransactionsRequest struct {
	UserID    string `json:"userId" form:"userId"`       // 可选，指定用户
	Type      string `json:"type" form:"type"`           // 交易类型筛选
	Status    int32  `json:"status" form:"status"`       // 状态筛选
	StartTime string `json:"startTime" form:"startTime"` // 开始时间
	EndTime   string `json:"endTime" form:"endTime"`     // 结束时间
	Page      int32  `json:"page" form:"page"`           // 页码
	PageSize  int32  `json:"pageSize" form:"pageSize"`   // 每页数量
}

// GetPlatformRevenueYearOverYearRequest 获取平台收入同比请求
type GetPlatformRevenueYearOverYearRequest struct {
	Period string `json:"period" form:"period"` // week/month，默认 month
}

// RevenueTrendPoint 平台收入趋势点
type RevenueTrendPoint struct {
	Date    string `json:"date"`
	Revenue string `json:"revenue"`
}

// PlatformRevenueYearOverYearResponse 平台收入同比响应
type PlatformRevenueYearOverYearResponse struct {
	Period              string  `json:"period"`
	CurrentRevenue      string  `json:"currentRevenue"`
	LastYearRevenue     string  `json:"lastYearRevenue"`
	YearOverYearPercent float64 `json:"yearOverYearPercent"`
}

// GetPlatformRevenuePeriodOverPeriodRequest 获取平台收入环比请求
type GetPlatformRevenuePeriodOverPeriodRequest struct {
	Period string `json:"period" form:"period"` // week/month，默认 month
}

// PlatformRevenuePeriodOverPeriodResponse 平台收入环比响应
type PlatformRevenuePeriodOverPeriodResponse struct {
	Period                  string  `json:"period"`
	CurrentRevenue          string  `json:"currentRevenue"`
	PreviousRevenue         string  `json:"previousRevenue"`
	PeriodOverPeriodPercent float64 `json:"periodOverPeriodPercent"`
}

// GetPlatformRevenueTrendRequest 获取平台收入趋势请求
type GetPlatformRevenueTrendRequest struct {
	Period string `json:"period" form:"period"` // week/month，默认 month
}

// PlatformRevenueTrendResponse 平台收入趋势响应
type PlatformRevenueTrendResponse struct {
	Period string               `json:"period"`
	Trend  []*RevenueTrendPoint `json:"trend"`
}

// ToUserBalanceInfo 将 pb.UserBalanceInfo 转换为 UserBalanceInfo
func ToUserBalanceInfo(pbInfo *pb.UserBalanceInfo) *UserBalanceInfo {
	if pbInfo == nil {
		return nil
	}

	// 账户状态映射
	statusMap := map[int32]string{
		0: "normal",
		1: "balance_warning",
		2: "credit_warning",
		3: "overdue_suspended",
	}

	return &UserBalanceInfo{
		UserID:         pbInfo.UserId,
		Balance:        utils.FenToYuanString(pbInfo.Balance),
		FreezeAmount:   utils.FenToYuanString(pbInfo.FrozenBalance),
		Currency:       pbInfo.Currency,
		CreditLimit:    utils.FenToYuanString(pbInfo.CreditLimit),
		ConsumedCredit: utils.FenToYuanString(pbInfo.ConsumedCredit),
		AvailableFunds: utils.FenToYuanString(pbInfo.AvailableFunds),
		AccountStatus:  statusMap[pbInfo.AccountStatus],
		CreatedAt:      utils.UnixToStr(pbInfo.CreatedAt),
		UpdatedAt:      utils.UnixToStr(pbInfo.UpdatedAt),
	}
}

// ToUserBalanceInfoList 批量转换
func ToUserBalanceInfoList(pbInfos []*pb.UserBalanceInfo) []*UserBalanceInfo {
	if pbInfos == nil {
		return nil
	}
	result := make([]*UserBalanceInfo, 0, len(pbInfos))
	for _, info := range pbInfos {
		result = append(result, ToUserBalanceInfo(info))
	}
	return result
}

// ToCreditInsufficientUser 将 pb.CreditInsufficientUser 转换为 CreditInsufficientUser
func ToCreditInsufficientUser(pbUser *pb.CreditInsufficientUser) *CreditInsufficientUser {
	if pbUser == nil {
		return nil
	}

	// 账户状态映射
	statusMap := map[int32]string{
		0: "normal",
		1: "balance_warning",
		2: "credit_warning",
		3: "overdue_suspended",
	}

	return &CreditInsufficientUser{
		UserID:         pbUser.UserId,
		Balance:        pbUser.Balance,
		AvailableFunds: pbUser.AvailableFunds,
		CreditLimit:    pbUser.CreditLimit,
		ConsumedCredit: pbUser.ConsumedCredit,
		AccountStatus:  statusMap[pbUser.AccountStatus],
	}
}

// ToCreditInsufficientUserList 批量转换
func ToCreditInsufficientUserList(pbUsers []*pb.CreditInsufficientUser) []*CreditInsufficientUser {
	if pbUsers == nil {
		return nil
	}
	result := make([]*CreditInsufficientUser, 0, len(pbUsers))
	for _, user := range pbUsers {
		result = append(result, ToCreditInsufficientUser(user))
	}
	return result
}

// ToPlatformRevenueYearOverYearResponse 将 pb.PlatformRevenueYearOverYear 转换为平台收入同比响应
func ToPlatformRevenueYearOverYearResponse(pbStats *pb.PlatformRevenueYearOverYear) *PlatformRevenueYearOverYearResponse {
	if pbStats == nil {
		return nil
	}

	return &PlatformRevenueYearOverYearResponse{
		Period:              pbStats.Period,
		CurrentRevenue:      utils.FenToYuanString(pbStats.CurrentRevenue),
		LastYearRevenue:     utils.FenToYuanString(pbStats.LastYearRevenue),
		YearOverYearPercent: pbStats.YearOverYearPercent,
	}
}

// ToPlatformRevenuePeriodOverPeriodResponse 将 pb.PlatformRevenuePeriodOverPeriod 转换为平台收入环比响应
func ToPlatformRevenuePeriodOverPeriodResponse(pbStats *pb.PlatformRevenuePeriodOverPeriod) *PlatformRevenuePeriodOverPeriodResponse {
	if pbStats == nil {
		return nil
	}

	return &PlatformRevenuePeriodOverPeriodResponse{
		Period:                  pbStats.Period,
		CurrentRevenue:          utils.FenToYuanString(pbStats.CurrentRevenue),
		PreviousRevenue:         utils.FenToYuanString(pbStats.PreviousRevenue),
		PeriodOverPeriodPercent: pbStats.PeriodOverPeriodPercent,
	}
}

// ToPlatformRevenueTrendResponse 将 pb.PlatformRevenueTrend 转换为平台收入趋势响应
func ToPlatformRevenueTrendResponse(pbStats *pb.PlatformRevenueTrend) *PlatformRevenueTrendResponse {
	if pbStats == nil {
		return nil
	}

	trend := make([]*RevenueTrendPoint, 0, len(pbStats.Trend))
	for _, point := range pbStats.Trend {
		if point == nil {
			continue
		}
		trend = append(trend, &RevenueTrendPoint{
			Date:    point.Date,
			Revenue: utils.FenToYuanString(point.Revenue),
		})
	}

	return &PlatformRevenueTrendResponse{
		Period: pbStats.Period,
		Trend:  trend,
	}
}

// ============ 提现相关 DTO ============

// WithdrawalRecord 提现记录
type WithdrawalRecord struct {
	WithdrawalID  string `json:"withdrawalId"`  // 提现 ID (UUID)
	UserID        string `json:"userId"`        // 用户 ID
	Amount        string `json:"amount"`        // 提现金额（元，如 "100.00"）
	PaymentMethod string `json:"paymentMethod"` // 提现方式：alipay/wechat/bank_transfer
	AccountInfo   string `json:"accountInfo"`   // 收款账户信息
	Status        int32  `json:"status"`        // 提现状态：0:处理中 1:已完成 2:已拒绝
	Description   string `json:"description"`   // 提现说明
	RejectReason  string `json:"rejectReason"`  // 拒绝原因
	CreatedAt     string `json:"createdAt"`     // 创建时间
	ProcessedAt   string `json:"processedAt"`   // 处理时间
}

// CreateWithdrawalRequest 用户发起提现请求
type CreateWithdrawalRequest struct {
	Amount        string `json:"amount" binding:"required"`        // 提现金额（元，如 "100.00"）
	PaymentMethod string `json:"paymentMethod" binding:"required"` // 提现方式：alipay/wechat/bank_transfer
	AccountInfo   string `json:"accountInfo" binding:"required"`   // 收款账户信息
	Description   string `json:"description"`                      // 提现说明（可选）
}

// CreateWithdrawalResponse 用户发起提现响应
type CreateWithdrawalResponse struct {
	Withdrawal *WithdrawalRecord `json:"withdrawal"` // 提现记录
	Balance    *BalanceResponse  `json:"balance"`    // 提现后余额
}

// ListWithdrawalsRequest 用户查询提现记录请求
type ListWithdrawalsRequest struct {
	Status    *int32 `json:"status" form:"status"`       // 提现状态筛选
	StartTime string `json:"startTime" form:"startTime"` // 开始时间（格式：2025-07-19）
	EndTime   string `json:"endTime" form:"endTime"`     // 结束时间（格式：2025-07-19）
	Page      int32  `json:"page" form:"page"`           // 页码
	PageSize  int32  `json:"pageSize" form:"pageSize"`   // 每页数量
}

// GetStartTimeUnix 获取开始时间的 Unix 时间戳
func (r *ListWithdrawalsRequest) GetStartTimeUnix() (int64, error) {
	if r.StartTime == "" {
		return 0, nil
	}
	return utils.ParseDateToUnix(r.StartTime)
}

// GetEndTimeUnix 获取结束时间的 Unix 时间戳
func (r *ListWithdrawalsRequest) GetEndTimeUnix() (int64, error) {
	if r.EndTime == "" {
		return 0, nil
	}
	return utils.ParseDateToUnix(r.EndTime)
}

// AdminListWithdrawalsRequest 管理员查询提现记录请求
type AdminListWithdrawalsRequest struct {
	UserID    string `json:"userId" form:"userId"`       // 可选，指定用户
	Status    *int32 `json:"status" form:"status"`       // 状态筛选
	StartTime string `json:"startTime" form:"startTime"` // 开始时间
	EndTime   string `json:"endTime" form:"endTime"`     // 结束时间
	Page      int32  `json:"page" form:"page"`           // 页码
	PageSize  int32  `json:"pageSize" form:"pageSize"`   // 每页数量
}

// GetStartTimeUnix 获取开始时间的 Unix 时间戳
func (r *AdminListWithdrawalsRequest) GetStartTimeUnix() (int64, error) {
	if r.StartTime == "" {
		return 0, nil
	}
	return utils.ParseDateToUnix(r.StartTime)
}

// GetEndTimeUnix 获取结束时间的 Unix 时间戳
func (r *AdminListWithdrawalsRequest) GetEndTimeUnix() (int64, error) {
	if r.EndTime == "" {
		return 0, nil
	}
	return utils.ParseDateToUnix(r.EndTime)
}

// AdminProcessWithdrawalRequest 管理员处理提现请求
type AdminProcessWithdrawalRequest struct {
	WithdrawalID string `json:"withdrawalId" binding:"required"` // 提现记录 ID
	Approved     bool   `json:"approved" binding:"required"`     // true: 批准, false: 拒绝
	Reason       string `json:"reason"`                          // 拒绝原因（拒绝时必填）
}

// AdminProcessWithdrawalResponse 管理员处理提现响应
type AdminProcessWithdrawalResponse struct {
	Withdrawal *WithdrawalRecord `json:"withdrawal"` // 提现记录
	Balance    *BalanceResponse  `json:"balance"`    // 用户最新余额
}

// ToWithdrawalRecord 将 pb.WithdrawalRecord 转换为 WithdrawalRecord
func ToWithdrawalRecord(pbRecord *pb.WithdrawalRecord) *WithdrawalRecord {
	if pbRecord == nil {
		return nil
	}
	return &WithdrawalRecord{
		WithdrawalID:  pbRecord.Id,
		UserID:        pbRecord.UserId,
		Amount:        utils.FenToYuanString(pbRecord.Amount),
		PaymentMethod: pbRecord.PaymentMethod,
		AccountInfo:   pbRecord.AccountInfo,
		Status:        pbRecord.Status,
		Description:   pbRecord.Description,
		RejectReason:  pbRecord.RejectReason,
		CreatedAt:     utils.UnixToStr(pbRecord.CreatedAt),
		ProcessedAt:   utils.UnixToStr(pbRecord.ProcessedAt),
	}
}

// ToWithdrawalRecordList 将 pb.WithdrawalRecord 列表转换为 WithdrawalRecord 列表
func ToWithdrawalRecordList(pbRecords []*pb.WithdrawalRecord) []*WithdrawalRecord {
	if len(pbRecords) == 0 {
		return nil
	}
	result := make([]*WithdrawalRecord, 0, len(pbRecords))
	for _, r := range pbRecords {
		result = append(result, ToWithdrawalRecord(r))
	}
	return result
}

// ToCreateWithdrawalResponse 将提现结果转换为 CreateWithdrawalResponse
func ToCreateWithdrawalResponse(pbWithdrawal *pb.WithdrawalRecord, pbBalance *pb.Balance) *CreateWithdrawalResponse {
	return &CreateWithdrawalResponse{
		Withdrawal: ToWithdrawalRecord(pbWithdrawal),
		Balance:    ToBalanceResponse(pbBalance),
	}
}

// ToAdminProcessWithdrawalResponse 将处理提现结果转换为 AdminProcessWithdrawalResponse
func ToAdminProcessWithdrawalResponse(pbWithdrawal *pb.WithdrawalRecord, pbBalance *pb.Balance) *AdminProcessWithdrawalResponse {
	return &AdminProcessWithdrawalResponse{
		Withdrawal: ToWithdrawalRecord(pbWithdrawal),
		Balance:    ToBalanceResponse(pbBalance),
	}
}

package handler

import (
	"context"
	"csm-common/csm_ctx"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-service-billing/internal/model"
	"github.com/google/uuid"
)

// toPBBalance 转换为 protobuf Balance
func toPBBalance(balance *model.UserBalance, userID uuid.UUID) *pb.Balance {
	if balance == nil {
		return &pb.Balance{
			UserId: userID.String(),
		}
	}
	return &pb.Balance{
		UserId:         balance.UserID.String(),
		Balance:        balance.Balance,
		FrozenBalance:  balance.FrozenBalance,
		Currency:       balance.Currency,
		CreditLimit:    balance.CreditLimit,
		ConsumedCredit: balance.ConsumedCredit,
		AvailableFunds: balance.AvailableFunds(),
		AlertThreshold: balance.AlertThreshold,
		AccountStatus:  int32(balance.AccountStatus),
	}
}

// toPBOrder 转换为 protobuf Order
func toPBOrder(order *model.UserOrder) *pb.Order {
	if order == nil {
		return &pb.Order{}
	}

	paidAt := int64(0)
	if order.PaidAt != nil {
		paidAt = *order.PaidAt
	}

	return &pb.Order{
		Id:          order.ID.String(),
		UserId:      order.UserID.String(),
		OrderNo:     order.OrderNo,
		Amount:      order.Amount,
		Status:      string(order.Status),
		Description: order.Description,
		CreatedAt:   order.CreatedAt.Unix(),
		PaidAt:      paidAt,
		OrderType:   string(order.OrderType),
		ProductType: order.ProductType,
		ProductId:   order.ProductID,
		ExpiredAt:   order.ExpiredAt,
	}
}

// toPBTransaction 转换为 protobuf Transaction
func toPBTransaction(tx *model.Transaction) *pb.Transaction {
	if tx == nil {
		return &pb.Transaction{}
	}
	return &pb.Transaction{
		Id:            tx.ID.String(),
		UserId:        tx.UserID.String(),
		Amount:        tx.Amount,
		Type:          tx.Type.String(),
		BusinessType:  string(tx.BusinessType),
		OrderNo:       tx.OrderNo,
		Description:   tx.Description,
		BalanceBefore: tx.BalanceBefore,
		BalanceAfter:  tx.BalanceAfter,
		Status:        tx.Status,
		CreatedAt:     tx.CreatedAt.Unix(),
	}
}

// toPBDeductionRecord 转换为 protobuf DeductionRecord
func toPBDeductionRecord(record *model.DeductionRecord) *pb.DeductionRecord {
	if record == nil {
		return &pb.DeductionRecord{}
	}

	finishedAt := int64(0)
	if record.FinishedAt != nil {
		finishedAt = record.FinishedAt.Unix()
	}

	return &pb.DeductionRecord{
		Id:           record.ID.String(),
		UserId:       record.UserID.String(),
		Amount:       record.Amount,
		BusinessType: string(record.BusinessType),
		ResourceId:   record.ResourceID,
		OrderNo:      record.OrderNo,
		Description:  record.Description,
		Status:       record.Status,
		CreatedAt:    record.CreatedAt.Unix(),
		FinishedAt:   finishedAt,
	}
}

// toPBRefundRecord 转换为 protobuf RefundRecord
func toPBRefundRecord(record *model.RefundRecord) *pb.RefundRecord {
	if record == nil {
		return &pb.RefundRecord{}
	}

	processedAt := int64(0)
	if record.ProcessedAt != nil {
		processedAt = record.ProcessedAt.Unix()
	}

	return &pb.RefundRecord{
		Id:           record.ID.String(),
		UserId:       record.UserID.String(),
		OrderId:      record.OrderID.String(),
		OrderNo:      record.OrderNo,
		RefundAmount: record.RefundAmount,
		Description:  record.Description,
		Status:       record.Status,
		CreatedAt:    record.CreatedAt.Unix(),
		ProcessedAt:  processedAt,
	}
}

// newHeader 创建响应头（仅包含 RequestId）
func newHeader(ctx context.Context) *pb.ResponseHeader {
	return &pb.ResponseHeader{
		RequestId: csm_ctx.GetRequestID(ctx),
	}
}

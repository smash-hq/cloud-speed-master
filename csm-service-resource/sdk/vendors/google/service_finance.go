package google

import (
	"context"
	"csm-common/log"

	billing "cloud.google.com/go/billing/apiv1"
	"github.com/cloud-speed/csm-service-resource/sdk"
)

// financeService 财务管理服务实现
type financeService struct {
	client *billing.CloudBillingClient // *google.Client
}

// GetBalance 获取账户余额信息
func (s *financeService) GetBalance(ctx context.Context, opts ...sdk.Option) (*sdk.AccountBalance, error) {
	log.GetLogger().Info("[Google] Finance.GetBalance called")
	// TODO: 调用 Google Cloud Billing API
	return &sdk.AccountBalance{}, nil
}

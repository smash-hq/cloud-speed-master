package dnsla

import (
	"context"
	"csm-common/log"
	"fmt"

	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/cloud-speed/csm-service-resource/sdk/vendors/dnsla/internal"
)

// financeService 财务管理服务实现
type financeService struct {
	client *internal.Client // *dnsla.Client
}

// GetBalance 获取账户余额信息
func (s *financeService) GetBalance(ctx context.Context, opts ...sdk.Option) (*sdk.AccountBalance, error) {
	log.GetLogger().Info("[DNSLA] Finance.GetBalance called")
	var response = internal.Response[any]{}
	err := s.client.Get(ctx, "/api/userAsset", &response)
	if err != nil {
		return nil, fmt.Errorf("dnsla: failed to get balance: %w", err)
	}
	log.GetLogger().InfoF("[DNSLA] Finance.GetBalance response: %+v", response.Data)
	return &sdk.AccountBalance{}, nil
}

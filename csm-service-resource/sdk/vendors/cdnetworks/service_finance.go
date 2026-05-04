package cdnetworks

import (
	"context"
	"csm-common/log"
	"fmt"

	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/cloud-speed/csm-service-resource/sdk/vendors/cdnetworks/internal"
	"go.uber.org/zap"
)

// financeService 财务管理服务实现
type financeService struct {
	accountID string
	client    *internal.Client // *cdnetworks.Client
}

// GetBalance 获取账户余额信息
func (s *financeService) GetBalance(ctx context.Context, opts ...sdk.Option) (*sdk.AccountBalance, error) {
	logger := log.GetLogger().With(zap.String("account_id", s.accountID))
	logger.Info("[CDNetworks] Finance.GetBalance called")
	var response = internal.GetAccountSummaryResponse{}
	reqID, err := s.client.Post(ctx, "/user/summary", nil, &response)
	if err != nil {
		return nil, fmt.Errorf("cdnetworks: failed to get account summary: %w", err)
	}
	logger.Info("[CDNetworks] Finance.GetBalance finished", zap.String("request_id", reqID))
	return nil, nil
}

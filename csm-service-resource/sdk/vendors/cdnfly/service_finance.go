package cdnfly

import (
	"context"
	"csm-common/log"

	"github.com/cloud-speed/csm-service-resource/sdk"
	cdnflyhttp "github.com/cloud-speed/csm-service-resource/sdk/vendors/cdnfly/internal"
)

// financeService 财务管理服务实现
type financeService struct {
	client *cdnflyhttp.Client
}

// GetBalance 获取账户余额信息
func (s *financeService) GetBalance(ctx context.Context, opts ...sdk.Option) (*sdk.AccountBalance, error) {
	log.GetLogger().Info("[CDNfly] Finance.GetBalance called")

	// TODO: 调用 CDNfly 余额查询 API
	return nil, nil
}

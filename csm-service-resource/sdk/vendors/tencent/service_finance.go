package tencent

import (
	"context"
	"csm-common/log"
	"errors"
	"fmt"
	"strconv"

	"github.com/cloud-speed/csm-service-resource/sdk"
	billing "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/billing/v20180709"
	errx "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
)

// financeService 财务管理服务实现
type financeService struct {
	client *billing.Client // *tencent.Client
}

// GetBalance 获取账户余额信息
func (s *financeService) GetBalance(ctx context.Context, opts ...sdk.Option) (*sdk.AccountBalance, error) {
	log.GetLogger().Info("[Tencent] Finance.GetBalance called")
	request := billing.NewDescribeAccountBalanceRequest()

	// 返回的resp是一个DescribeAccountBalanceResponse的实例，与请求对象对应
	response, err := s.client.DescribeAccountBalance(request)
	if tencentCloudSDKError, ok := errors.AsType[*errx.TencentCloudSDKError](err); ok {
		return nil, fmt.Errorf("an API error has returned: %v", tencentCloudSDKError.Message)
	}
	params := response.Response
	return &sdk.AccountBalance{
		AvailableBalance: strconv.FormatInt(*params.Balance, 10),
		CashBalance:      strconv.FormatFloat(*params.CashAccountBalance, 'f', -1, 64),
		CreditBalance:    strconv.FormatFloat(*params.CreditAmount, 'f', -1, 64),
		FrozenBalance:    strconv.FormatFloat(*params.FreezeAmount, 'f', -1, 64),
		Currency:         "CNY",
	}, nil
}

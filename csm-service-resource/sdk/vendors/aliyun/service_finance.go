package aliyun

import (
	"context"
	"csm-common/log"
	"fmt"
	"time"

	bssopenapi20171214 "github.com/alibabacloud-go/bssopenapi-20171214/v6/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/cloud-speed/csm-service-resource/sdk"
)

// financeService 财务管理服务实现
type financeService struct {
	client *bssopenapi20171214.Client // *aliyun.Client
}

// GetBalance 获取账户余额信息
func (s *financeService) GetBalance(ctx context.Context, opts ...sdk.Option) (*sdk.AccountBalance, error) {
	log.GetLogger().Info("[Aliyun] Finance.GetBalance called")
	client := s.client
	runtime := &util.RuntimeOptions{}

	result, err := client.QueryAccountBalanceWithOptions(runtime)
	if err != nil {
		log.GetLogger().ErrorF("[Aliyun] Finance.GetBalance: failed to query account balance: %v", err)
		return nil, err
	}
	body := result.Body
	if !*body.Success {
		log.GetLogger().ErrorF("[Aliyun] Finance.GetBalance: failed to query account balance: %v", body.Message)
		return nil, fmt.Errorf("failed to query account balance: %s", *body.Message)
	}
	data := body.Data

	// TODO: 调用阿里云 UserAccountBalance API
	return &sdk.AccountBalance{
		AvailableBalance: *data.AvailableAmount,
		CashBalance:      *data.AvailableCashAmount,
		CreditBalance:    *data.CreditAmount,
		Currency:         *data.Currency,
		LastUpdated:      time.Now().Unix(),
	}, nil
}

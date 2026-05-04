package service

import (
	"csm-common/enums"
	"csm-common/errorx"
	"csm-common/global"
	"csm-common/log"
	"sync"
	"time"

	"github.com/cloud-speed/csm-service-billing/internal/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// OrderExpiryChecker 订单过期检查器
type OrderExpiryChecker struct {
	ticker    *time.Ticker
	stopCh    chan struct{}
	wg        sync.WaitGroup
	running   bool
	mu        sync.Mutex
	interval  time.Duration
	batchSize int
}

// NewOrderExpiryChecker 创建订单过期检查器
func NewOrderExpiryChecker(interval time.Duration, batchSize int) *OrderExpiryChecker {
	return &OrderExpiryChecker{
		interval:  interval,
		batchSize: batchSize,
		stopCh:    make(chan struct{}),
	}
}

// Start 启动定时任务
func (c *OrderExpiryChecker) Start() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.running {
		log.GetLogger().Warn("OrderExpiryChecker is already running")
		return
	}

	c.running = true
	c.ticker = time.NewTicker(c.interval)

	c.wg.Add(1)
	go c.run()

	log.GetLogger().Info("OrderExpiryChecker started",
		zap.Duration("interval", c.interval),
		zap.Int("batch_size", c.batchSize),
	)
}

// Stop 停止定时任务
func (c *OrderExpiryChecker) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.running {
		return
	}

	c.running = false
	close(c.stopCh)
	c.ticker.Stop()
	c.wg.Wait()

	log.GetLogger().Info("OrderExpiryChecker stopped")
}

// IsRunning 检查是否正在运行
func (c *OrderExpiryChecker) IsRunning() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.running
}

// run 定时任务主循环
func (c *OrderExpiryChecker) run() {
	defer c.wg.Done()

	for {
		select {
		case <-c.ticker.C:
			c.checkAndCancelExpiredOrders()
		case <-c.stopCh:
			return
		}
	}
}

// checkAndCancelExpiredOrders 检查并取消过期订单（事务安全）
func (c *OrderExpiryChecker) checkAndCancelExpiredOrders() {
	logger := log.GetLogger()

	// 使用事务处理过期订单，确保数据一致性
	err := global.CSMDB.Transaction(func(tx *gorm.DB) error {
		// 1. 查询过期的待支付订单（加行级锁，防止并发处理）
		var expiredOrders []model.UserOrder
		now := time.Now().Unix()

		// 使用 FOR UPDATE SKIP LOCKED 避免锁冲突
		// PostgreSQL 和 MySQL 8.0+ 都支持 SKIP LOCKED
		err := tx.
			Set("gorm:query_option", "FOR UPDATE SKIP LOCKED").
			Where("status = ? AND expired_at > 0 AND expired_at < ?",
				enums.OrderStatusPending, now).
			Limit(c.batchSize).
			Find(&expiredOrders).Error

		if err != nil {
			return errorx.Wrap(errorx.CodeInternalError, "failed to query expired orders", err)
		}

		if len(expiredOrders) == 0 {
			return nil // 没有过期订单
		}

		logger.Info("Found expired orders, processing",
			zap.Int("count", len(expiredOrders)))

		// 2. 收集订单 ID
		orderIDs := make([]string, 0, len(expiredOrders))
		for _, order := range expiredOrders {
			// 二次确认：订单仍然是待支付状态（防止锁释放后状态被修改）
			if order.Status != enums.OrderStatusPending {
				logger.Warn("Order status changed after lock, skipping",
					zap.String("order_id", order.ID.String()),
					zap.String("order_no", order.OrderNo),
					zap.String("current_status", order.Status.String()))
				continue
			}
			orderIDs = append(orderIDs, order.ID.String())
		}

		if len(orderIDs) == 0 {
			return nil // 所有订单都被跳过了
		}

		// 3. 批量更新订单状态为已取消
		result := tx.
			Model(&model.UserOrder{}).
			Where("id IN ? AND status = ?", orderIDs, enums.OrderStatusPending).
			Update("status", enums.OrderStatusCancelled)

		if result.Error != nil {
			return errorx.Wrap(errorx.CodeInternalError, "failed to cancel expired orders", result.Error)
		}

		// 4. 验证更新数量是否匹配
		if result.RowsAffected != int64(len(orderIDs)) {
			logger.Warn("Not all orders were updated",
				zap.Int("expected", len(orderIDs)),
				zap.Int64("actual", result.RowsAffected))
		}

		logger.Info("Successfully canceled expired orders",
			zap.Int("count", int(result.RowsAffected)))

		return nil
	})

	// 事务外层错误处理
	if err != nil {
		logger.Error("Transaction failed for expired orders",
			zap.Error(err))
	}
}

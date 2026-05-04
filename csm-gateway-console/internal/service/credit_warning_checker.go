package service

import (
	"context"
	"sync"
	"time"

	"csm-common/log"

	"go.uber.org/zap"
)

// CreditWarningChecker 信用额度预警检查器（gateway 层定时任务）
type CreditWarningChecker struct {
	stopCh     chan struct{}
	wg         sync.WaitGroup
	running    bool
	mu         sync.Mutex
	billingSvc *BillingService
	notifySvc  *NotifyService
	// 定时执行时间（每天 8:30）
	hour   int
	minute int
}

// NewCreditWarningChecker 创建信用额度预警检查器（每天指定时间执行）
func NewCreditWarningChecker(hour, minute int) *CreditWarningChecker {
	return &CreditWarningChecker{
		hour:   hour,
		minute: minute,
		stopCh: make(chan struct{}),
	}
}

// SetServices 设置服务依赖
func (c *CreditWarningChecker) SetServices(billingSvc *BillingService, notifySvc *NotifyService) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.billingSvc = billingSvc
	c.notifySvc = notifySvc
}

// Start 启动定时检查任务
func (c *CreditWarningChecker) Start() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.running {
		return
	}

	c.running = true
	c.wg.Add(1)

	go c.run()
}

// Stop 停止定时检查任务
func (c *CreditWarningChecker) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.running {
		return
	}

	c.running = false
	close(c.stopCh)
	c.wg.Wait()
}

// CheckNow 立即执行一次检查并发送通知
func (c *CreditWarningChecker) CheckNow(ctx context.Context) error {
	return c.checkAndNotify(ctx)
}

// run 定时运行循环，等待每天指定时间执行
func (c *CreditWarningChecker) run() {
	defer c.wg.Done()

	for {
		// 计算距离下次执行时间
		nextRun := c.nextRunTime()
		waitDuration := time.Until(nextRun)

		log.GetLogger().Info("Credit warning checker scheduled",
			zap.Time("nextRun", nextRun),
			zap.Duration("wait", waitDuration))

		select {
		case <-c.stopCh:
			return
		case <-time.After(waitDuration):
			ctx := context.Background()
			if err := c.checkAndNotify(ctx); err != nil {
				log.GetLogger().Error("Failed to check and notify credit warning users", zap.Error(err))
			}
		}
	}
}

// nextRunTime 计算下次执行时间（每天指定时间）
func (c *CreditWarningChecker) nextRunTime() time.Time {
	now := time.Now()
	loc := now.Location()

	// 构建今天的执行时间
	todayRun := time.Date(now.Year(), now.Month(), now.Day(), c.hour, c.minute, 0, 0, loc)

	// 如果今天的时间已过，则返回明天同一时间
	if todayRun.Before(now) || todayRun.Equal(now) {
		return todayRun.Add(24 * time.Hour)
	}

	return todayRun
}

// checkAndNotify 检查信用额度不足的用户并发送通知（分页发送）
func (c *CreditWarningChecker) checkAndNotify(ctx context.Context) error {
	c.mu.Lock()
	billingSvc := c.billingSvc
	notifySvc := c.notifySvc
	c.mu.Unlock()

	if billingSvc == nil || notifySvc == nil {
		log.GetLogger().Warn("Services not initialized, skipping credit warning check")
		return nil
	}
	// 直接调用手动发送接口即可
	c.billingSvc.ManualCheckAndNotifyCreditWarning(ctx)
	return nil
}

// IsRunning 检查是否正在运行
func (c *CreditWarningChecker) IsRunning() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.running
}

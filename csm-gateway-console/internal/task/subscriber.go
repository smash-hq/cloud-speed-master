package task

import (
	"context"
	"encoding/json"

	"csm-common/db_redis"
	"csm-common/log"
	"csm-common/task"

	"github.com/cloud-speed/csm-gateway-console/internal/ws"
	"go.uber.org/zap"
)

// StartResultSubscriber 在后台订阅所有用户的结果频道，并将消息推送到对应 WebSocket
// 使用 Redis Pub/Sub 的 psubscribe（pattern subscribe）监听 csm:resource:results:*
// 应在服务启动时调用，传入可取消的 context 以便优雅退出
func StartResultSubscriber(ctx context.Context) {
	go func() {
		rdb := db_redis.GetRedis()
		if rdb == nil {
			log.GetLogger().Error("result subscriber: redis not available")
			return
		}
		task.New(rdb)
		queue := task.GetQueue()
		pubsub, err := queue.SubscribeResult(ctx)
		if err != nil {
			log.GetLogger().Error("result subscriber: failed to subscribe to result channel", zap.Error(err))
			return
		}
		defer pubsub.Close()

		log.GetLogger().Info("result subscriber started", zap.String("pattern", task.TasksResultQueue+"*"))

		ch := pubsub.Channel()
		for {
			select {
			case <-ctx.Done():
				log.GetLogger().Info("result subscriber stopped")
				return
			case msg, ok := <-ch:
				if !ok {
					log.GetLogger().Warn("result subscriber channel closed")
					return
				}
				handleResultMessage(msg.Payload)
			}
		}
	}()
}

// handleResultMessage 解析结果消息并推送到对应用户的 WebSocket 连接
func handleResultMessage(payload string) {
	var result task.Result
	if err := json.Unmarshal([]byte(payload), &result); err != nil {
		log.GetLogger().Warn("result subscriber: failed to unmarshal result",
			zap.String("payload", payload),
			zap.Error(err))
		return
	}

	// 直接推送原始 JSON（前端按需解析）
	ws.GetHub().SendToUser(result.UserID, []byte(payload))

	log.GetLogger().Info("result forwarded to websocket",
		zap.String("task_id", result.ID),
		zap.String("user_id", result.UserID),
		zap.String("status", string(result.Status)))
}

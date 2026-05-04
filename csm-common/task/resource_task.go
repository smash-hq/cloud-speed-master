package task

import (
	"context"
	"csm-common/db_redis"
	"csm-common/enums"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	// TasksPendingQueue Redis Stream 任务队列 key
	TasksPendingQueue = "csm-resource:tasks-pending"

	// TasksResultQueue Redis Pub/Sub 结果频道前缀
	TasksResultQueue = "csm-resource:tasks-result:"

	// ConsumerGroup 消费者组
	ConsumerGroup = "csm-resource-workers"
)

// Task 资源操作任务
type Task struct {
	ID        string                `json:"id"` // 数据库 UUID（handler 入队前写入）
	UserID    string                `json:"user_id"`
	Vendor    enums.CloudVendorType `json:"vendor"`
	Operation enums.Operation       `json:"operation"`
	AccountID string                `json:"account_id"`
	Params    map[string]any        `json:"params"`
	CreatedAt time.Time             `json:"created_at"`
}

// Result 任务执行结果
type Result struct {
	ID       string                     `json:"id"` // 数据库 UUID
	Type     enums.WebsocketMessageType `json:"type"`
	UserID   string                     `json:"user_id"`
	Status   enums.DeployStateType      `json:"status"`
	Data     any                        `json:"data,omitempty"`
	Error    string                     `json:"error,omitempty"`
	Datetime string                     `json:"datetime"`
}

// --- Queue 任务队列 ---

// Queue 基于 Redis 的任务队列（Stream 入队 + 消费，Pub/Sub 结果推送）
type Queue struct {
	rdb *redis.Client
}

var queue *Queue

// New 创建 Queue 实例，注入 Redis 客户端
func New(rdb *redis.Client) {
	queue = &Queue{
		rdb: rdb,
	}
}

func GetQueue() *Queue {
	if queue.rdb == nil {
		New(db_redis.GetRedis())
		return queue
	}
	return queue
}

// ResultChannel 返回用户的 Pub/Sub 频道名
func (q *Queue) ResultChannel(userID string) string {
	return TasksResultQueue + userID
}

// EnqueueTask 将任务写入 Redis Stream
func (q *Queue) EnqueueTask(ctx context.Context, task Task) error {
	data, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("marshal task failed: %w", err)
	}

	_, err = q.rdb.XAdd(ctx, &redis.XAddArgs{
		Stream: TasksPendingQueue,
		MaxLen: 10000,
		Approx: true,
		Values: map[string]interface{}{
			"body": string(data),
		},
	}).Result()
	if err != nil {
		return fmt.Errorf("xadd failed: %w", err)
	}
	return nil
}

// SubscribeTasks 订阅任务队列，返回 Task channel 供消费
// consumer: 消费者名称，用于区分不同的 worker
func (q *Queue) SubscribeTasks(ctx context.Context, consumer string) (<-chan *Task, error) {
	// 确保消费者组存在
	_ = q.rdb.XGroupCreateMkStream(ctx, TasksPendingQueue, ConsumerGroup, "0").Err()

	ch := make(chan *Task, 64)
	go func() {
		defer close(ch)
		for {
			msgs, err := q.rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
				Group:    ConsumerGroup,
				Consumer: consumer,
				Streams:  []string{TasksPendingQueue, ">"},
				Count:    1,
				Block:    5 * time.Second,
			}).Result()
			if err != nil {
				if errors.Is(err, redis.Nil) {
					continue
				}
				return
			}
			if len(msgs) == 0 || len(msgs[0].Messages) == 0 {
				continue
			}

			msg := msgs[0].Messages[0]
			bodyStr, ok := msg.Values["body"].(string)
			if !ok {
				_ = q.rdb.XAck(ctx, TasksPendingQueue, ConsumerGroup, msg.ID).Err()
				continue
			}

			var task Task
			if err := json.Unmarshal([]byte(bodyStr), &task); err != nil {
				_ = q.rdb.XAck(ctx, TasksPendingQueue, ConsumerGroup, msg.ID).Err()
				continue
			}

			// ACK
			_ = q.rdb.XAck(ctx, TasksPendingQueue, ConsumerGroup, msg.ID).Err()

			select {
			case ch <- &task:
			case <-ctx.Done():
				return
			}
		}
	}()

	return ch, nil
}

// PublishResult 发布任务结果到 Pub/Sub 频道
func (q *Queue) PublishResult(ctx context.Context, result Result) error {
	data, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("marshal result failed: %w", err)
	}

	channel := q.ResultChannel(result.UserID)
	if err := q.rdb.Publish(ctx, channel, string(data)).Err(); err != nil {
		return fmt.Errorf("publish failed: %w", err)
	}
	return nil
}

// SubscribeResult 订阅所有用户的结果频道（pattern: csm-resource:tasks-result:*），返回 *redis.PubSub
// 调用方通过 pubsub.Channel() 获取消息，自行反序列化后按 userID 推送到 WebSocket
func (q *Queue) SubscribeResult(ctx context.Context) (*redis.PubSub, error) {
	pattern := TasksResultQueue + "*"
	pubsub := q.rdb.PSubscribe(ctx, pattern)

	// 等待订阅确认
	if _, err := pubsub.Receive(ctx); err != nil {
		pubsub.Close()
		return nil, fmt.Errorf("psubscribe failed: %w", err)
	}

	return pubsub, nil
}

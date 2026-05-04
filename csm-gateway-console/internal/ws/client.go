package ws

import (
	"net/http"
	"sync"
	"time"

	"csm-common/log"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 4096,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

// Client 代表单个 WebSocket 连接
type Client struct {
	userID string
	conn   *websocket.Conn
	mu     sync.Mutex
}

// NewClient 升级 HTTP 连接为 WebSocket，注册到 Hub，并启动读写协程
// 调用方无需再手动调用 Hub.Register
func NewClient(w http.ResponseWriter, r *http.Request, userID string) (*Client, error) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return nil, err
	}

	c := &Client{
		userID: userID,
		conn:   conn,
	}

	// 先注册到 Hub，再启动协程，避免 readPump 退出时 Unregister 找不到 client
	GetHub().Register(c)
	go c.writePump()
	go c.readPump()

	return c, nil
}

// send 线程安全地向连接写一条文本消息
func (c *Client) send(data []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.conn.SetWriteDeadline(time.Now().Add(writeWait))
	return c.conn.WriteMessage(websocket.TextMessage, data)
}

// close 关闭底层连接
func (c *Client) close() {
	c.conn.Close()
}

// readPump 持续读取客户端消息以维持连接，并处理 pong
// 连接断开时自动从 Hub 注销
func (c *Client) readPump() {
	defer GetHub().Unregister(c)

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.GetLogger().Warn("WebSocket unexpected close",
					zap.String("user_id", c.userID),
					zap.Error(err))
			}
			break
		}
		// 前端只发送控制帧（ping/pong），业务消息忽略
	}
}

// writePump 定期发送 ping 帧保活连接
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		c.conn.SetWriteDeadline(time.Now().Add(writeWait))
		err := c.conn.WriteMessage(websocket.PingMessage, nil)
		c.mu.Unlock()
		if err != nil {
			return
		}
	}
}

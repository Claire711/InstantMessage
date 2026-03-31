package chat

import (
	"NeauIM/internal/gateway/clients/chat"
	pb "NeauIM/pb/Chat"
	log "NeauIM/pkg/log"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"sync/atomic"

	"github.com/gorilla/websocket"
)

// 升级器配置
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // 允许所有来源
	},
}

// 心跳配置
const (
	writeTimeout   = 10 * time.Second    // 写入超时时间
	pongWait       = 10 * time.Second    // 等待pong响应的最大时间
	pingPeriod     = (pongWait * 9) / 10 // 发送ping的周期，略小于pongWait以确保可靠性
	maxMessageSize = 1024                // 最大消息大小
)

var (
	websocketManager *WebSocketManager
	once             sync.Once
)

// Connection 客户端连接
type Connection struct {
	UserID         uint64             // 用户ID
	Conn           *websocket.Conn    // 用户Websocket链接
	isClosed       int32              // 是否关闭链接，0:未关闭 1:已关闭
	Send           chan []byte        // 接收消息管道
	Ctx            context.Context    // 控制读写协程上下文
	Cancel         context.CancelFunc // 取消上下文函数
	unregisterOnce sync.Once          // 确保只注销一次
}

// WebSocketManager 管理所有 WebSocket 连接
type WebSocketManager struct {
	connections     map[uint64]*Connection
	mu              sync.RWMutex
	chatClient      *chat.Client
	connectionCount int64
}

// newWebSocketManager 初始化 WebSocket 管理器
func newWebSocketManager(client *chat.Client) {
	once.Do(func() {
		websocketManager = &WebSocketManager{
			connections: make(map[uint64]*Connection),
			chatClient:  client,
		}
	})
}

// GetWebSocketManager 获取 WebSocket 管理器
func GetWebSocketManager() *WebSocketManager {
	return websocketManager
}

// SendMessageToUser 发送消息给指定用户 kind 0:用户消息 1:系统消息
func (wm *WebSocketManager) SendMessageToUser(message *Message, kind uint32) error {
	msg := &pb.MessageInfo{
		FromId:      message.FromId,
		ToId:        message.ToId,
		MessageInfo: message.Content,
		MessageType: message.Type,
	}
	// 检查目标用户是否在线
	exists, conn := wm.IsUserOnline(msg.ToId)

	if exists {
		// 目标用户在线，先尝试发送消息
		if err := wm.sendMessage(msg.ToId, []byte(fmt.Sprintf("用户%d发来消息: %s", msg.FromId, msg.MessageInfo))); err != nil {
			// 发送失败，不存储到数据库，直接通知发送方
			log.Sugar.Warnf("消息发送失败: 用户%d -> 用户%d, 错误: %v", conn.UserID, msg.ToId, err)
			err := wm.sendMessage(conn.UserID, []byte("目标用户不在线或消息发送失败"))
			if err != nil {
				log.Sugar.Warn("[发送错误信息失败]:", conn.UserID, err)
				return err
			}
		} else {
			// 发送成功，存储消息到数据库
			ctx := context.Background()
			_, err := wm.chatClient.SendMessage(ctx, msg)
			if err != nil {
				log.Sugar.Warn("[消息存储失败]:", conn.UserID, err)
				err := wm.sendMessage(conn.UserID, []byte("消息发送成功但存储失败"))
				if err != nil {
					log.Sugar.Warn("发送错误信息失败:", conn.UserID, err)
					return err
				}
			}
		}
	} else {
		// 目标用户不在线，存储为离线消息
		log.Sugar.Infof("[用户 %d 不在线，存储离线消息]", msg.ToId)
		err := wm.storeOfflineMessage(msg)
		if err != nil {
			// 存储失败，不存储到数据库，直接通知发送方
			log.Sugar.Errorf("[离线消息存储失败]: %v", err)
			err := wm.sendMessage(msg.FromId, []byte("消息存储失败"))
			if err != nil {
				log.Sugar.Warn("[发送错误信息失败]:", msg.FromId, err)
				return err
			}
		} else {
			// 存储成功，给发送方回显
			err := wm.sendMessage(msg.FromId, []byte("消息已存储，用户上线时将推送"))
			if err != nil {
				log.Sugar.Warn("[提示信息发送失败]:", msg.FromId, err)
				return err
			}
		}
	}
	return nil
}

// IsUserOnline 检查用户是否在线
func (wm *WebSocketManager) IsUserOnline(userID uint64) (bool, *Connection) {
	wm.mu.RLock()
	defer wm.mu.RUnlock()

	conn, exists := wm.connections[userID]
	if !exists {
		return false, nil
	}
	return true, conn
}

// Register 注册用户的 WebSocket 连接
func (wm *WebSocketManager) register(userID uint64, conn *websocket.Conn) {
	wm.mu.Lock()
	defer wm.mu.Unlock()

	// 如果用户已存在，先注销旧连接
	if oldConn, exists := wm.connections[userID]; exists {
		log.Sugar.Infof("[用户已存在]: %d", userID)
		wm.cleanupConnection(oldConn)
		delete(wm.connections, userID)
		atomic.AddInt64(&wm.connectionCount, -1)

	}

	// 创建新连接
	ctx, cancel := context.WithCancel(context.Background())
	newConn := &Connection{
		UserID: userID,
		Conn:   conn,
		Send:   make(chan []byte, 1024),
		Ctx:    ctx,
		Cancel: cancel,
	}

	// 设置读取限制和超时
	conn.SetReadLimit(maxMessageSize)
	err := conn.SetReadDeadline(time.Now().Add(pongWait))
	if err != nil {
		log.Sugar.Error("[设置读取超时时间失败]:", err)
		return
	}
	conn.SetPongHandler(func(string) error {
		err := conn.SetReadDeadline(time.Now().Add(pongWait))
		if err != nil {
			return err
		}
		return nil
	})

	// 存储新连接
	wm.connections[userID] = newConn
	atomic.AddInt64(&wm.connectionCount, 1)

	// 启动读写协程
	go wm.readLoop(newConn)
	go wm.writeLoop(newConn)

	// 启动推送离线消息协程
	go wm.pushOfflineMessages(userID)

	log.Sugar.Infof("[新用户连接]: %d [当前连接数]: %d", userID, wm.getConnectionCount())
}

// cleanupConnection 清理单个连接
func (wm *WebSocketManager) cleanupConnection(conn *Connection) {
	// 标记连接已关闭
	atomic.StoreInt32(&conn.isClosed, 1)
	// 优雅关闭读写协程
	conn.Cancel()
	// 关闭发送通道，触发writeLoop和readloop退出
	close(conn.Send)
	// 关闭底层连接
	if conn.Conn != nil {
		err := conn.Conn.Close()
		if err != nil {
			log.Sugar.Warn("[关闭WebSocket连接失败]: %v", err)
		}
	}
	// 等待一小段时间，让协程有机会正常退出
	time.Sleep(20 * time.Millisecond)
}

// Unregister 注销用户的 WebSocket 连接
func (wm *WebSocketManager) unregister(userID uint64) error {
	wm.mu.Lock()
	defer wm.mu.Unlock()
	if conn, exists := wm.connections[userID]; exists {
		// 清理连接
		wm.cleanupConnection(conn)
		delete(wm.connections, userID)
		// 减少连接计数
		atomic.AddInt64(&wm.connectionCount, -1)
		log.Sugar.Infof("[用户连接已注销]: %d, [当前连接数]: %d", userID, wm.getConnectionCount())
	} else {
		log.Sugar.Infof("[用户注销失败]: %d [用户不存在]", userID)
	}
	return nil
}

// GetConnectionCount 获取当前连接数
func (wm *WebSocketManager) getConnectionCount() int64 {
	return atomic.LoadInt64(&wm.connectionCount)
}

// SendMessage 发送消息
func (wm *WebSocketManager) sendMessage(userID uint64, message []byte) error {
	wm.mu.RLock()
	defer wm.mu.RUnlock()
	if conn, exists := wm.connections[userID]; exists {
		select {
		case conn.Send <- message:
			return nil
		default:
			return fmt.Errorf("[发送队列已满]: %d", userID)
		}
	} else {
	}

	return fmt.Errorf("[用户未连接]: %d", userID)
}

// StoreOfflineMessage 存储离线消息
func (wm *WebSocketManager) storeOfflineMessage(msg *pb.MessageInfo) error {
	// 通过client调用RPC方法保存离线消息
	message, err := wm.chatClient.SaveOfflineMessage(context.Background(), msg)
	if err != nil {
		log.Sugar.Errorf("[存储离线消息失败]: %v", err)
		return err
	}

	log.Sugar.Infof("[离线消息存储成功]: %s", message)
	return nil
}

// PushOfflineMessages 推送离线消息
func (wm *WebSocketManager) pushOfflineMessages(userID uint64) {
	// 通过client调用RPC方法获取离线消息
	offlineMessages, message, err := wm.chatClient.GetOfflineMessages(context.Background(), userID)
	if err != nil {
		log.Sugar.Error("[获取离线消息失败]: %v", err)
		return
	}

	if len(offlineMessages) == 0 {
		log.Sugar.Infof("[用户 %d 没有离线消息]", userID)
		return
	}

	log.Sugar.Infof("[为用户 %d 推送 %d 条离线消息]: %s", userID, len(offlineMessages), message)

	// 推送每条离线消息
	for _, msg := range offlineMessages {
		// 序列化消息
		data, err := json.Marshal(msg)
		if err != nil {
			log.Sugar.Errorf("[序列化离线消息失败]: %v", err)
			continue
		}

		// 发送消息
		err = wm.sendMessage(userID, data)
		if err != nil {
			log.Sugar.Errorf("[推送离线消息失败]: %v", err)
			continue
		}

		log.Sugar.Infof("[成功推送离线消息: 消息ID=%d, 接收者=%d]", msg.MessageId, userID)
	}
}

// readLoop 从客户端读取消息并推送至服务端
func (wm *WebSocketManager) readLoop(conn *Connection) {
	defer func() {
		// 只有在连接没有被清理的情况下才调用 Unregister
		if atomic.LoadInt32(&conn.isClosed) == 0 {
			conn.unregisterOnce.Do(func() {
				err := wm.unregister(conn.UserID)
				if err != nil {
					log.Sugar.Error("[用户注销失败]:", conn.UserID, err)
				}
			})
		}
	}()

	for {
		select {
		case <-conn.Ctx.Done():
			log.Sugar.Info("[用户连接已取消]:", conn.UserID)
			return
		default:
			_, mess, err := conn.Conn.ReadMessage()
			if err != nil {
				if websocket.IsCloseError(err, websocket.CloseNormalClosure) {
					log.Sugar.Infof("[WebSocket 正常关闭]: %v", conn.UserID, err)
				} else if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					log.Sugar.Infof("[WebSocket 非正常关闭]: %v", conn.UserID, err)
				} else if strings.Contains(err.Error(), "use of closed network connection") {
					log.Sugar.Infof("[WebSocket 连接已关闭]: %v", conn.UserID)
				} else {
					log.Sugar.Infof("[WebSocket 读消息出错或超时]: %v", conn.UserID, err)
				}
				return 
			}

			//服务端收到消息后刷新心跳包等待时间
			_ = conn.Conn.SetReadDeadline(time.Now().Add(pongWait))

			msg := &Message{}
			if err := json.Unmarshal(mess, msg); err != nil {
				// 解析失败，给发送方回显错误
				log.Sugar.Warn("[消息格式错误]:", err)
				errMsg := []byte("消息格式错误")
				err := wm.sendMessage(conn.UserID, errMsg)
				if err != nil {
					log.Sugar.Warn("[发送错误信息失败]:", conn.UserID, err)
					continue
				}
				continue
			}

			wm.SendMessageToUser(msg, 0)
		}
	}
}

// writeLoop 读取服务端的管道内的消息并向客户端发送消息
func (wm *WebSocketManager) writeLoop(conn *Connection) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		// 只有在连接没有被主动清理的情况下才调用 Unregister
		if atomic.LoadInt32(&conn.isClosed) == 0 {
			conn.unregisterOnce.Do(func() {
				err := wm.unregister(conn.UserID)
				if err != nil {
					log.Sugar.Error("[用户注销失败]:", conn.UserID, err)
				}
			})
		}
	}()
	for {
		select {
		case <-conn.Ctx.Done():
			log.Sugar.Info("[用户连接已取消]:", conn.UserID)
			return
		case message, ok := <-conn.Send:
			if !ok || atomic.LoadInt32(&conn.isClosed) == 1 {
				return
			}
			err := conn.Conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if err != nil {
				return
			}
			w, err := conn.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			_, err = w.Write(message)
			if err != nil {
				return
			}
			// 处理待发送队列中的所有消息
			n := len(conn.Send)
			for i := 0; i < n; i++ {
				_, err := w.Write([]byte{'\n'})
				if err != nil {
					return
				}
				_, err = w.Write(<-conn.Send)
				if err != nil {
					return
				}
			}
			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			if atomic.LoadInt32(&conn.isClosed) == 1 {
				return
			}
			//设置写入超时时间
			err := conn.Conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if err != nil {
				return
			}
			//发送心跳包 用于检测链接是否正常在线
			if err := conn.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				log.Sugar.Warnf("心跳包发送失败，关闭连接: %v", conn.UserID, err)
				return
			}
		}
	}
}

package main

import (
	"log"
	"net/http"
	"strconv"
	"tchat/infrastructure/initializer"
	"tchat/internal/middleware"
	"tchat/internal/modules/auth"
	"tchat/internal/modules/chat"
	"tchat/internal/modules/info"
	"tchat/internal/modules/user"
	"tchat/internal/utils"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

var clients = make(map[uint]*websocket.Conn)
var broadcast = make(chan Message)
var rooms = make(map[string][]uint) // roomID -> []userID

type Message struct {
	Type         string                 `json:"type"`
	UserID       uint                   `json:"user_id"`
	TargetUserID uint                   `json:"target_user_id"`
	Content      string                 `json:"content"`
	RoomID       string                 `json:"room_id,omitempty"`
	Data         map[string]interface{} `json:"data,omitempty"`
	Timestamp    time.Time              `json:"timestamp"`
}

type MessageHandler func(conn *websocket.Conn, msg Message, userID uint)

var messageHandlers = map[string]MessageHandler{
	"chat":         handleChatMessage,
	"typing":       handleTypingMessage,
	"typing_stop":  handleTypingStopMessage,
	"join_room":    handleJoinRoom,
	"leave_room":   handleLeaveRoom,
	"ping":         handlePing,
	"status":       handleStatusMessage,
	"group_chat":   handleGroupChatMessage,
	"notification": handleNotification,
}

// Реєстрація нових обробників
func RegisterHandler(messageType string, handler MessageHandler) {
	messageHandlers[messageType] = handler
}

func init() {
	initializer.LoadEnvVariables()
	initializer.ConnectToDb()
	initializer.InitLogs()
	initializer.InitValidating()

	utils.InitAppURL()
}

func main() {
	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	router.Static("/public", "./public")
	api := router.Group("/api")
	{
		info.RegisterUtilRoutes(api)
		auth.RegisterAuthRoutes(api)

		chatGroup := api.Group("/chats")
		chatGroup.Use(middleware.RequireAuth)
		{
			chat.RegisterChatRoutes(chatGroup)
		}

		userGroup := api.Group("/user")
		userGroup.Use(middleware.RequireAuth)
		{
			user.RegisterUserRoutes(userGroup)
		}
	}

	router.GET("/ws", func(c *gin.Context) {
		userIDStr := c.Query("user_id") // ws://localhost:8080/ws?user_id=123
		userID, _ := strconv.Atoi(userIDStr)
		wsHandler(c.Writer, c.Request, uint(userID))
	})

	go handleMessages()
	router.Run()
}

func wsHandler(w http.ResponseWriter, r *http.Request, userID uint) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[ERROR] Upgrade failed: %v", err)
		return
	}
	defer func() {
		conn.Close()
		delete(clients, userID)
		removeUserFromAllRooms(userID)
		log.Printf("[INFO] User %d disconnected", userID)
	}()

	clients[userID] = conn
	log.Printf("[INFO] User %d connected", userID)

	conn.WriteJSON(Message{
		Type:      "system",
		Content:   "Connected successfully",
		Timestamp: time.Now(),
	})

	for {
		var msg Message
		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Printf("[ERROR] Read error from user %d: %v", userID, err)
			break
		}

		msg.UserID = userID // Забезпечуємо правильний UserID
		msg.Timestamp = time.Now()

		// Викликаємо відповідний обробник
		if handler, exists := messageHandlers[msg.Type]; exists {
			go handler(conn, msg, userID)
		} else {
			log.Printf("[WARN] Unknown message type: %s from user %d", msg.Type, userID)
			conn.WriteJSON(Message{
				Type:    "error",
				Content: "Unknown message type: " + msg.Type,
			})
		}
	}
}

// Обробники повідомлень

func handleChatMessage(conn *websocket.Conn, msg Message, userID uint) {
	log.Printf("[INFO] Chat message from %d to %d: %s", userID, msg.TargetUserID, msg.Content)

	// Перевіряємо чи повідомлення не пусте
	if msg.Content == "" {
		conn.WriteJSON(Message{
			Type:    "error",
			Content: "Message content cannot be empty",
		})
		return
	}

	// Якщо є отримувач — надсилаємо тільки йому
	if targetConn, ok := clients[msg.TargetUserID]; ok {
		err := targetConn.WriteJSON(msg)
		if err != nil {
			log.Printf("[ERROR] Failed to send message to user %d: %v", msg.TargetUserID, err)
		}
	} else {
		// Користувач не в мережі
		conn.WriteJSON(Message{
			Type:    "info",
			Content: "User is offline. Message will be delivered when they come online.",
		})
	}
}

func handleTypingMessage(conn *websocket.Conn, msg Message, userID uint) {
	log.Printf("[INFO] User %d is typing to %d", userID, msg.TargetUserID)

	if targetConn, ok := clients[msg.TargetUserID]; ok {
		targetConn.WriteJSON(Message{
			Type:      "typing",
			UserID:    userID,
			Timestamp: time.Now(),
		})
	}
}

func handleTypingStopMessage(conn *websocket.Conn, msg Message, userID uint) {
	log.Printf("[INFO] User %d stopped typing to %d", userID, msg.TargetUserID)

	if targetConn, ok := clients[msg.TargetUserID]; ok {
		targetConn.WriteJSON(Message{
			Type:      "typing_stop",
			UserID:    userID,
			Timestamp: time.Now(),
		})
	}
}

func handleJoinRoom(conn *websocket.Conn, msg Message, userID uint) {
	if msg.RoomID == "" {
		conn.WriteJSON(Message{
			Type:    "error",
			Content: "Room ID is required",
		})
		return
	}

	log.Printf("[INFO] User %d joined room %s", userID, msg.RoomID)

	// Додаємо користувача в кімнату
	rooms[msg.RoomID] = append(rooms[msg.RoomID], userID)

	// Повідомляємо користувача про успішне приєднання
	conn.WriteJSON(Message{
		Type:      "room_joined",
		RoomID:    msg.RoomID,
		Content:   "Successfully joined room " + msg.RoomID,
		Timestamp: time.Now(),
	})

	// Повідомляємо інших користувачів кімнати
	notifyRoomUsers(msg.RoomID, Message{
		Type:      "user_joined_room",
		UserID:    userID,
		RoomID:    msg.RoomID,
		Content:   "User joined the room",
		Timestamp: time.Now(),
	}, userID)
}

func handleLeaveRoom(conn *websocket.Conn, msg Message, userID uint) {
	if msg.RoomID == "" {
		conn.WriteJSON(Message{
			Type:    "error",
			Content: "Room ID is required",
		})
		return
	}

	log.Printf("[INFO] User %d left room %s", userID, msg.RoomID)

	// Видаляємо користувача з кімнати
	removeUserFromRoom(userID, msg.RoomID)

	// Повідомляємо користувача
	conn.WriteJSON(Message{
		Type:      "room_left",
		RoomID:    msg.RoomID,
		Content:   "Successfully left room " + msg.RoomID,
		Timestamp: time.Now(),
	})

	// Повідомляємо інших користувачів кімнати
	notifyRoomUsers(msg.RoomID, Message{
		Type:      "user_left_room",
		UserID:    userID,
		RoomID:    msg.RoomID,
		Content:   "User left the room",
		Timestamp: time.Now(),
	}, userID)
}

func handleGroupChatMessage(conn *websocket.Conn, msg Message, userID uint) {
	if msg.RoomID == "" {
		conn.WriteJSON(Message{
			Type:    "error",
			Content: "Room ID is required for group messages",
		})
		return
	}

	if msg.Content == "" {
		conn.WriteJSON(Message{
			Type:    "error",
			Content: "Message content cannot be empty",
		})
		return
	}

	log.Printf("[INFO] Group message from %d in room %s: %s", userID, msg.RoomID, msg.Content)

	// Відправляємо повідомлення всім користувачам кімнати
	notifyRoomUsers(msg.RoomID, msg, 0) // 0 означає відправити всім
}

func handlePing(conn *websocket.Conn, msg Message, userID uint) {
	conn.WriteJSON(Message{
		Type:      "pong",
		Timestamp: time.Now(),
	})
}

func handleStatusMessage(conn *websocket.Conn, msg Message, userID uint) {
	// Встановлюємо статус користувача (online, away, busy, etc.)
	status := "online"
	if statusVal, ok := msg.Data["status"].(string); ok {
		status = statusVal
	}

	log.Printf("[INFO] User %d changed status to %s", userID, status)

	// Можна зберегти статус в базі даних
	// Тут просто підтверджуємо зміну статусу
	conn.WriteJSON(Message{
		Type:    "status_updated",
		Content: "Status updated to " + status,
		Data: map[string]interface{}{
			"status": status,
		},
		Timestamp: time.Now(),
	})
}

func handleNotification(conn *websocket.Conn, msg Message, userID uint) {
	log.Printf("[INFO] Notification from %d to %d: %s", userID, msg.TargetUserID, msg.Content)

	if targetConn, ok := clients[msg.TargetUserID]; ok {
		targetConn.WriteJSON(Message{
			Type:      "notification",
			UserID:    userID,
			Content:   msg.Content,
			Data:      msg.Data,
			Timestamp: time.Now(),
		})
	}
}

// Допоміжні функції

func notifyRoomUsers(roomID string, msg Message, excludeUserID uint) {
	if users, exists := rooms[roomID]; exists {
		for _, uid := range users {
			if excludeUserID != 0 && uid == excludeUserID {
				continue // Пропускаємо користувача, якщо потрібно
			}
			if conn, ok := clients[uid]; ok {
				err := conn.WriteJSON(msg)
				if err != nil {
					log.Printf("[ERROR] Failed to send message to user %d in room %s: %v", uid, roomID, err)
				}
			}
		}
	}
}

func removeUserFromRoom(userID uint, roomID string) {
	if users, exists := rooms[roomID]; exists {
		for i, uid := range users {
			if uid == userID {
				rooms[roomID] = append(users[:i], users[i+1:]...)
				break
			}
		}
		// Якщо кімната порожня, видаляємо її
		if len(rooms[roomID]) == 0 {
			delete(rooms, roomID)
		}
	}
}

func removeUserFromAllRooms(userID uint) {
	for roomID, users := range rooms {
		for i, uid := range users {
			if uid == userID {
				rooms[roomID] = append(users[:i], users[i+1:]...)
				// Повідомляємо інших користувачів кімнати
				notifyRoomUsers(roomID, Message{
					Type:      "user_left_room",
					UserID:    userID,
					RoomID:    roomID,
					Content:   "User disconnected",
					Timestamp: time.Now(),
				}, userID)
				break
			}
		}
		// Якщо кімната порожня, видаляємо її
		if len(rooms[roomID]) == 0 {
			delete(rooms, roomID)
		}
	}
}

func broadcastToAll(msg Message) {
	for userID, client := range clients {
		err := client.WriteJSON(msg)
		if err != nil {
			log.Printf("[ERROR] Broadcast error to user %d: %v", userID, err)
			client.Close()
			delete(clients, userID)
		}
	}
}

func broadcastToRoom(msg Message) {
	if msg.RoomID == "" {
		return
	}
	notifyRoomUsers(msg.RoomID, msg, 0)
}

func handleMessages() {
	for {
		msg := <-broadcast

		switch msg.Type {
		case "broadcast_all":
			broadcastToAll(msg)
		case "broadcast_room":
			broadcastToRoom(msg)
		default:
			if msg.TargetUserID == 0 {
				// Якщо немає конкретного адресата, відправляємо всім
				broadcastToAll(msg)
			} else {
				// Відправляємо конкретному користувачу
				if targetConn, ok := clients[msg.TargetUserID]; ok {
					err := targetConn.WriteJSON(msg)
					if err != nil {
						log.Printf("[ERROR] Broadcast error to user %d: %v", msg.TargetUserID, err)
						targetConn.Close()
						delete(clients, msg.TargetUserID)
					}
				}
			}
		}
	}
}

// Приклад як використовувати broadcast з іншої частини додатка
func SendNotificationToUser(userID uint, message string) {
	broadcast <- Message{
		Type:         "notification",
		TargetUserID: userID,
		Content:      message,
		Timestamp:    time.Now(),
	}
}

func SendBroadcastMessage(message string) {
	broadcast <- Message{
		Type:      "broadcast_all",
		Content:   message,
		Timestamp: time.Now(),
	}
}

func SendRoomMessage(roomID, message string) {
	broadcast <- Message{
		Type:      "broadcast_room",
		RoomID:    roomID,
		Content:   message,
		Timestamp: time.Now(),
	}
}
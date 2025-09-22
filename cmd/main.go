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

type Message struct {
	UserID       uint   `json:"user_id"`
	TargetUserID uint   `json:"target_user_id"`
	Content      string `json:"content"`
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
        log.Printf("[INFO] User %d disconnected", userID)
    }()

    clients[userID] = conn
    log.Printf("[INFO] User %d connected", userID)

    for {
        var msg Message
        err := conn.ReadJSON(&msg)
        if err != nil {
            log.Printf("[ERROR] Read error from user %d: %v", userID, err)
            break
        }

        // Викликаємо відповідний обробник
        if handler, exists := messageHandlers[msg.Type]; exists {
            go handler(conn, msg, userID)
        } else {
            log.Printf("[WARN] Unknown message type: %s", msg.Type)
        }
    }
}

func handleMessages() {
    for {
        msg := <-broadcast

        // Якщо треба відправити всім
        if msg.TargetUserID == 0 {
            // for client := range clients {
            //     err := client.WriteJSON(msg)
            //     if err != nil {
            //         log.Printf("error: %v", err)
            //         client.Close()
            //         delete(clients, client)
            //     }
            // }
        } else {
            // Якщо повідомлення має конкретного адресата
            if targetConn, ok := clients[msg.TargetUserID]; ok {
                err := targetConn.WriteJSON(msg)
                if err != nil {
                    log.Printf("error: %v", err)
                    targetConn.Close()
                    delete(clients, msg.TargetUserID)
                }
            }
        }
    }
}
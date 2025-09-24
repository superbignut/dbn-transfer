package main

import (
	"fmt"
	"go-back/service"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化 Gin 路由
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},                   // 允许的前端地址
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}, // 允许的 HTTP 方法
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"}, // 允许的请求头
		ExposeHeaders:    []string{"Content-Length"},                          // 允许暴露的响应头
		AllowCredentials: true,                                                // 是否允许携带 Cookie
		MaxAge:           12 * time.Hour,                                      // 预检请求缓存时间
	}))

	// 设置 POST /api/chat 路由
	r.POST("/chat", service.UseChatHandler)

	r.POST("/api/chat1", gin.WrapH(http.HandlerFunc(service.NewChatHandler)))

	fmt.Println("Compile Successfully!")
	// 启动服务器（默认监听 0.0.0.0:8080）
	r.Run(":8080")
}

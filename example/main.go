package main

import (
	"embed"
	"fmt"

	embedcacher "github.com/robinwlive/gin-embed-cacher"

	"github.com/gin-gonic/gin"
)

// 1. 嵌入前端静态文件
//
//go:embed static/*
var staticFS embed.FS

// 6. 主函数：启动服务
func main() {
	r := gin.Default()

	// 使用封装好的中间件
	// "static" 是 embed.FS 中的根目录名
	// 包名根据 cacher.go 里的定义，如果是 package embedcacher 则用 embedcacher
	// 假设根目录的 cacher.go package 仍为 embedcacher
	cacher := embedcacher.New(staticFS, "static")
	r.Use(cacher.CacheMiddleware())

	// 兜底路由：处理404（非静态文件请求）
	r.NoRoute(func(c *gin.Context) {
		c.Header("Content-Type", "text/plain; charset=utf-8")
		c.String(404, "404 Not Found")
	})

	// 启动服务（端口8080）
	fmt.Println("Server executing on :8080")
	if err := r.Run(":8080"); err != nil {
		panic("服务启动失败：" + err.Error())
	}
}

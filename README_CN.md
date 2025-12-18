# GinEmbedCacher

[English](README.md) | [中文文档](README_CN.md)

**GinEmbedCacher** 是一个开箱即用的 Gin 中间件，专门用于解决 Go `embed` 静态文件的 CDN 缓存问题。

它能自动处理 `ETag`、`Last-Modified` 和差异化的 `Cache-Control` 策略，助你轻松实现：
*   🚀 **HTML 秒级更新**（不缓存或短缓存）
*   📦 **静态资源长期缓存**（7天+，节省带宽）
*   📉 **大幅降低 CDN 回源率**（支持 304 协商缓存）

## 背景

在使用 `go:embed` 托管静态文件时，常见的痛点包括：
1.  **发版后用户看旧页面**：缺少精细的缓存控制，HTML 被长缓存。
2.  **CDN 流量浪费**：缺少 `ETag` 或 `304` 支持，CDN 频繁回源下载未变文件。
3.  **Last-Modified 不准**：`embed` 文件的修改时间通常对应编译时间。

本库通过一个简单的中间件解决上述所有问题。

## 功能特性

*   ✅ **自动计算 ETag**：启动时预计算文件 hash。
*   ✅ **智能 Cache-Control**：
    *   HTML: `max-age=60` (60秒)
    *   JS/CSS/Img: `max-age=604800` (7天)
*   ✅ **完整协商缓存**：支持 `If-None-Match` / `If-Modified-Since`，返回 `304 Not Modified`。
*   ✅ **SPA 友好**：支持单页应用路由。

## 安装

```bash
go get github.com/robinwlive/gin-embed-cacher
```

## 使用方法

只需 3 步即可集成：

1.  **引入包**
2.  **使用 `go:embed`**
3.  **注册中间件**

```go
package main

import (
	"embed"
	"github.com/gin-gonic/gin"
	"github.com/robinwlive/gin-embed-cacher" // 引入包
)

// 1. 嵌入静态文件目录 (例如 static/)
//go:embed static/*
var staticFS embed.FS

func main() {
	r := gin.Default()

	// 2. 初始化缓存中间件
	// 参数1: embed.FS 文件系统
	// 参数2: 在 embed 中的根目录名 (例 "static")
	embedHandler := embedcacher.New(staticFS, "static")

	// 3. 注册中间件
	r.Use(embedHandler.CacheMiddleware())

	r.Run(":8080")
}
```

## 运行示例

本项目包含一个完整的示例，演示了如何使用该中间件。

1.  进入示例目录：
    ```bash
    cd example
    ```

2.  运行服务：
    ```bash
    go run main.go
    ```

3.  验证效果：
    ```bash
    # 访问 HTML (短缓存)
    curl -I http://localhost:8080/index.html
    # 预期: Cache-Control: public, max-age=60

    # 访问 CSS (长缓存)
    curl -I http://localhost:8080/css/app.css
    # 预期: Cache-Control: public, max-age=604800
    ```

## 进阶配置

*   **构建时间注入**：建议在生产构建时注入真实时间。
*   **自定义配置**：(计划中) 支持自定义不同文件类型的缓存时长。

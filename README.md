# GinEmbedCacher

[中文文档](README_CN.md) | [English](README.md)

**GinEmbedCacher** is a drop-in Gin middleware designed to solve CDN caching issues for `go:embed` static files.

It automatically handles `ETag`, `Last-Modified`, and differentiated `Cache-Control` strategies, helping you achieve:
*   🚀 **Instant HTML Updates** (No cache or short cache)
*   📦 **Long-term Asset Caching** (7+ days for JS/CSS/Images)
*   📉 **Reduced Origin Traffic** (Full 304 Not Modified support)

## Background

When using `go:embed` to host static files, common pitfalls include:
1.  **Stale Content**: HTML cached too long, preventing users from seeing updates.
2.  **Wasted Bandwidth**: Lack of `ETag`/`304` support causes CDNs to re-fetch unchanged files.
3.  **Inaccurate Last-Modified**: Embedded files often have the compile time as their mod time.

This library solves all these problems with a simple middleware.

## Features

*   ✅ **Automatic ETag**: Pre-calculates file hashes at startup.
*   ✅ **Smart Cache-Control**:
    *   HTML: `max-age=60` (60s)
    *   JS/CSS/Img: `max-age=604800` (7 days)
*   ✅ **Negotiation Cache**: Supports `If-None-Match` / `If-Modified-Since` (returns 304).
*   ✅ **SPA Friendly**: Works well with Single Page Applications.

## Installation

```bash
go get github.com/robinwlive/gin-embed-cacher
```

## Usage

Integrate in 3 simple steps:

1.  **Import**
2.  **Embed Files**
3.  **Register Middleware**

```go
package main

import (
	"embed"
	"github.com/gin-gonic/gin"
	"github.com/robinwlive/gin-embed-cacher"
)

// 1. Embed your static directory (e.g., static/)
//go:embed static/*
var staticFS embed.FS

func main() {
	r := gin.Default()

	// 2. Initialize the middleware
	// Arg 1: The embed.FS
	// Arg 2: The root directory name inside embed (e.g., "static")
	embedHandler := embedcacher.New(staticFS, "static")

	// 3. Use the middleware
	r.Use(embedHandler.CacheMiddleware())

	r.Run(":8080")
}
```

## Running the Example

This project includes a complete example.

1.  Go to the example directory:
    ```bash
    cd example
    ```

2.  Run the server:
    ```bash
    go run main.go
    ```

3.  Verify:
    ```bash
    # Check HTML (Short cache)
    curl -I http://localhost:8080/index.html
    # Expect: Cache-Control: public, max-age=60

    # Check CSS (Long cache)
    curl -I http://localhost:8080/css/app.css
    # Expect: Cache-Control: public, max-age=604800
    ```

## Advanced

*   **Build Time**: Inject real build time via `-ldflags` in production.
*   **Customization**: (Planned) Support for custom cache durations.

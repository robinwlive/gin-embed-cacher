package embedcacher

import (
	"crypto/md5"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// FileMeta stores metadata for cache
type FileMeta struct {
	Content     []byte
	Size        int64
	ModTime     time.Time
	ETag        string
	ContentType string
}

// EmbedCacher handles the caching logic
type EmbedCacher struct {
	fs            embed.FS
	root          string
	fileMetaCache sync.Map
	buildTime     time.Time
}

// New creates a new EmbedCacher
func New(fs embed.FS, root string) *EmbedCacher {
	cacher := &EmbedCacher{
		fs:        fs,
		root:      root,
		buildTime: time.Now().UTC(), // You might want to allow this to be set via options
	}
	cacher.preload()
	return cacher
}

// preload walks the fs and calculates metadata
func (e *EmbedCacher) preload() {
	// Ensure root doesn't start or end with slash for fs.WalkDir compatibility
	// But fs.WalkDir expects "static" not "/static"
	walkRoot := e.root
	if walkRoot == "" {
		walkRoot = "."
	}

	_ = fs.WalkDir(e.fs, walkRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}

		content, err := e.fs.ReadFile(path)
		if err != nil {
			return err
		}

		hash := md5.Sum(content)
		etag := fmt.Sprintf(`"%s"`, hex.EncodeToString(hash[:]))

		contentType := http.DetectContentType(content)
		if strings.HasSuffix(path, ".css") {
			contentType = "text/css; charset=utf-8"
		} else if strings.HasSuffix(path, ".js") {
			contentType = "application/javascript; charset=utf-8"
		} else if strings.HasSuffix(path, ".html") {
			contentType = "text/html; charset=utf-8"
		}

		// Calculate URL path
		// If root is "static", and path is "static/css/app.css", we want "/css/app.css"
		urlPath := path
		if e.root != "" && e.root != "." {
			urlPath = strings.TrimPrefix(path, e.root)
		}

		// Ensure it starts with /
		if !strings.HasPrefix(urlPath, "/") {
			urlPath = "/" + urlPath
		}

		// Normalize index.html to /
		if urlPath == "/index.html" {
			e.fileMetaCache.Store("/", &FileMeta{
				Content:     content,
				Size:        int64(len(content)),
				ModTime:     e.buildTime,
				ETag:        etag,
				ContentType: contentType,
			})
		}

		e.fileMetaCache.Store(urlPath, &FileMeta{
			Content:     content,
			Size:        int64(len(content)),
			ModTime:     e.buildTime,
			ETag:        etag,
			ContentType: contentType,
		})

		return nil
	})
}

// CacheMiddleware returns the gin middleware
func (e *EmbedCacher) CacheMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		reqPath := c.Request.URL.Path
		if reqPath == "/" {
			reqPath = "/"
		}

		metaVal, ok := e.fileMetaCache.Load(reqPath)
		if !ok {
			c.Next()
			return
		}
		meta := metaVal.(*FileMeta)

		e.setCacheControl(c, reqPath)
		c.Header("ETag", meta.ETag)
		c.Header("Last-Modified", meta.ModTime.Format(time.RFC1123))

		if e.isNotModified(c, meta) {
			c.Status(http.StatusNotModified)
			c.Abort()
			return
		}

		c.Header("Content-Type", meta.ContentType)
		c.Data(http.StatusOK, meta.ContentType, meta.Content)
		c.Abort()
	}
}

func (e *EmbedCacher) setCacheControl(c *gin.Context, path string) {
	switch {
	case strings.HasSuffix(path, ".js"), strings.HasSuffix(path, ".css"),
		strings.HasSuffix(path, ".png"), strings.HasSuffix(path, ".jpg"),
		strings.HasSuffix(path, ".svg"), strings.HasSuffix(path, ".woff2"):
		c.Header("Cache-Control", "public, max-age=604800")
	case strings.HasSuffix(path, ".html") || path == "/":
		c.Header("Cache-Control", "public, max-age=60")
	default:
		c.Header("Cache-Control", "public, max-age=86400")
	}
}

func (e *EmbedCacher) isNotModified(c *gin.Context, meta *FileMeta) bool {
	if ifNoneMatch := c.GetHeader("If-None-Match"); ifNoneMatch != "" {
		clientETag := strings.TrimPrefix(ifNoneMatch, "W/")
		serverETag := strings.TrimPrefix(meta.ETag, "W/")
		if clientETag == serverETag {
			return true
		}
	}

	if ifModifiedSince := c.GetHeader("If-Modified-Since"); ifModifiedSince != "" {
		sinceTime, err := time.Parse(time.RFC1123, ifModifiedSince)
		if err == nil && !meta.ModTime.After(sinceTime.Add(1*time.Second)) {
			return true
		}
	}

	return false
}

package middleware

import (
	"bytes"
	"github.com/goccy/go-json"
	"io"
	"net/http"
	"sql-generator/conf"
	"time"

	"sql-generator/utils"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// RateLimiter 限流中间件
func RateLimiter(cfg *conf.Config) gin.HandlerFunc {
	limiter := rate.NewLimiter(rate.Limit(cfg.Server.RateLimit), cfg.Server.RateLimit)

	return func(c *gin.Context) {
		if !limiter.Allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"code": 429,
				"msg":  "请求过于频繁，请稍后再试",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// TimeoutMiddleware 超时中间件
func TimeoutMiddleware(cfg *conf.Config) gin.HandlerFunc {
	timeout := time.Duration(cfg.Server.Timeout) * time.Second

	return func(c *gin.Context) {
		// 设置超时
		done := make(chan struct{})

		go func() {
			c.Next()
			done <- struct{}{}
		}()

		select {
		case <-time.After(timeout):
			c.JSON(http.StatusRequestTimeout, gin.H{
				"code": 408,
				"msg":  "请求超时",
			})
			c.Abort()
		case <-done:
			return
		}
	}
}

// SecurityHeaders 安全头部中间件
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 设置安全相关的HTTP头部
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Header("Content-Security-Policy", "default-src 'self'")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Permissions-Policy", "geolocation=(), microphone=(), camera=()")

		c.Next()
	}
}

// SQLInjectionCheck SQL注入检查中间件
func SQLInjectionCheck(cfg *conf.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 只检查SQL相关请求
		if c.Request.URL.Path == "/api/sql/execute" ||
			c.Request.URL.Path == "/api/sql/validate" {

			// 如果是GET请求，检查查询参数
			if c.Request.Method == "GET" {
				query := c.Request.URL.RawQuery
				if query != "" {
					if ok, msg := utils.CheckSQLInjection(query, cfg.Security.AllowedSQLOperations); !ok {
						c.JSON(http.StatusBadRequest, gin.H{
							"code": 400,
							"msg":  msg,
						})
						c.Abort()
						return
					}
				}
			}

			// 如果是POST请求，检查请求体
			if c.Request.Method == "POST" {
				var req struct {
					SQL string `json:"sql"`
				}

				// 复制请求体数据
				bodyBytes, _ := c.GetRawData()

				// 解析检查
				if err := json.Unmarshal(bodyBytes, &req); err == nil && req.SQL != "" {
					if ok, msg := utils.CheckSQLInjection(req.SQL, cfg.Security.AllowedSQLOperations); !ok {
						c.JSON(http.StatusBadRequest, gin.H{
							"code": 400,
							"msg":  msg,
						})
						c.Abort()
						return
					}
				}
				// 重置请求体
				c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			}
		}
		c.Next()
	}
}

// RequestSizeLimit 请求大小限制中间件
func RequestSizeLimit(maxSize int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxSize)
		c.Next()
	}
}

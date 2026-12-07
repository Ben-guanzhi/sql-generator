package middleware

import (
	"bytes"
	"gopkg.in/natefinch/lumberjack.v2"
	"io"
	"os"
	"time"

	"sql-generator/conf"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

var logger *logrus.Logger

// InitLogger 初始化日志系统
func InitLogger(cfg *conf.Config) error {
	logger = logrus.New()

	// 设置日志级别
	level, err := logrus.ParseLevel(cfg.Logging.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)

	// 设置日志格式
	if cfg.Logging.Format == "json" {
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
		})
	} else {
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: time.RFC3339,
		})
	}

	// 设置日志输出
	if cfg.Logging.Output != "" {
		// 创建日志目录
		if err := os.MkdirAll("./logs", 0755); err != nil {
			return err
		}

		logger.SetOutput(&lumberjack.Logger{
			Filename:   cfg.Logging.Output,
			MaxSize:    cfg.Logging.MaxSizeMB, // MB
			MaxBackups: cfg.Logging.MaxBackups,
			MaxAge:     cfg.Logging.MaxAgeDays, // days
			Compress:   true,
		})

		// 同时输出到控制台
		logger.AddHook(&consoleHook{})
	}

	return nil
}

// consoleHook 控制台输出钩子
type consoleHook struct{}

func (h *consoleHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

func (h *consoleHook) Fire(entry *logrus.Entry) error {
	// 在开发模式下输出到控制台
	if conf.Get().Server.Mode == "debug" {
		formatted, err := entry.Logger.Formatter.Format(entry)
		if err != nil {
			return err
		}
		os.Stdout.Write(formatted)
	}
	return nil
}

// GetLogger 获取日志实例
func GetLogger() *logrus.Logger {
	return logger
}

// RequestLogger 请求日志中间件
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// 记录请求体（用于调试）
		var requestBody []byte
		if c.Request.Body != nil {
			requestBody, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
		}

		// 记录响应体
		writer := &responseWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = writer

		// 处理请求
		c.Next()

		// 计算处理时间
		latency := time.Since(start)

		// 构建日志条目
		entry := logger.WithFields(logrus.Fields{
			"timestamp":      start.Format(time.RFC3339),
			"client_ip":      c.ClientIP(),
			"method":         c.Request.Method,
			"path":           c.Request.URL.Path,
			"query":          c.Request.URL.RawQuery,
			"status_code":    c.Writer.Status(),
			"latency_ms":     latency.Milliseconds(),
			"user_agent":     c.Request.UserAgent(),
			"content_type":   c.GetHeader("Content-Type"),
			"content_length": c.Request.ContentLength,
		})

		// 添加用户信息（如果已认证）
		if username, exists := c.Get("username"); exists {
			entry = entry.WithField("username", username)
		}

		// 根据状态码选择日志级别
		status := c.Writer.Status()
		switch {
		case status >= 500:
			entry.Error("Server error")
		case status >= 400:
			entry.Warn("Client error")
		case status >= 300:
			entry.Info("Redirection")
		default:
			entry.Info("Request completed")
		}

		// 记录慢请求
		if latency > 3*time.Second {
			logger.WithFields(logrus.Fields{
				"latency_ms": latency.Milliseconds(),
				"path":       c.Request.URL.Path,
				"method":     c.Request.Method,
			}).Warn("Slow request detected")
		}
	}
}

// responseWriter 自定义响应写入器
type responseWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *responseWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// SQLQueryLogger SQL查询日志中间件
func SQLQueryLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 只记录SQL相关请求
		if c.Request.URL.Path == "/api/sql/execute" ||
			c.Request.URL.Path == "/api/sql/validate" {

			// 记录SQL查询
			c.Set("sql_logger", &sqlLogger{
				timestamp: time.Now(),
				path:      c.Request.URL.Path,
				clientIP:  c.ClientIP(),
			})
		}

		c.Next()

		// 记录SQL执行结果
		if logger, exists := c.Get("sql_logger"); exists {
			sqlLog := logger.(*sqlLogger)
			sqlLog.duration = time.Since(sqlLog.timestamp)

			// 记录到SQL日志文件
			sqlLogger := GetLogger().WithFields(logrus.Fields{
				"timestamp": sqlLog.timestamp.Format(time.RFC3339),
				"client_ip": sqlLog.clientIP,
				"path":      sqlLog.path,
				"duration":  sqlLog.duration.Milliseconds(),
				"username":  c.GetString("username"),
			})

			if c.Writer.Status() >= 400 {
				sqlLogger.Error("SQL execution failed")
			} else {
				sqlLogger.Info("SQL execution completed")
			}
		}
	}
}

type sqlLogger struct {
	timestamp time.Time
	duration  time.Duration
	path      string
	clientIP  string
}

// ErrorLogger 错误日志中间件
func ErrorLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// 检查是否有错误
		if len(c.Errors) > 0 {
			for _, err := range c.Errors {
				logger.WithFields(logrus.Fields{
					"path":   c.Request.URL.Path,
					"method": c.Request.Method,
					"client": c.ClientIP(),
					"error":  err.Error(),
				}).Error("Request error")
			}
		}
	}
}

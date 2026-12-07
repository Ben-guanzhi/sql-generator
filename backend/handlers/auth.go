package handlers

import (
	"database/sql"
	"github.com/golang-jwt/jwt/v5"
	"net/http"
	"os"
	"strings"
	"time"

	"sql-generator/conf"
	"sql-generator/models"
	"sql-generator/utils"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	cfg *conf.Config
	db  *sql.DB
}

func NewAuthHandler(cfg *conf.Config, db *sql.DB) *AuthHandler {
	return &AuthHandler{cfg: cfg, db: db}
}

// Register 用户注册
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":  400,
			"msg":   "请求参数错误",
			"error": err.Error(),
		})
		return
	}

	// 验证用户名和密码
	if req.Username == "" || req.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "用户名和密码不能为空",
		})
		return
	}

	// 检查用户名是否已存在
	var count int
	err := h.db.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", req.Username).Scan(&count)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "服务器内部错误",
			"error": err.Error(),
		})
		return
	}

	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "用户名已存在",
		})
		return
	}

	// 哈希密码
	hashedPassword, err := utils.HashPassword(req.Password, h.cfg.Crypto.BcryptCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "服务器内部错误",
			"error": err.Error(),
		})
		return
	}

	// 创建用户
	result, err := h.db.Exec(`
		INSERT INTO users (username, password, email, role, created_at, updated_at) 
		VALUES (?, ?, ?, ?, ?, ?)
	`, req.Username, hashedPassword, req.Email, "user", time.Now(), time.Now())

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "创建用户失败",
			"error": err.Error(),
		})
		return
	}

	userID, _ := result.LastInsertId()

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "注册成功",
		"data": gin.H{
			"id":       userID,
			"username": req.Username,
			"email":    req.Email,
			"role":     "user",
		},
	})
}

// Login 用户登录
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":  400,
			"msg":   "请求参数错误",
			"error": err.Error(),
		})
		return
	}
	// 查询用户
	var user models.User
	err := h.db.QueryRow(`
		SELECT id, username, password, email, role, status, last_login 
		FROM users WHERE username = ?
	`, req.Username).Scan(&user.ID, &user.Username, &user.Password, &user.Email,
		&user.Role, &user.Status, &user.LastLogin)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "用户名或密码错误",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":  500,
				"msg":   "服务器内部错误",
				"error": err.Error(),
			})
		}
		return
	}

	// 检查用户状态
	if user.Status != "active" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code": 401,
			"msg":  "用户已被禁用",
		})
		return
	}

	// 验证密码
	if !utils.VerifyPassword(user.Password, req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code": 401,
			"msg":  "用户名或密码错误",
		})
		return
	}

	// 生成JWT token
	token, err := utils.GenerateToken(user.Username, h.cfg.JWT.Secret, h.cfg.JWT.ExpireHours)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "生成token失败",
			"error": err.Error(),
		})
		return
	}

	// 更新最后登录时间
	_, _ = h.db.Exec("UPDATE users SET last_login = ? WHERE id = ?", time.Now(), user.ID)

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "登录成功",
		"data": gin.H{
			"token": token,
			"user": gin.H{
				"id":       user.ID,
				"username": user.Username,
				"email":    user.Email,
				"role":     user.Role,
			},
		},
	})
}

// GetProfile 获取用户信息
func (h *AuthHandler) GetProfile(c *gin.Context) {
	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code": 401,
			"msg":  "未授权",
		})
		return
	}

	var user models.User
	err := h.db.QueryRow(`
		SELECT id, username, email, role, status, last_login, created_at, updated_at 
		FROM users WHERE username = ?
	`, username).Scan(&user.ID, &user.Username, &user.Email, &user.Role,
		&user.Status, &user.LastLogin, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "获取用户信息失败",
			"error": err.Error(),
		})
		return
	}

	// 隐藏敏感信息
	user.Password = ""

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "获取成功",
		"data": user,
	})
}

// ChangePassword 修改密码
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code": 401,
			"msg":  "未授权",
		})
		return
	}

	var req models.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":  400,
			"msg":   "请求参数错误",
			"error": err.Error(),
		})
		return
	}

	// 验证旧密码
	var currentPassword string
	err := h.db.QueryRow("SELECT password FROM users WHERE username = ?", username).Scan(&currentPassword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "服务器内部错误",
			"error": err.Error(),
		})
		return
	}

	if !utils.VerifyPassword(currentPassword, req.OldPassword) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "旧密码错误",
		})
		return
	}

	// 哈希新密码
	newHashedPassword, err := utils.HashPassword(req.NewPassword, h.cfg.Crypto.BcryptCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "服务器内部错误",
			"error": err.Error(),
		})
		return
	}

	// 更新密码
	_, err = h.db.Exec("UPDATE users SET password = ?, updated_at = ? WHERE username = ?",
		newHashedPassword, time.Now(), username)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "更新密码失败",
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "密码修改成功",
	})
}

// 管理员认证中间件
func (h *AuthHandler) AdminAuthMiddleware(cfg *conf.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 从请求头获取token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "缺少认证令牌",
			})
			c.Abort()
			return
		}

		// 2. 检查Bearer token格式
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "令牌格式错误",
			})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// 3. 解析和验证token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// 验证签名方法
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(cfg.JWT.Secret), nil
		})

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":  401,
				"msg":   "无效的令牌",
				"error": err.Error(),
			})
			c.Abort()
			return
		}

		// 4. 验证token是否有效
		if !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "令牌已失效",
			})
			c.Abort()
			return
		}

		// 5. 获取claims
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "无效的令牌声明",
			})
			c.Abort()
			return
		}

		// 6. 验证用户名
		username, ok := claims["username"].(string)
		if !ok || username == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "无效的用户名",
			})
			c.Abort()
			return
		}

		// 7. 验证用户角色是否为管理员
		role, ok := claims["role"].(string)
		if !ok || role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{
				"code": 403,
				"msg":  "权限不足，需要管理员权限",
			})
			c.Abort()
			return
		}

		// 8. 验证token是否过期
		exp, ok := claims["exp"].(float64)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "令牌过期时间无效",
			})
			c.Abort()
			return
		}

		if int64(exp) < utils.GetCurrentTimestamp() {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "令牌已过期",
			})
			c.Abort()
			return
		}

		// 9. 将用户信息存储到上下文中
		c.Set("username", username)
		c.Set("role", role)
		c.Set("user_id", claims["user_id"])

		// 10. 记录访问日志
		c.Set("admin_access", true)

		c.Next()
	}
}

// GetAllUsers 获取所有用户（管理员）
func (h *AuthHandler) GetAllUsers(c *gin.Context) {
	rows, err := h.db.Query(`
		SELECT id, username, email, role, status, last_login, created_at, updated_at 
		FROM users ORDER BY created_at DESC 
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "获取用户列表失败",
			"error": err.Error(),
		})
		return
	}
	defer rows.Close()

	var users []gin.H
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.Role,
			&user.Status, &user.LastLogin, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			continue
		}
		users = append(users, gin.H{
			"id":         user.ID,
			"username":   user.Username,
			"email":      user.Email,
			"role":       user.Role,
			"status":     user.Status,
			"last_login": user.LastLogin,
			"created_at": user.CreatedAt,
			"updated_at": user.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "获取成功",
		"data": users,
	})
}

// CreateUser 创建用户（管理员）
func (h *AuthHandler) CreateUser(c *gin.Context) {
	var req models.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":  400,
			"msg":   "请求参数错误",
			"error": err.Error(),
		})
		return
	}

	// 检查用户名是否已存在
	var count int
	err := h.db.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", req.Username).Scan(&count)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "服务器内部错误",
			"error": err.Error(),
		})
		return
	}

	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "用户名已存在",
		})
		return
	}

	// 哈希密码
	hashedPassword, err := utils.HashPassword(req.Password, h.cfg.Crypto.BcryptCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "服务器内部错误",
			"error": err.Error(),
		})
		return
	}

	// 创建用户
	result, err := h.db.Exec(`
		INSERT INTO users (username, password, email, role, status, created_at, updated_at) 
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, req.Username, hashedPassword, req.Email, req.Role, req.Status, time.Now(), time.Now())

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "创建用户失败",
			"error": err.Error(),
		})
		return
	}

	userID, _ := result.LastInsertId()

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "创建成功",
		"data": gin.H{
			"id":       userID,
			"username": req.Username,
			"email":    req.Email,
			"role":     req.Role,
			"status":   req.Status,
		},
	})
}

// DeleteUser 删除用户（管理员）
func (h *AuthHandler) DeleteUser(c *gin.Context) {
	userID := c.Param("id")

	// 不能删除自己
	currentUsername, _ := c.Get("username")
	var username string
	err := h.db.QueryRow("SELECT username FROM users WHERE id = ?", userID).Scan(&username)
	if err == nil && username == currentUsername {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "不能删除自己",
		})
		return
	}

	// 删除用户
	_, err = h.db.Exec("DELETE FROM users WHERE id = ?", userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "删除用户失败",
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "删除成功",
	})
}

// GetSecurityConfig 获取安全配置
func (h *AuthHandler) GetSecurityConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "获取成功",
		"data": gin.H{
			"sql_injection_check": h.cfg.Security.SQLInjectionCheck,
			"allowed_operations":  h.cfg.Security.AllowedSQLOperations,
			"max_query_rows":      h.cfg.Security.MaxQueryRows,
			"allow_drop_table":    h.cfg.Security.AllowDropTable,
			"allow_delete":        h.cfg.Security.AllowDelete,
			"rate_limit":          h.cfg.Server.RateLimit,
			"timeout_seconds":     h.cfg.Server.Timeout,
		},
	})
}

// GetLogs 获取日志（管理员）
func (h *AuthHandler) GetLogs(c *gin.Context) {
	// 简化实现：返回日志文件信息
	logPath := h.cfg.Logging.Output
	if logPath == "" {
		logPath = "./logs/app.log"
	}

	fileInfo, err := os.Stat(logPath)
	if os.IsNotExist(err) {
		c.JSON(http.StatusOK, gin.H{
			"code": 200,
			"msg":  "暂无日志",
			"data": []string{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "获取成功",
		"data": gin.H{
			"log_path":  logPath,
			"file_size": fileInfo.Size(),
			"modified":  fileInfo.ModTime().Format(time.RFC3339),
		},
	})
}

// GetMetrics 获取指标（管理员）
func (h *AuthHandler) GetMetrics(c *gin.Context) {
	// 获取用户总数
	var userCount int
	h.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&userCount)

	// 获取活跃用户数（最近30天登录过）
	var activeUserCount int
	h.db.QueryRow("SELECT COUNT(*) FROM users WHERE last_login > ?",
		time.Now().Add(-30*24*time.Hour)).Scan(&activeUserCount)

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "获取成功",
		"data": gin.H{
			"total_users":   userCount,
			"active_users":  activeUserCount,
			"server_uptime": time.Since(startTime).String(),
		},
	})
}

// JWTAuthMiddleware JWT认证中间件（通用）
func JWTAuthMiddleware(cfg *conf.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 从请求头获取token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "缺少认证令牌",
			})
			c.Abort()
			return
		}

		// 2. 检查Bearer token格式
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "令牌格式错误",
			})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// 3. 解析和验证token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// 验证签名方法
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(cfg.JWT.Secret), nil
		})

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":  401,
				"msg":   "无效的令牌",
				"error": err.Error(),
			})
			c.Abort()
			return
		}

		// 4. 验证token是否有效
		if !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "令牌已失效",
			})
			c.Abort()
			return
		}

		// 5. 获取claims
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "无效的令牌声明",
			})
			c.Abort()
			return
		}

		// 6. 验证用户名
		username, ok := claims["username"].(string)
		if !ok || username == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "无效的用户名",
			})
			c.Abort()
			return
		}

		// 7. 验证用户角色
		role, ok := claims["role"].(string)
		if !ok {
			role = "user" // 默认角色
		}

		// 8. 验证token是否过期
		exp, ok := claims["exp"].(float64)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "令牌过期时间无效",
			})
			c.Abort()
			return
		}

		if int64(exp) < utils.GetCurrentTimestamp() {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "令牌已过期",
			})
			c.Abort()
			return
		}

		// 9. 将用户信息存储到上下文中
		c.Set("username", username)
		c.Set("role", role)
		c.Set("user_id", claims["user_id"])

		// 10. 检查用户状态
		status, ok := claims["status"].(string)
		if ok && status != "active" {
			c.JSON(http.StatusForbidden, gin.H{
				"code": 403,
				"msg":  "用户已被禁用",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

var startTime = time.Now()

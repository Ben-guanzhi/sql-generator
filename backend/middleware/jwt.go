package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"net/http"
	"sql-generator/conf"
	"sql-generator/utils"
	"strings"
)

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

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Writer.Header().Set("Access-Control-Expose-Headers", "Content-Length")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusOK)
			return
		}

		c.Next()
	}
}

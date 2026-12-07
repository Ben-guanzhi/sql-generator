package models

import (
	"database/sql"
	"time"
)

// User 用户模型
type User struct {
	ID        int64        `json:"id"`
	Username  string       `json:"username"`
	Password  string       `json:"-"`
	Email     string       `json:"email"`
	Role      string       `json:"role"`
	Status    string       `json:"status"`
	LastLogin sql.NullTime `json:"last_login"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Email    string `json:"email"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// ChangePasswordRequest 修改密码请求
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}

// CreateUserRequest 创建用户请求（管理员）
type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Email    string `json:"email"`
	Role     string `json:"role" binding:"required"`
	Status   string `json:"status"`
}

// SqlRequest SQL请求
type SqlRequest struct {
	SQL          string `json:"sql" binding:"required"`
	DatabaseType string `json:"db_type"` // mysql, oracle, postgres, sqlite, sqlserver
}

// ValidationResult SQL验证结果
type ValidationResult struct {
	Valid   bool   `json:"valid"`
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// ExecutionResult SQL执行结果
type ExecutionResult struct {
	Code    int                      `json:"code"`
	Columns []string                 `json:"columns"`
	Data    []map[string]interface{} `json:"data"`
	Error   string                   `json:"error,omitempty"`
}

// TableInfo 表信息
type TableInfo struct {
	Name    string       `json:"name"`
	Comment string       `json:"comment"`
	Label   string       `json:"label"`
	Fields  []TableField `json:"fields"`
}
type TableField struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	Type  string `json:"type,omitempty"`
}

// ColumnInfo 列信息
type ColumnInfo struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	IsNullable   string `json:"is_nullable"`
	DefaultValue string `json:"default_value"`
	Comment      string `json:"comment"`
}

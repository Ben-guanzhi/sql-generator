package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"sql-generator/conf"
	"strings"
	"time"

	_ "sql-generator/conf"
	"sql-generator/models"
	"sql-generator/utils"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	_ "github.com/sijms/go-ora/v2"
	_ "modernc.org/sqlite"
)

type SQLHandler struct {
	cfg *conf.Config
}

// 添加查询历史相关的结构体
type QueryHistory struct {
	ID            int64     `json:"id"`
	Username      string    `json:"username"`
	SQL           string    `json:"sql"`
	Status        string    `json:"status"` // success, error
	ErrorMessage  string    `json:"error_message,omitempty"`
	AffectedRows  int64     `json:"affected_rows,omitempty"`
	ExecutionTime int64     `json:"execution_time"` // 毫秒
	IPAddress     string    `json:"ip_address"`
	CreatedAt     time.Time `json:"created_at"`
}

type QueryHistoryRequest struct {
	Page      int    `form:"page" json:"page"`
	PageSize  int    `form:"page_size" json:"page_size"`
	UserID    int64  `form:"user_id" json:"user_id,omitempty"`
	Status    string `form:"status" json:"status,omitempty"`
	StartDate string `form:"start_date" json:"start_date,omitempty"`
	EndDate   string `form:"end_date" json:"end_date,omitempty"`
}

func NewSQLHandler(cfg *conf.Config) *SQLHandler {
	return &SQLHandler{cfg: cfg}
}

// getConnection 根据数据库类型获取数据库连接
func (h *SQLHandler) getConnection(databaseType string) (*sql.DB, error) {
	return conf.GetDatabaseConnection(h.cfg, databaseType)
}

type RequestParams struct {
	SQL          string `json:"sql"`
	DatabaseType string `json:"database_type"` // mysql, oracle, postgres, sqlite, sqlserver
}

func (h *SQLHandler) ValidateSQL(c *gin.Context) {
	var req models.SqlRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":  400,
			"msg":   "请求参数错误",
			"error": err.Error(),
		})
		return
	}

	// 清理SQL语句
	req.SQL = utils.SanitizeSQL(req.SQL)

	// 检查SQL注入
	if h.cfg.Security.SQLInjectionCheck {
		if ok, msg := utils.CheckSQLInjection(req.SQL, h.cfg.Security.AllowedSQLOperations); !ok {
			c.JSON(http.StatusOK, models.ValidationResult{
				Valid:   false,
				Code:    400,
				Message: msg,
			})
			return
		}
	}

	// 获取数据库连接
	db, err := h.getConnection(req.DatabaseType)
	if err != nil {
		c.JSON(http.StatusOK, models.ValidationResult{
			Valid:   false,
			Code:    400,
			Message: "数据库连接失败: " + err.Error(),
		})
		return
	}
	defer db.Close()

	// 使用EXPLAIN验证SQL语法（根据数据库类型调整）
	explainSQL := h.getExplainSQL(req.SQL, req.DatabaseType)
	_, err = db.Exec(explainSQL)
	if err != nil {
		c.JSON(http.StatusOK, models.ValidationResult{
			Valid:   false,
			Code:    400,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.ValidationResult{
		Valid:   true,
		Code:    200,
		Message: "SQL语法正确",
	})
}

// 添加 GetQueryHistory 方法到 SQLHandler 结构体
func (h *SQLHandler) GetQueryHistory(c *gin.Context) {
	var req QueryHistoryRequest

	// 解析查询参数
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":  400,
			"msg":   "请求参数错误",
			"error": err.Error(),
		})
		return
	}

	// 设置默认值
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 20
	}

	// 获取当前用户
	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code": 401,
			"msg":  "未授权",
		})
		return
	}

	// 获取用户角色
	userRole, _ := c.Get("role")
	isAdmin := userRole == "admin"

	// 获取查询历史
	history, total, err := h.getQueryHistoryFromDB(username.(string), isAdmin, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "获取查询历史失败",
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "获取成功",
		"data": gin.H{
			"list": history,
			"pagination": gin.H{
				"page":       req.Page,
				"page_size":  req.PageSize,
				"total":      total,
				"total_page": (total + int64(req.PageSize) - 1) / int64(req.PageSize),
			},
		},
	})
}

// getQueryHistoryFromDB 从数据库获取查询历史
func (h *SQLHandler) getQueryHistoryFromDB(username string, isAdmin bool, req QueryHistoryRequest) ([]QueryHistory, int64, error) {
	// 获取SQLite连接
	db, err := h.getConnection("sqlite")
	if err != nil {
		return nil, 0, err
	}
	defer db.Close()

	// 构建查询条件
	var conditions []string
	var args []interface{}

	// 如果不是管理员，只能查看自己的查询历史
	if !isAdmin {
		conditions = append(conditions, "username = ?")
		args = append(args, username)
	}

	// 按用户ID筛选
	if req.UserID > 0 {
		// 需要先通过用户名获取用户ID
		var userID int64
		err := db.QueryRow("SELECT id FROM users WHERE id = ?", req.UserID).Scan(&userID)
		if err == nil {
			conditions = append(conditions, "user_id = ?")
			args = append(args, req.UserID)
		}
	}

	// 按状态筛选
	if req.Status != "" {
		conditions = append(conditions, "status = ?")
		args = append(args, req.Status)
	}

	// 按日期范围筛选
	if req.StartDate != "" {
		conditions = append(conditions, "created_at >= ?")
		args = append(args, req.StartDate)
	}
	if req.EndDate != "" {
		conditions = append(conditions, "created_at <= ?")
		args = append(args, req.EndDate)
	}

	// 构建WHERE子句
	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// 查询总数
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM query_history %s", whereClause)
	var total int64
	err = db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// 查询数据
	offset := (req.Page - 1) * req.PageSize
	query := fmt.Sprintf(`
		SELECT id, username, sql, status, error_message, affected_rows, 
		       execution_time, ip_address, created_at 
		FROM query_history 
		%s 
		ORDER BY created_at DESC 
		LIMIT ? OFFSET ?
	`, whereClause)

	args = append(args, req.PageSize, offset)
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var history []QueryHistory
	for rows.Next() {
		var item QueryHistory
		err := rows.Scan(
			&item.ID,
			&item.Username,
			&item.SQL,
			&item.Status,
			&item.ErrorMessage,
			&item.AffectedRows,
			&item.ExecutionTime,
			&item.IPAddress,
			&item.CreatedAt,
		)
		if err != nil {
			continue
		}

		// 截断过长的SQL语句
		if len(item.SQL) > 500 {
			item.SQL = item.SQL[:500] + "..."
		}

		history = append(history, item)
	}

	return history, total, nil
}

func (h *SQLHandler) ExecuteSQL(c *gin.Context) {
	var req models.SqlRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":  400,
			"msg":   "请求参数错误",
			"error": err.Error(),
		})
		return
	}

	// 清理SQL语句
	req.SQL = utils.SanitizeSQL(req.SQL)

	// 检查SQL注入
	if h.cfg.Security.SQLInjectionCheck {
		if ok, msg := utils.CheckSQLInjection(req.SQL, h.cfg.Security.AllowedSQLOperations); !ok {
			c.JSON(http.StatusOK, models.ExecutionResult{
				Error: msg,
			})
			return
		}
	}

	// 检查危险操作
	if !h.isOperationAllowed(req.SQL) {
		c.JSON(http.StatusOK, models.ExecutionResult{
			Error: "不允许执行此类型的SQL操作",
		})
		return
	}

	// 获取数据库连接
	db, err := h.getConnection(req.DatabaseType)
	if err != nil {
		c.JSON(http.StatusOK, models.ExecutionResult{
			Error: "数据库连接失败: " + err.Error(),
		})
		return
	}
	defer db.Close()

	// 执行SQL查询
	rows, err := db.Query(req.SQL)
	if err != nil {
		c.JSON(http.StatusOK, models.ExecutionResult{
			Error: err.Error(),
		})
		return
	}
	defer rows.Close()

	// 获取列信息
	columns, err := rows.Columns()
	if err != nil {
		c.JSON(http.StatusOK, models.ExecutionResult{
			Error: err.Error(),
		})
		return
	}

	// 处理结果集
	data := make([]map[string]interface{}, 0)
	rowCount := 0

	for rows.Next() {
		// 限制返回行数
		if rowCount >= h.cfg.Security.MaxQueryRows {
			c.JSON(http.StatusOK, models.ExecutionResult{
				Columns: columns,
				Data:    data,
				Error:   "结果集超过最大限制，已截断",
			})
			return
		}

		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range columns {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			c.JSON(http.StatusOK, models.ExecutionResult{
				Error: err.Error(),
			})
			return
		}

		row := make(map[string]interface{})
		for i, col := range columns {
			val := values[i]
			// 处理NULL值和其他类型转换
			if val == nil {
				row[col] = nil
			} else {
				// 根据类型进行转换
				switch v := val.(type) {
				case []byte:
					row[col] = string(v)
				default:
					row[col] = v
				}
			}
		}
		data = append(data, row)
		rowCount++
	}

	if err := rows.Err(); err != nil {
		c.JSON(http.StatusOK, models.ExecutionResult{
			Error: err.Error(),
		})
		return
	}

	// 记录执行统计
	c.Set("sql_execution_stats", map[string]interface{}{
		"row_count":     rowCount,
		"column_count":  len(columns),
		"sql_length":    len(req.SQL),
		"database_type": req.DatabaseType,
	})

	c.JSON(http.StatusOK, models.ExecutionResult{
		Code:    200,
		Columns: columns,
		Data:    data,
	})
}

func (h *SQLHandler) isOperationAllowed(sql string) bool {
	sql = strings.ToUpper(strings.TrimSpace(sql))

	// 检查DROP TABLE
	if !h.cfg.Security.AllowDropTable && strings.Contains(sql, "DROP TABLE") {
		return false
	}

	// 检查DELETE
	if !h.cfg.Security.AllowDelete && strings.Contains(sql, "DELETE FROM") {
		return false
	}

	// 检查ALTER TABLE
	if strings.Contains(sql, "ALTER TABLE") {
		return false
	}

	// 检查TRUNCATE
	if strings.Contains(sql, "TRUNCATE TABLE") {
		return false
	}

	return true
}

// getExplainSQL 根据数据库类型获取EXPLAIN语句
func (h *SQLHandler) getExplainSQL(sql, databaseType string) string {
	switch strings.ToLower(databaseType) {
	case "mysql", "postgres", "postgresql":
		return "EXPLAIN " + sql
	case "oracle":
		return "EXPLAIN PLAN FOR " + sql
	case "sqlserver", "mssql":
		return "SET SHOWPLAN_XML ON; " + sql + " SET SHOWPLAN_XML OFF;"
	case "sqlite":
		return "EXPLAIN QUERY PLAN " + sql
	default:
		return "EXPLAIN " + sql
	}
}

package utils

import (
	"regexp"
	"strings"
)

// SQLInjectionPatterns 常见的SQL注入模式
var SQLInjectionPatterns = []string{
	`(?i)(union\s+select)`,
	`(?i)(insert\s+into)`,
	`(?i)(update\s+.+\s+set)`,
	`(?i)(delete\s+from)`,
	`(?i)(drop\s+table)`,
	`(?i)(truncate\s+table)`,
	`(?i)(alter\s+table)`,
	`(?i)(create\s+table)`,
	`(?i)(exec\s*\(|execute\s*\(|sp_executesql)`,
	`(?i)(xp_cmdshell|sp_addlogin|sp_adduser)`,
	`(?i)(--|\/\*|\*\/|#)`, // 注释
	`(?i)(waitfor\s+delay)`,
	`(?i)(sleep\s*\(\d+\))`,
	`(?i)(benchmark\s*\(\d+)`,
	`(?i)(load_file\s*\()`,
	`(?i)(into\s+outfile|into\s+dumpfile)`,
	`(?i)(select\s+.+\s+from\s+.+\s+where\s+.+=.+or\s+.+=.+)`,
}

// DangerousSQLKeywords 危险SQL关键字
var DangerousSQLKeywords = []string{
	"UNION", "INSERT", "UPDATE", "DELETE", "DROP", "TRUNCATE",
	"ALTER", "CREATE", "GRANT", "REVOKE", "EXEC", "EXECUTE",
	"XP_CMDSHELL", "WAITFOR", "SLEEP", "BENCHMARK",
	"LOAD_FILE", "INTO OUTFILE", "INTO DUMPFILE",
	"SHUTDOWN", "KILL", "SHOW PROCESSLIST",
}

// CheckSQLInjection 检查SQL注入
func CheckSQLInjection(sql string, allowedOperations []string) (bool, string) {
	// 1. 检查SQL语句是否为空
	sql = strings.TrimSpace(sql)
	if sql == "" {
		return false, "SQL语句不能为空"
	}

	// 2. 转换为大写用于检查
	upperSQL := strings.ToUpper(sql)

	// 3. 检查是否以允许的操作开头
	operationAllowed := false
	for _, op := range allowedOperations {
		if strings.HasPrefix(upperSQL, op) {
			operationAllowed = true
			break
		}
	}

	if !operationAllowed {
		return false, "不允许的SQL操作类型"
	}

	// 4. 检查危险关键字组合
	for _, pattern := range SQLInjectionPatterns {
		re := regexp.MustCompile(pattern)
		if re.MatchString(sql) {
			return false, "检测到潜在的SQL注入攻击"
		}
	}

	// 5. 检查分号后的危险操作
	parts := strings.Split(sql, ";")
	if len(parts) > 1 {
		for i := 1; i < len(parts); i++ {
			part := strings.TrimSpace(parts[i])
			if part != "" {
				for _, keyword := range DangerousSQLKeywords {
					if strings.Contains(strings.ToUpper(part), keyword) {
						return false, "检测到多语句SQL注入"
					}
				}
			}
		}
	}

	// 6. 检查注释
	if strings.Contains(sql, "--") || strings.Contains(sql, "/*") || strings.Contains(sql, "#") {
		// 允许注释，但需要进一步检查
		re := regexp.MustCompile(`(?i)(--|\/\*|\*\/|#)`)
		if re.MatchString(sql) {
			// 检查注释后是否有危险操作
			cleanedSQL := re.ReplaceAllString(sql, " ")
			for _, keyword := range DangerousSQLKeywords {
				if strings.Contains(strings.ToUpper(cleanedSQL), keyword+" ") {
					return false, "检测到注释中的SQL注入"
				}
			}
		}
	}

	// 7. 检查括号嵌套深度（防止缓冲区溢出攻击）
	if countNestedParentheses(sql) > 20 {
		return false, "SQL语句嵌套深度过大"
	}

	// 8. 检查SQL长度
	if len(sql) > 10000 {
		return false, "SQL语句过长"
	}

	return true, ""
}

// countNestedParentheses 计算括号嵌套深度
func countNestedParentheses(sql string) int {
	maxDepth := 0
	currentDepth := 0

	for _, ch := range sql {
		if ch == '(' {
			currentDepth++
			if currentDepth > maxDepth {
				maxDepth = currentDepth
			}
		} else if ch == ')' {
			currentDepth--
			if currentDepth < 0 {
				return -1 // 括号不匹配
			}
		}
	}

	return maxDepth
}

// SanitizeSQL 清理SQL语句
func SanitizeSQL(sql string) string {
	// 移除多余的空格
	sql = strings.Join(strings.Fields(sql), " ")

	// 移除控制字符
	re := regexp.MustCompile(`[\x00-\x08\x0B\x0C\x0E-\x1F\x7F]`)
	sql = re.ReplaceAllString(sql, "")

	return sql
}

// ExtractTableNames 从SQL中提取表名（用于权限检查）
func ExtractTableNames(sql string) []string {
	re := regexp.MustCompile(`(?i)(?:from|join|into|update)\s+([a-zA-Z_][a-zA-Z0-9_]*)`)
	matches := re.FindAllStringSubmatch(sql, -1)

	tables := make([]string, 0, len(matches))
	for _, match := range matches {
		if len(match) > 1 {
			tables = append(tables, strings.ToLower(match[1]))
		}
	}

	return tables
}

package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"sql-generator/conf"
	"sql-generator/models"

	"github.com/gin-gonic/gin"
)

type TableHandler struct {
	cfg *conf.Config
}

func NewTableHandler(cfg *conf.Config) *TableHandler {
	return &TableHandler{cfg: cfg}
}

func (h *TableHandler) GetTables(c *gin.Context) {
	dbType := c.DefaultQuery("db_type", "mysql")

	// 获取数据库连接
	db, err := conf.GetDatabaseConnection(h.cfg, dbType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "数据库连接失败",
			"error":   err.Error(),
		})
		return
	}
	defer db.Close()

	// 获取表列表
	tables, err := h.getTablesForDatabase(db, dbType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "查询表列表失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": tables,
	})
}

// getTablesForDatabase 根据数据库类型获取表列表
func (h *TableHandler) getTablesForDatabase(db *sql.DB, dbType string) ([]models.TableInfo, error) {
	var tables []models.TableInfo

	switch dbType {
	case "mysql":
		query := "SELECT table_name, table_comment FROM information_schema.tables WHERE table_schema = ?"
		rows, err := db.Query(query, h.cfg.Database.MySQL.Database)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var tableName, tableComment string
			if err := rows.Scan(&tableName, &tableComment); err != nil {
				continue
			}

			fields, err := h.getTableFields(db, dbType, tableName)
			if err != nil {
				continue
			}

			label := tableName
			if tableComment != "" {
				label = tableComment
			}

			tables = append(tables, models.TableInfo{
				Name:   tableName,
				Label:  label,
				Fields: fields,
			})
		}

	case "postgres":
		query := "SELECT table_name, table_comment FROM information_schema.tables WHERE table_schema = 'public'"
		rows, err := db.Query(query)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var tableName, tableComment string
			if err := rows.Scan(&tableName, &tableComment); err != nil {
				continue
			}

			fields, err := h.getTableFields(db, dbType, tableName)
			if err != nil {
				continue
			}

			label := tableName
			if tableComment != "" {
				label = tableComment
			}

			tables = append(tables, models.TableInfo{
				Name:   tableName,
				Label:  label,
				Fields: fields,
			})
		}

	case "oracle":
		query := "SELECT table_name, comments FROM user_tab_comments"
		rows, err := db.Query(query)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var tableName, tableComment string
			if err := rows.Scan(&tableName, &tableComment); err != nil {
				continue
			}

			fields, err := h.getTableFields(db, dbType, tableName)
			if err != nil {
				continue
			}

			label := tableName
			if tableComment != "" {
				label = tableComment
			}

			tables = append(tables, models.TableInfo{
				Name:   tableName,
				Label:  label,
				Fields: fields,
			})
		}

	case "sqlserver":
		query := "SELECT name, CONVERT(NVARCHAR(MAX), description) FROM sys.tables LEFT JOIN sys.extended_properties ON sys.tables.object_id = sys.extended_properties.major_id AND sys.extended_properties.minor_id = 0 AND sys.extended_properties.name = 'MS_Description'"
		rows, err := db.Query(query)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var tableName, tableComment string
			if err := rows.Scan(&tableName, &tableComment); err != nil {
				continue
			}

			fields, err := h.getTableFields(db, dbType, tableName)
			if err != nil {
				continue
			}

			label := tableName
			if tableComment != "" {
				label = tableComment
			}

			tables = append(tables, models.TableInfo{
				Name:   tableName,
				Label:  label,
				Fields: fields,
			})
		}

	case "sqlite":
		query := "SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'"
		rows, err := db.Query(query)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var tableName string
			if err := rows.Scan(&tableName); err != nil {
				continue
			}

			fields, err := h.getTableFields(db, dbType, tableName)
			if err != nil {
				continue
			}
			fmt.Println(fields)
			tables = append(tables, models.TableInfo{
				Name:   tableName,
				Label:  tableName,
				Fields: fields,
			})
		}
	}

	return tables, nil
}

// getTableColumns 获取表列信息
func (h *TableHandler) getTableColumns(db *sql.DB, dbType, tableName string) ([]models.ColumnInfo, error) {
	var columns []models.ColumnInfo

	switch dbType {
	case "mysql":
		query := fmt.Sprintf("SHOW FULL COLUMNS FROM `%s`", tableName)
		rows, err := db.Query(query)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var (
				field      string
				typ        string
				collation  sql.NullString
				null       string
				key        sql.NullString
				defaultVal sql.NullString
				extra      sql.NullString
				privileges sql.NullString
				comment    sql.NullString
			)

			if err := rows.Scan(&field, &typ, &collation, &null, &key, &defaultVal, &extra, &privileges, &comment); err != nil {
				continue
			}

			columns = append(columns, models.ColumnInfo{
				Name:         field,
				Type:         typ,
				IsNullable:   null,
				DefaultValue: defaultVal.String,
				Comment:      comment.String,
			})
		}

	case "postgres":
		query := `
			SELECT 
				column_name, 
				data_type, 
				is_nullable, 
				column_default, 
				column_comment 
			FROM information_schema.columns 
			WHERE table_schema = 'public' AND table_name = $1
		`
		rows, err := db.Query(query, tableName)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var name, typ, isNullable, defaultValue, comment string
			if err := rows.Scan(&name, &typ, &isNullable, &defaultValue, &comment); err != nil {
				continue
			}

			columns = append(columns, models.ColumnInfo{
				Name:         name,
				Type:         typ,
				IsNullable:   isNullable,
				DefaultValue: defaultValue,
				Comment:      comment,
			})
		}

	case "oracle":
		query := `
			SELECT 
				column_name, 
				data_type, 
				nullable, 
				data_default, 
				comments 
			FROM user_tab_columns 
			WHERE table_name = UPPER(?) 
			ORDER BY column_id
		`
		rows, err := db.Query(query, tableName)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var name, typ, isNullable, defaultValue, comment string
			if err := rows.Scan(&name, &typ, &isNullable, &defaultValue, &comment); err != nil {
				continue
			}

			columns = append(columns, models.ColumnInfo{
				Name:         name,
				Type:         typ,
				IsNullable:   isNullable,
				DefaultValue: defaultValue,
				Comment:      comment,
			})
		}

	case "sqlserver":
		query := `
			SELECT 
				c.name AS column_name, 
				t.name AS data_type, 
				CASE WHEN c.is_nullable = 1 THEN 'YES' ELSE 'NO' END AS is_nullable, 
				CONVERT(NVARCHAR(MAX), c.default_value) AS default_value, 
				CONVERT(NVARCHAR(MAX), ep.value) AS comment 
			FROM sys.columns c 
			JOIN sys.types t ON c.system_type_id = t.system_type_id 
			LEFT JOIN sys.extended_properties ep ON c.object_id = ep.major_id AND c.column_id = ep.minor_id AND ep.name = 'MS_Description' 
			WHERE c.object_id = OBJECT_ID(?) 
			ORDER BY c.column_id
		`
		rows, err := db.Query(query, tableName)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var name, typ, isNullable, defaultValue, comment string
			if err := rows.Scan(&name, &typ, &isNullable, &defaultValue, &comment); err != nil {
				continue
			}

			columns = append(columns, models.ColumnInfo{
				Name:         name,
				Type:         typ,
				IsNullable:   isNullable,
				DefaultValue: defaultValue,
				Comment:      comment,
			})
		}

	case "sqlite":
		query := fmt.Sprintf("PRAGMA table_info('%s')", tableName)
		rows, err := db.Query(query)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var cid int
			var name, typ, defaultValue string
			var notNull int
			var pk int
			if err := rows.Scan(&cid, &name, &typ, &notNull, &defaultValue, &pk); err != nil {
				continue
			}

			isNullable := "YES"
			if notNull == 1 {
				isNullable = "NO"
			}

			columns = append(columns, models.ColumnInfo{
				Name:         name,
				Type:         typ,
				IsNullable:   isNullable,
				DefaultValue: defaultValue,
				Comment:      "",
			})
		}
	}

	return columns, nil
}

// getTableComment 获取表注释
func (h *TableHandler) getTableComment(db *sql.DB, dbType, tableName string) string {
	switch dbType {
	case "mysql":
		var comment string
		query := "SELECT TABLE_COMMENT FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?"
		err := db.QueryRow(query, h.cfg.Database.MySQL.Database, tableName).Scan(&comment)
		if err != nil {
			return ""
		}
		return comment

	case "postgres":
		var comment string
		query := "SELECT table_comment FROM information_schema.tables WHERE table_schema = 'public' AND table_name = $1"
		err := db.QueryRow(query, tableName).Scan(&comment)
		if err != nil {
			return ""
		}
		return comment

	case "oracle":
		var comment string
		query := "SELECT comments FROM user_tab_comments WHERE table_name = UPPER(?)"
		err := db.QueryRow(query, tableName).Scan(&comment)
		if err != nil {
			return ""
		}
		return comment

	case "sqlserver":
		var comment string
		query := "SELECT CONVERT(NVARCHAR(MAX), value) FROM sys.extended_properties WHERE major_id = OBJECT_ID(?) AND minor_id = 0 AND name = 'MS_Description'"
		err := db.QueryRow(query, tableName).Scan(&comment)
		if err != nil {
			return ""
		}
		return comment

	default:
		return ""
	}
}

// getTableRowCount 获取表行数
func (h *TableHandler) getTableRowCount(db *sql.DB, tableName string) (int64, error) {
	var count int64
	query := fmt.Sprintf("SELECT COUNT(*) FROM `%s`", tableName)
	err := db.QueryRow(query).Scan(&count)
	return count, err
}

// getTableIndexes 获取表索引信息
func (h *TableHandler) getTableIndexes(db *sql.DB, dbType, tableName string) ([]map[string]interface{}, error) {
	var indexes []map[string]interface{}

	switch dbType {
	case "mysql":
		query := fmt.Sprintf("SHOW INDEX FROM `%s`", tableName)
		rows, err := db.Query(query)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var (
				table        string
				nonUnique    int
				keyName      string
				seqInIndex   int
				columnName   string
				collation    sql.NullString
				cardinality  sql.NullInt64
				subPart      sql.NullInt64
				packed       sql.NullString
				isNull       sql.NullString
				indexType    sql.NullString
				comment      sql.NullString
				indexComment sql.NullString
				visible      sql.NullString
				expression   sql.NullString
			)

			if err := rows.Scan(&table, &nonUnique, &keyName, &seqInIndex, &columnName,
				&collation, &cardinality, &subPart, &packed, &isNull, &indexType,
				&comment, &indexComment, &visible, &expression); err != nil {
				continue
			}

			index := map[string]interface{}{
				"index_name":   keyName,
				"column_name":  columnName,
				"non_unique":   nonUnique == 1,
				"seq_in_index": seqInIndex,
				"index_type":   indexType.String,
				"cardinality":  cardinality.Int64,
				"is_unique":    nonUnique == 0,
				"is_primary":   keyName == "PRIMARY",
			}

			indexes = append(indexes, index)
		}

	case "postgres":
		query := `
			SELECT 
				indexname, 
				tablename, 
				indexdef 
			FROM pg_indexes 
			WHERE schemaname = 'public' AND tablename = $1
		`
		rows, err := db.Query(query, tableName)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var indexName, tableName, indexDef string
			if err := rows.Scan(&indexName, &tableName, &indexDef); err != nil {
				continue
			}

			index := map[string]interface{}{
				"index_name": indexName,
				"table_name": tableName,
				"index_def":  indexDef,
				"is_primary": indexName == tableName+"_pkey",
				"is_unique":  false, // 需要从indexDef中解析
			}

			indexes = append(indexes, index)
		}

	case "oracle":
		query := `
			SELECT 
				index_name, 
				column_name, 
				uniqueness, 
				index_type 
			FROM user_ind_columns 
			JOIN user_indexes ON user_ind_columns.index_name = user_indexes.index_name 
			WHERE user_ind_columns.table_name = UPPER(?)
		`
		rows, err := db.Query(query, tableName)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var indexName, columnName, uniqueness, indexType string
			if err := rows.Scan(&indexName, &columnName, &uniqueness, &indexType); err != nil {
				continue
			}

			index := map[string]interface{}{
				"index_name":  indexName,
				"column_name": columnName,
				"is_unique":   uniqueness == "UNIQUE",
				"is_primary":  indexName == tableName+"_PK",
				"index_type":  indexType,
			}

			indexes = append(indexes, index)
		}

	case "sqlserver":
		query := `
			SELECT 
				name AS index_name, 
				type_desc AS index_type, 
				is_unique, 
				is_primary_key 
			FROM sys.indexes 
			WHERE object_id = OBJECT_ID(?)
		`
		rows, err := db.Query(query, tableName)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var indexName, indexType string
			var isUnique, isPrimary bool
			if err := rows.Scan(&indexName, &indexType, &isUnique, &isPrimary); err != nil {
				continue
			}

			index := map[string]interface{}{
				"index_name": indexName,
				"index_type": indexType,
				"is_unique":  isUnique,
				"is_primary": isPrimary,
			}

			indexes = append(indexes, index)
		}

	case "sqlite":
		query := fmt.Sprintf("PRAGMA index_list('%s')", tableName)
		rows, err := db.Query(query)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var seq int
			var name string
			var unique int
			if err := rows.Scan(&seq, &name, &unique); err != nil {
				continue
			}

			index := map[string]interface{}{
				"index_name": name,
				"is_unique":  unique == 1,
				"is_primary": false, // SQLite主键信息需要从表结构中获取
			}

			indexes = append(indexes, index)
		}
	}

	return indexes, nil
}

// getTableForeignKeys 获取表外键信息
func (h *TableHandler) getTableForeignKeys(db *sql.DB, dbType, tableName string) ([]map[string]interface{}, error) {
	var foreignKeys []map[string]interface{}

	switch dbType {
	case "mysql":
		query := `
			SELECT 
				CONSTRAINT_NAME,
				COLUMN_NAME,
				REFERENCED_TABLE_NAME,
				REFERENCED_COLUMN_NAME,
				UPDATE_RULE,
				DELETE_RULE
			FROM information_schema.KEY_COLUMN_USAGE
			WHERE TABLE_SCHEMA = ? 
				AND TABLE_NAME = ? 
				AND REFERENCED_TABLE_NAME IS NOT NULL
		`
		rows, err := db.Query(query, h.cfg.Database.MySQL.Database, tableName)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var (
				constraintName   string
				columnName       string
				referencedTable  string
				referencedColumn string
				updateRule       string
				deleteRule       string
			)

			if err := rows.Scan(&constraintName, &columnName, &referencedTable,
				&referencedColumn, &updateRule, &deleteRule); err != nil {
				continue
			}

			fk := map[string]interface{}{
				"constraint_name":   constraintName,
				"column_name":       columnName,
				"referenced_table":  referencedTable,
				"referenced_column": referencedColumn,
				"update_rule":       updateRule,
				"delete_rule":       deleteRule,
			}

			foreignKeys = append(foreignKeys, fk)
		}

	case "postgres":
		query := `
			SELECT 
				conname AS constraint_name, 
				attname AS column_name, 
				confrelid::regclass AS referenced_table, 
				confkey[1] AS referenced_column
			FROM pg_constraint 
			JOIN pg_attribute ON pg_constraint.conrelid = pg_attribute.attrelid AND pg_constraint.conkey[1] = pg_attribute.attnum
			WHERE contype = 'f' AND conrelid = $1::regclass
		`
		rows, err := db.Query(query, tableName)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var constraintName, columnName, referencedTable string
			var referencedColumn int
			if err := rows.Scan(&constraintName, &columnName, &referencedTable, &referencedColumn); err != nil {
				continue
			}

			fk := map[string]interface{}{
				"constraint_name":   constraintName,
				"column_name":       columnName,
				"referenced_table":  referencedTable,
				"referenced_column": referencedColumn,
			}

			foreignKeys = append(foreignKeys, fk)
		}

	case "oracle":
		query := `
			SELECT 
				constraint_name, 
				column_name, 
				r_constraint_name, 
				(r_constraint_name || '_TABLE') AS referenced_table
			FROM user_cons_columns 
			WHERE constraint_name IN (
				SELECT constraint_name FROM user_constraints 
				WHERE table_name = UPPER(?) AND constraint_type = 'R'
			)
		`
		rows, err := db.Query(query, tableName)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var constraintName, columnName, referencedConstraint, referencedTable string
			if err := rows.Scan(&constraintName, &columnName, &referencedConstraint, &referencedTable); err != nil {
				continue
			}

			fk := map[string]interface{}{
				"constraint_name":  constraintName,
				"column_name":      columnName,
				"referenced_table": referencedTable,
			}

			foreignKeys = append(foreignKeys, fk)
		}

	case "sqlserver":
		query := `
			SELECT 
				fk.name AS constraint_name, 
				col.name AS column_name, 
				reftab.name AS referenced_table, 
				refcol.name AS referenced_column
			FROM sys.foreign_keys fk 
			JOIN sys.foreign_key_columns fkc ON fk.object_id = fkc.constraint_object_id
			JOIN sys.columns col ON fkc.parent_object_id = col.object_id AND fkc.parent_column_id = col.column_id
			JOIN sys.tables reftab ON fkc.referenced_object_id = reftab.object_id
			JOIN sys.columns refcol ON fkc.referenced_object_id = refcol.object_id AND fkc.referenced_column_id = refcol.column_id
			WHERE fk.parent_object_id = OBJECT_ID(?)
		`
		rows, err := db.Query(query, tableName)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var constraintName, columnName, referencedTable, referencedColumn string
			if err := rows.Scan(&constraintName, &columnName, &referencedTable, &referencedColumn); err != nil {
				continue
			}

			fk := map[string]interface{}{
				"constraint_name":   constraintName,
				"column_name":       columnName,
				"referenced_table":  referencedTable,
				"referenced_column": referencedColumn,
			}

			foreignKeys = append(foreignKeys, fk)
		}
	}

	return foreignKeys, nil
}

// getCreateTableSQL 获取建表语句
func (h *TableHandler) getCreateTableSQL(db *sql.DB, dbType, tableName string) (string, error) {
	switch dbType {
	case "mysql":
		var createTableSQL string
		query := fmt.Sprintf("SHOW CREATE TABLE `%s`", tableName)
		err := db.QueryRow(query).Scan(&tableName, &createTableSQL)
		if err != nil {
			return "", err
		}
		return createTableSQL, nil

	case "postgres":
		var createTableSQL string
		query := "SELECT pg_get_tabledef($1::regclass)"
		err := db.QueryRow(query, tableName).Scan(&createTableSQL)
		if err != nil {
			return "", err
		}
		return createTableSQL, nil

	case "oracle":
		// Oracle需要使用DBMS_METADATA包，这里简化处理
		return "Oracle create table SQL not supported", nil

	case "sqlserver":
		var createTableSQL string
		query := "EXEC sp_helptext '?'"
		rows, err := db.Query(query, tableName)
		if err != nil {
			return "", err
		}
		defer rows.Close()

		for rows.Next() {
			var line string
			if err := rows.Scan(&line); err != nil {
				continue
			}
			createTableSQL += line + "\n"
		}
		return createTableSQL, nil

	case "sqlite":
		var createTableSQL string
		query := fmt.Sprintf("SELECT sql FROM sqlite_master WHERE type='table' AND name='%s'", tableName)
		err := db.QueryRow(query).Scan(&createTableSQL)
		if err != nil {
			return "", err
		}
		return createTableSQL, nil

	default:
		return "", fmt.Errorf("unsupported database type for create table SQL: %s", dbType)
	}
}

// getTableSize 获取表大小
func (h *TableHandler) getTableSize(db *sql.DB, dbType, tableName string) (map[string]interface{}, error) {
	switch dbType {
	case "mysql":
		query := `
			SELECT 
				DATA_LENGTH as data_size,
				INDEX_LENGTH as index_size,
				DATA_LENGTH + INDEX_LENGTH as total_size 
			FROM information_schema.TABLES 
			WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?
		`

		var (
			dataSize  sql.NullInt64
			indexSize sql.NullInt64
			totalSize sql.NullInt64
		)

		err := db.QueryRow(query, h.cfg.Database.MySQL.Database, tableName).Scan(
			&dataSize, &indexSize, &totalSize,
		)

		if err != nil {
			return nil, err
		}

		return map[string]interface{}{
			"data_size":     dataSize.Int64,
			"index_size":    indexSize.Int64,
			"total_size":    totalSize.Int64,
			"data_size_mb":  float64(dataSize.Int64) / (1024 * 1024),
			"index_size_mb": float64(indexSize.Int64) / (1024 * 1024),
			"total_size_mb": float64(totalSize.Int64) / (1024 * 1024),
		}, nil

	case "postgres":
		query := `
			SELECT 
				pg_total_relation_size(?) as total_size,
				pg_relation_size(?) as data_size,
				pg_indexes_size(?) as index_size
		`

		var totalSize, dataSize, indexSize int64
		err := db.QueryRow(query, tableName, tableName, tableName).Scan(&totalSize, &dataSize, &indexSize)
		if err != nil {
			return nil, err
		}

		return map[string]interface{}{
			"data_size":     dataSize,
			"index_size":    indexSize,
			"total_size":    totalSize,
			"data_size_mb":  float64(dataSize) / (1024 * 1024),
			"index_size_mb": float64(indexSize) / (1024 * 1024),
			"total_size_mb": float64(totalSize) / (1024 * 1024),
		}, nil

	case "oracle":
		query := `
			SELECT 
				SUM(bytes) as total_size
			FROM user_segments 
			WHERE segment_name = UPPER(?)
		`

		var totalSize int64
		err := db.QueryRow(query, tableName).Scan(&totalSize)
		if err != nil {
			return nil, err
		}

		return map[string]interface{}{
			"total_size":    totalSize,
			"total_size_mb": float64(totalSize) / (1024 * 1024),
		}, nil

	case "sqlserver":
		query := `
			SELECT 
				SUM(reserved_page_count) * 8192 as total_size,
				SUM(data_page_count) * 8192 as data_size,
				(SUM(reserved_page_count) - SUM(data_page_count)) * 8192 as index_size
			FROM sys.dm_db_partition_stats 
			WHERE object_id = OBJECT_ID(?)
		`

		var totalSize, dataSize, indexSize int64
		err := db.QueryRow(query, tableName).Scan(&totalSize, &dataSize, &indexSize)
		if err != nil {
			return nil, err
		}

		return map[string]interface{}{
			"data_size":     dataSize,
			"index_size":    indexSize,
			"total_size":    totalSize,
			"data_size_mb":  float64(dataSize) / (1024 * 1024),
			"index_size_mb": float64(indexSize) / (1024 * 1024),
			"total_size_mb": float64(totalSize) / (1024 * 1024),
		}, nil

	case "sqlite":
		// SQLite不直接支持获取表大小，返回0
		return map[string]interface{}{
			"data_size":     0,
			"index_size":    0,
			"total_size":    0,
			"data_size_mb":  0,
			"index_size_mb": 0,
			"total_size_mb": 0,
		}, nil

	default:
		return nil, fmt.Errorf("unsupported database type for table size: %s", dbType)
	}
}

// GetTableDetails 获取表详细信息
func (h *TableHandler) GetTableDetails(c *gin.Context) {
	tableName := c.Param("name")
	dbType := c.DefaultQuery("db_type", "mysql")

	// 验证表名
	if tableName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "表名不能为空",
		})
		return
	}

	// 获取数据库连接
	db, err := conf.GetDatabaseConnection(h.cfg, dbType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "数据库连接失败",
			"error": err.Error(),
		})
		return
	}
	defer db.Close()

	// 1. 获取表结构信息
	columns, err := h.getTableColumns(db, dbType, tableName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "获取表结构失败",
			"error": err.Error(),
		})
		return
	}

	// 2. 获取表注释
	comment := h.getTableComment(db, dbType, tableName)

	// 3. 获取表行数
	rowCount, err := h.getTableRowCount(db, tableName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "获取表行数失败",
			"error": err.Error(),
		})
		return
	}

	// 4. 获取索引信息
	indexes, err := h.getTableIndexes(db, dbType, tableName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "获取索引信息失败",
			"error": err.Error(),
		})
		return
	}

	// 5. 获取外键信息
	foreignKeys, err := h.getTableForeignKeys(db, dbType, tableName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "获取外键信息失败",
			"error": err.Error(),
		})
		return
	}

	// 6. 获取建表语句
	createTableSQL, err := h.getCreateTableSQL(db, dbType, tableName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "获取建表语句失败",
			"error": err.Error(),
		})
		return
	}

	// 7. 获取表大小（数据大小 + 索引大小）
	tableSize, err := h.getTableSize(db, dbType, tableName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "获取表大小失败",
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "获取成功",
		"data": gin.H{
			"table_name":        tableName,
			"comment":           comment,
			"row_count":         rowCount,
			"columns":           columns,
			"indexes":           indexes,
			"foreign_keys":      foreignKeys,
			"create_table_sql":  createTableSQL,
			"table_size":        tableSize,
			"column_count":      len(columns),
			"index_count":       len(indexes),
			"foreign_key_count": len(foreignKeys),
		},
	})
}

func (h *TableHandler) getTableFields(db *sql.DB, dbType, tableName string) ([]models.TableField, error) {
	var fields []models.TableField

	switch dbType {
	case "mysql":
		fieldsQuery := `
			SELECT 
				column_name,
				column_comment,
				data_type 
			FROM information_schema.columns 
			WHERE table_schema = ? AND table_name = ?
			ORDER BY ordinal_position 
		`

		rows, err := db.Query(fieldsQuery, h.cfg.Database.MySQL.Database, tableName)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var name, label, dataType string
			if err := rows.Scan(&name, &label, &dataType); err != nil {
				continue
			}

			if label == "" {
				label = name
			}

			fields = append(fields, models.TableField{
				Name:  name,
				Label: label,
				Type:  dataType,
			})
		}

	case "postgres":
		fieldsQuery := `
			SELECT 
				column_name,
				column_comment,
				data_type 
			FROM information_schema.columns 
			WHERE table_schema = 'public' AND table_name = $1
			ORDER BY ordinal_position 
		`

		rows, err := db.Query(fieldsQuery, tableName)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var name, label, dataType string
			if err := rows.Scan(&name, &label, &dataType); err != nil {
				continue
			}

			if label == "" {
				label = name
			}

			fields = append(fields, models.TableField{
				Name:  name,
				Label: label,
				Type:  dataType,
			})
		}

	case "oracle":
		fieldsQuery := `
			SELECT 
				column_name,
				comments,
				data_type 
			FROM user_tab_columns 
			LEFT JOIN user_col_comments ON user_tab_columns.table_name = user_col_comments.table_name AND user_tab_columns.column_name = user_col_comments.column_name
			WHERE user_tab_columns.table_name = UPPER(?)
			ORDER BY column_id
		`

		rows, err := db.Query(fieldsQuery, tableName)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var name, label, dataType string
			if err := rows.Scan(&name, &label, &dataType); err != nil {
				continue
			}

			if label == "" {
				label = name
			}

			fields = append(fields, models.TableField{
				Name:  name,
				Label: label,
				Type:  dataType,
			})
		}

	case "sqlserver":
		fieldsQuery := `
			SELECT 
				c.name AS column_name,
				CONVERT(NVARCHAR(MAX), ep.value) AS column_comment,
				t.name AS data_type 
			FROM sys.columns c 
			JOIN sys.types t ON c.system_type_id = t.system_type_id 
			LEFT JOIN sys.extended_properties ep ON c.object_id = ep.major_id AND c.column_id = ep.minor_id AND ep.name = 'MS_Description' 
			WHERE c.object_id = OBJECT_ID(?) 
			ORDER BY c.column_id
		`

		rows, err := db.Query(fieldsQuery, tableName)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var name, label, dataType string
			if err := rows.Scan(&name, &label, &dataType); err != nil {
				continue
			}

			if label == "" {
				label = name
			}

			fields = append(fields, models.TableField{
				Name:  name,
				Label: label,
				Type:  dataType,
			})
		}

	case "sqlite":
		fieldsQuery := fmt.Sprintf("PRAGMA table_info('%s')", tableName)
		rows, err := db.Query(fieldsQuery)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var cid int
			var name, dataType string
			var defaultValue *string
			var notNull int
			var pk int
			if err := rows.Scan(&cid, &name, &dataType, &notNull, &defaultValue, &pk); err != nil {
				continue
			}
			fields = append(fields, models.TableField{
				Name:  name,
				Label: name,
				Type:  dataType,
			})
		}
	}

	return fields, nil
}

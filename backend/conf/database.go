package conf

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql" // MySQL
	_ "github.com/lib/pq"              // PostgreSQL
	_ "github.com/sijms/go-ora/v2"     // Oracle
	_ "modernc.org/sqlite"             // SQLite
	"strings"
	"time"
)

func GetMySQLDSN(cfg *Config) string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.Database.MySQL.Username, cfg.Database.MySQL.Password, cfg.Database.MySQL.Host, cfg.Database.MySQL.Port, cfg.Database.MySQL.Database)
}

func GetPostgresDSN(cfg *Config) string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Postgres.Host, cfg.Database.Postgres.Port, cfg.Database.Postgres.Username,
		cfg.Database.Postgres.Password, cfg.Database.Postgres.Database, cfg.Database.Postgres.SSLMode)
}

func GetOracleDSN(cfg *Config) string {
	return fmt.Sprintf("%s/%s@%s:%s/%s",
		cfg.Database.Oracle.Username, cfg.Database.Oracle.Password,
		cfg.Database.Oracle.Host, cfg.Database.Oracle.Port, cfg.Database.Oracle.ServiceName)
}

func GetSQLiteDSN(cfg *Config) string {
	return cfg.Database.SQLite.Path
}

func GetDatabaseConnection(cfg *Config, dbType string) (*sql.DB, error) {
	dbType = strings.ToLower(dbType)
	switch dbType {
	case "mysql":
		dsn := GetMySQLDSN(cfg)
		db, err := sql.Open("mysql", dsn)
		if err != nil {
			return nil, err
		}
		// 设置连接池参数
		db.SetMaxOpenConns(cfg.Database.MySQL.MaxOpenConns)
		db.SetMaxIdleConns(cfg.Database.MySQL.MaxIdleConns)
		db.SetConnMaxLifetime(time.Duration(cfg.Database.MySQL.ConnMaxLifetime) * time.Second)
		return db, nil
	case "postgres", "postgresql":
		dsn := GetPostgresDSN(cfg)
		db, err := sql.Open("postgres", dsn)
		if err != nil {
			return nil, err
		}
		// 设置连接池参数
		db.SetMaxOpenConns(cfg.Database.Postgres.MaxOpenConns)
		db.SetMaxIdleConns(cfg.Database.Postgres.MaxIdleConns)
		db.SetConnMaxLifetime(time.Duration(cfg.Database.Postgres.ConnMaxLifetime) * time.Second)
		return db, nil
	case "oracle":
		dsn := GetOracleDSN(cfg)
		db, err := sql.Open("ora", dsn)
		if err != nil {
			return nil, err
		}
		// 设置连接池参数
		db.SetMaxOpenConns(cfg.Database.Oracle.MaxOpenConns)
		db.SetMaxIdleConns(cfg.Database.Oracle.MaxIdleConns)
		db.SetConnMaxLifetime(time.Duration(cfg.Database.Oracle.ConnMaxLifetime) * time.Second)
		return db, nil

	case "sqlite":
		dsn := GetSQLiteDSN(cfg)
		db, err := sql.Open("sqlite", dsn)
		if err != nil {
			return nil, err
		}
		// 设置连接池参数
		db.SetMaxOpenConns(cfg.Database.SQLite.MaxOpenConns)
		db.SetMaxIdleConns(cfg.Database.SQLite.MaxIdleConns)
		db.SetConnMaxLifetime(time.Duration(cfg.Database.SQLite.ConnMaxLifetime) * time.Second)
		return db, nil
	default:
		return nil, fmt.Errorf("unsupported database type: %s", dbType)
	}
}

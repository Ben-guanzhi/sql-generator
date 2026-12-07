package conf

import (
	"fmt"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
	"os"
	"sync"
)

var (
	config     *Config
	configOnce sync.Once
	configPath = "./conf/config.yaml"
)

type Config struct {
	Server   ServerConfig   `yaml:"server" mapstructure:"server"`
	JWT      JWTConfig      `yaml:"jwt" mapstructure:"jwt"`
	Database DatabaseConf   `yaml:"database" mapstructure:"database"`
	Security SecurityConfig `yaml:"security" mapstructure:"security"`
	Logging  LoggingConfig  `yaml:"logging" mapstructure:"logging"`
	Crypto   CryptoConfig   `yaml:"crypto" mapstructure:"crypto"`
}

type ServerConfig struct {
	Port       string `yaml:"port" mapstructure:"port"`
	Mode       string `yaml:"mode" mapstructure:"mode"`
	EnableCORS bool   `yaml:"enable_cors" mapstructure:"enable_cors"`
	RateLimit  int    `yaml:"rate_limit" mapstructure:"rate_limit"`
	Timeout    int    `yaml:"timeout_seconds" mapstructure:"timeout_seconds"`
}

type JWTConfig struct {
	Secret      string `yaml:"secret" mapstructure:"secret"`
	ExpireHours int    `yaml:"expire_hours" mapstructure:"expire_hours"`
	Issuer      string `yaml:"issuer" mapstructure:"issuer"`
}

type DatabaseConf struct {
	SQLite    SQLiteConfig    `yaml:"sqlite" mapstructure:"sqlite"`
	MySQL     MySQLConfig     `yaml:"mysql" mapstructure:"mysql"`
	Oracle    OracleConfig    `yaml:"oracle" mapstructure:"oracle"`
	Postgres  PostgresConfig  `yaml:"postgres" mapstructure:"postgres"`
	SQLServer SQLServerConfig `yaml:"sqlserver" mapstructure:"sqlserver"`
}

type SQLiteConfig struct {
	Path            string `yaml:"path" mapstructure:"path"`
	MaxOpenConns    int    `yaml:"max_open_conns" mapstructure:"max_open_conns"`
	MaxIdleConns    int    `yaml:"max_idle_conns" mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime" mapstructure:"conn_max_lifetime"`
}

type MySQLConfig struct {
	Host            string `yaml:"host" mapstructure:"host"`
	Port            string `yaml:"port" mapstructure:"port"`
	Username        string `yaml:"username" mapstructure:"username"`
	Password        string `yaml:"password" mapstructure:"password"`
	Database        string `yaml:"database" mapstructure:"database"`
	Charset         string `yaml:"charset" mapstructure:"charset"`
	ParseTime       bool   `yaml:"parse_time" mapstructure:"parse_time"`
	Loc             string `yaml:"loc" mapstructure:"loc"`
	MaxOpenConns    int    `yaml:"max_open_conns" mapstructure:"max_open_conns"`
	MaxIdleConns    int    `yaml:"max_idle_conns" mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime" mapstructure:"conn_max_lifetime"`
}

type OracleConfig struct {
	Host            string `yaml:"host" mapstructure:"host"`
	Port            string `yaml:"port" mapstructure:"port"`
	Username        string `yaml:"username" mapstructure:"username"`
	Password        string `yaml:"password" mapstructure:"password"`
	ServiceName     string `yaml:"service_name" mapstructure:"service_name"`
	MaxOpenConns    int    `yaml:"max_open_conns" mapstructure:"max_open_conns"`
	MaxIdleConns    int    `yaml:"max_idle_conns" mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime" mapstructure:"conn_max_lifetime"`
}

type PostgresConfig struct {
	Host            string `yaml:"host" mapstructure:"host"`
	Port            string `yaml:"port" mapstructure:"port"`
	Username        string `yaml:"username" mapstructure:"username"`
	Password        string `yaml:"password" mapstructure:"password"`
	Database        string `yaml:"database" mapstructure:"database"`
	SSLMode         string `yaml:"ssl_mode" mapstructure:"ssl_mode"`
	MaxOpenConns    int    `yaml:"max_open_conns" mapstructure:"max_open_conns"`
	MaxIdleConns    int    `yaml:"max_idle_conns" mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime" mapstructure:"conn_max_lifetime"`
}

type SQLServerConfig struct {
	Host            string `yaml:"host" mapstructure:"host"`
	Port            string `yaml:"port" mapstructure:"port"`
	Username        string `yaml:"username" mapstructure:"username"`
	Password        string `yaml:"password" mapstructure:"password"`
	Database        string `yaml:"database" mapstructure:"database"`
	MaxOpenConns    int    `yaml:"max_open_conns" mapstructure:"max_open_conns"`
	MaxIdleConns    int    `yaml:"max_idle_conns" mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime" mapstructure:"conn_max_lifetime"`
}

type SecurityConfig struct {
	AESKey               string   `yaml:"aes_key" mapstructure:"aes_key"`
	AESIV                string   `yaml:"aes_iv" mapstructure:"aes_iv"`
	SQLInjectionCheck    bool     `yaml:"sql_injection_check" mapstructure:"sql_injection_check"`
	AllowedSQLOperations []string `yaml:"allowed_sql_operations" mapstructure:"allowed_sql_operations"`
	MaxQueryRows         int      `yaml:"max_query_rows" mapstructure:"max_query_rows"`
	AllowDropTable       bool     `yaml:"allow_drop_table" mapstructure:"allow_drop_table"`
	AllowDelete          bool     `yaml:"allow_delete" mapstructure:"allow_delete"`
}

type LoggingConfig struct {
	Level      string `yaml:"level" mapstructure:"level"`
	Format     string `yaml:"format" mapstructure:"format"`
	Output     string `yaml:"output" mapstructure:"output"`
	MaxSizeMB  int    `yaml:"max_size_mb" mapstructure:"max_size_mb"`
	MaxBackups int    `yaml:"max_backups" mapstructure:"max_backups"`
	MaxAgeDays int    `yaml:"max_age_days" mapstructure:"max_age_days"`
}

type CryptoConfig struct {
	BcryptCost  int `yaml:"bcrypt_cost" mapstructure:"bcrypt_cost"`
	TokenLength int `yaml:"token_length" mapstructure:"token_length"`
}

func Load() (*Config, error) {
	var err error
	configOnce.Do(func() {
		config, err = loadConfig()
	})
	return config, err
}

func loadConfig() (*Config, error) {
	// 检查配置文件是否存在
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		// 创建默认配置
		if err := createDefaultConfig(); err != nil {
			return nil, fmt.Errorf("failed to create default config: %w", err)
		}
	}

	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	// 设置默认值
	setDefaults()

	// 读取环境变量
	viper.AutomaticEnv()
	viper.SetEnvPrefix("SQL_GEN")

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}

func setDefaults() {
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("server.mode", "debug")
	viper.SetDefault("server.enable_cors", true)
	viper.SetDefault("server.rate_limit", 100)
	viper.SetDefault("server.timeout_seconds", 30)

	viper.SetDefault("jwt.secret", "your_secure_jwt_secret_key")
	viper.SetDefault("jwt.expire_hours", 24)
	viper.SetDefault("jwt.issuer", "sql-generator")

	viper.SetDefault("database.sqlite.path", "./data/users.db")
	viper.SetDefault("database.sqlite.max_open_conns", 10)
	viper.SetDefault("database.sqlite.max_idle_conns", 5)
	viper.SetDefault("database.sqlite.conn_max_lifetime", 3600)

	viper.SetDefault("database.mysql.host", "localhost")
	viper.SetDefault("database.mysql.port", "3306")
	viper.SetDefault("database.mysql.charset", "utf8mb4")
	viper.SetDefault("database.mysql.parse_time", true)
	viper.SetDefault("database.mysql.loc", "Local")
	viper.SetDefault("database.mysql.max_open_conns", 20)
	viper.SetDefault("database.mysql.max_idle_conns", 10)
	viper.SetDefault("database.mysql.conn_max_lifetime", 3600)

	viper.SetDefault("database.oracle.host", "localhost")
	viper.SetDefault("database.oracle.port", "1521")
	viper.SetDefault("database.oracle.service_name", "XE")
	viper.SetDefault("database.oracle.max_open_conns", 20)
	viper.SetDefault("database.oracle.max_idle_conns", 10)
	viper.SetDefault("database.oracle.conn_max_lifetime", 3600)

	viper.SetDefault("database.postgres.host", "localhost")
	viper.SetDefault("database.postgres.port", "5432")
	viper.SetDefault("database.postgres.database", "postgres")
	viper.SetDefault("database.postgres.ssl_mode", "disable")
	viper.SetDefault("database.postgres.max_open_conns", 20)
	viper.SetDefault("database.postgres.max_idle_conns", 10)
	viper.SetDefault("database.postgres.conn_max_lifetime", 3600)

	viper.SetDefault("database.sqlserver.host", "localhost")
	viper.SetDefault("database.sqlserver.port", "1433")
	viper.SetDefault("database.sqlserver.database", "master")
	viper.SetDefault("database.sqlserver.max_open_conns", 20)
	viper.SetDefault("database.sqlserver.max_idle_conns", 10)
	viper.SetDefault("database.sqlserver.conn_max_lifetime", 3600)

	viper.SetDefault("security.sql_injection_check", true)
	viper.SetDefault("security.allowed_sql_operations", []string{"SELECT", "SHOW", "DESCRIBE", "EXPLAIN"})
	viper.SetDefault("security.max_query_rows", 1000)
	viper.SetDefault("security.allow_drop_table", false)
	viper.SetDefault("security.allow_delete", false)

	viper.SetDefault("logging.level", "info")
	viper.SetDefault("logging.format", "json")
	viper.SetDefault("logging.max_size_mb", 100)
	viper.SetDefault("logging.max_backups", 7)
	viper.SetDefault("logging.max_age_days", 30)

	viper.SetDefault("crypto.bcrypt_cost", 12)
	viper.SetDefault("crypto.token_length", 32)
}

func createDefaultConfig() error {
	// 创建目录
	if err := os.MkdirAll("./conf", 0755); err != nil {
		return err
	}

	defaultConfig := &Config{
		Server: ServerConfig{
			Port:       "8080",
			Mode:       "debug",
			EnableCORS: true,
			RateLimit:  100,
			Timeout:    30,
		},
		JWT: JWTConfig{
			Secret:      "your_secure_jwt_secret_key_32_chars",
			ExpireHours: 24,
			Issuer:      "sql-generator",
		},
		Database: DatabaseConf{
			SQLite: SQLiteConfig{
				Path:            "./data/users.db",
				MaxOpenConns:    10,
				MaxIdleConns:    5,
				ConnMaxLifetime: 3600,
			},
			MySQL: MySQLConfig{
				Host:            "localhost",
				Port:            "3306",
				Username:        "root",
				Password:        "",
				Database:        "test",
				Charset:         "utf8mb4",
				ParseTime:       true,
				Loc:             "Local",
				MaxOpenConns:    20,
				MaxIdleConns:    10,
				ConnMaxLifetime: 3600,
			},
			Oracle: OracleConfig{
				Host:            "localhost",
				Port:            "1521",
				Username:        "system",
				Password:        "oracle",
				ServiceName:     "XE",
				MaxOpenConns:    20,
				MaxIdleConns:    10,
				ConnMaxLifetime: 3600,
			},
			Postgres: PostgresConfig{
				Host:            "localhost",
				Port:            "5432",
				Username:        "postgres",
				Password:        "postgres",
				Database:        "postgres",
				SSLMode:         "disable",
				MaxOpenConns:    20,
				MaxIdleConns:    10,
				ConnMaxLifetime: 3600,
			},
			SQLServer: SQLServerConfig{
				Host:            "localhost",
				Port:            "1433",
				Username:        "sa",
				Password:        "YourStrong!Passw0rd",
				Database:        "master",
				MaxOpenConns:    20,
				MaxIdleConns:    10,
				ConnMaxLifetime: 3600,
			},
		},
		Security: SecurityConfig{
			AESKey:               "your_32_byte_aes_key_here",
			AESIV:                "your_16_byte_iv_here",
			SQLInjectionCheck:    true,
			AllowedSQLOperations: []string{"SELECT", "SHOW", "DESCRIBE", "EXPLAIN"},
			MaxQueryRows:         1000,
			AllowDropTable:       false,
			AllowDelete:          false,
		},
		Logging: LoggingConfig{
			Level:      "info",
			Format:     "json",
			Output:     "./logs/app.log",
			MaxSizeMB:  100,
			MaxBackups: 7,
			MaxAgeDays: 30,
		},
		Crypto: CryptoConfig{
			BcryptCost:  12,
			TokenLength: 32,
		},
	}

	data, err := yaml.Marshal(defaultConfig)
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0644)
}

func Get() *Config {
	return config
}

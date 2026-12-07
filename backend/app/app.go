package app

import (
	"database/sql"
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
	"os"
	"sql-generator/conf"
	"sql-generator/handlers"
	"sql-generator/middleware"
	"sql-generator/utils"
	"time"
)

func Start() {
	// 1. 加载配置
	cfg, err := conf.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. 设置Gin模式
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 3. 初始化日志系统
	if err := middleware.InitLogger(cfg); err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}

	// 4. 初始化SQLite数据库
	sqliteDB, err := initSQLite(cfg)
	if err != nil {
		middleware.GetLogger().Errorf("Failed to initialize SQLite: %v", err)
		os.Exit(1)
	}
	defer sqliteDB.Close()

	// 5. 创建管理员用户（如果不存在）
	if err := createAdminUser(sqliteDB, cfg); err != nil {
		middleware.GetLogger().Warnf("Failed to create admin user: %v", err)
	}

	// 6. 创建Gin引擎
	router := gin.New()

	// 7. 注册中间件
	// 恢复中间件
	router.Use(gin.Recovery())

	// 请求日志中间件
	router.Use(middleware.RequestLogger())
	router.Use(middleware.SQLQueryLogger())
	router.Use(middleware.ErrorLogger())

	// 安全中间件
	router.Use(middleware.SecurityHeaders())
	router.Use(middleware.RateLimiter(cfg))
	router.Use(middleware.TimeoutMiddleware(cfg))
	router.Use(middleware.SQLInjectionCheck(cfg))
	router.Use(middleware.RequestSizeLimit(10 * 1024 * 1024)) // 10MB限制

	// CORS中间件
	if cfg.Server.EnableCORS {
		router.Use(middleware.CORSMiddleware())
	}

	// 8. 初始化处理器
	authHandler := handlers.NewAuthHandler(cfg, sqliteDB)
	tableHandler := handlers.NewTableHandler(cfg)
	sqlHandler := handlers.NewSQLHandler(cfg)

	// 9. 健康检查路由
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":    "healthy",
			"timestamp": time.Now().Unix(),
			"version":   "1.0.0",
		})
	})

	// 10. 公开路由
	public := router.Group("/api")
	{
		public.POST("/login", authHandler.Login)
		public.POST("/register", authHandler.Register)
		public.GET("/config/security", authHandler.GetSecurityConfig)
	}

	// 11. 需要认证的路由
	protected := router.Group("/api")
	protected.Use(middleware.JWTAuthMiddleware(cfg))
	{
		protected.GET("/tables", tableHandler.GetTables)
		protected.GET("/tables/:name", tableHandler.GetTableDetails)
		protected.POST("/sql/validate", sqlHandler.ValidateSQL)
		protected.POST("/sql/execute", sqlHandler.ExecuteSQL)
		protected.GET("/sql/history", sqlHandler.GetQueryHistory)
		protected.GET("/user/profile", authHandler.GetProfile)
		protected.PUT("/user/password", authHandler.ChangePassword)
	}

	// 12. 管理路由
	admin := router.Group("/api/admin")
	admin.Use(authHandler.AdminAuthMiddleware(cfg))
	{
		admin.GET("/users", authHandler.GetAllUsers)
		admin.POST("/users", authHandler.CreateUser)
		admin.DELETE("/users/:id", authHandler.DeleteUser)
		admin.GET("/logs", authHandler.GetLogs)
		admin.GET("/metrics", authHandler.GetMetrics)
	}

	// 13. 启动服务
	serverAddr := fmt.Sprintf(":%s", cfg.Server.Port)
	middleware.GetLogger().Infof("Server starting on http://localhost%s", serverAddr)
	middleware.GetLogger().Infof("Server mode: %s", cfg.Server.Mode)
	middleware.GetLogger().Infof("Database: %s@%s:%s",
		cfg.Database.MySQL.Database,
		cfg.Database.MySQL.Host,
		cfg.Database.MySQL.Port,
	)

	if err := router.Run(serverAddr); err != nil {
		middleware.GetLogger().Fatalf("Failed to start server: %v", err)
	}
}
func initSQLite(cfg *conf.Config) (*sql.DB, error) {
	// 创建数据目录
	if err := os.MkdirAll("./data", 0755); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite", cfg.Database.SQLite.Path)
	if err != nil {
		return nil, err
	}

	// 设置连接池
	db.SetMaxOpenConns(cfg.Database.SQLite.MaxOpenConns)
	db.SetMaxIdleConns(cfg.Database.SQLite.MaxIdleConns)
	db.SetConnMaxLifetime(time.Duration(cfg.Database.SQLite.ConnMaxLifetime) * time.Second)

	// 创建用户表
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		email TEXT,
		role TEXT DEFAULT 'user',
		status TEXT DEFAULT 'active',
		last_login DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP 
	);
	
	CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
	CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);
	`

	_, err = db.Exec(createTableSQL)
	return db, err
}

func createAdminUser(db *sql.DB, cfg *conf.Config) error {
	// 检查是否已存在管理员
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'admin'").Scan(&count)
	if err != nil {
		return err
	}

	if count == 0 {
		// 创建默认管理员
		hashedPassword, err := utils.HashPassword("admin123", cfg.Crypto.BcryptCost)
		if err != nil {
			return err
		}

		_, err = db.Exec(`
			INSERT INTO users (username, password, email, role) 
			VALUES (?, ?, ?, ?)
		`, "admin", hashedPassword, "admin@example.com", "admin")

		return err
	}

	return nil
}

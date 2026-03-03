package main

import (
	"log"

	"jwt-auth-demo/internal/config"
	"jwt-auth-demo/internal/handlers"
	"jwt-auth-demo/internal/middleware"
	"jwt-auth-demo/internal/models"
	"jwt-auth-demo/internal/repository"
	"jwt-auth-demo/pkg/auth"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化数据库
	db, err := gorm.Open(sqlite.Open(cfg.Database.DSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 自动迁移
	if err := db.AutoMigrate(&models.User{}, &models.Role{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// 初始化角色
	roleRepo := repository.NewRoleRepository(db)
	if err := roleRepo.InitRoles(); err != nil {
		log.Fatalf("Failed to initialize roles: %v", err)
	}

	// 初始化仓库
	userRepo := repository.NewUserRepository(db)

	// 初始化 JWT 服务
	jwtService := auth.NewJWTService(
		cfg.JWT.SecretKey,
		cfg.JWT.AccessTokenExpiry,
		cfg.JWT.RefreshTokenExpiry,
	)

	// 初始化处理器
	authHandler := handlers.NewAuthHandler(userRepo, roleRepo, jwtService)
	protectedHandler := handlers.NewProtectedHandler(userRepo, roleRepo)

	// 设置 Gin
	r := gin.Default()

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// 公开路由
	api := r.Group("/api")
	{
		// 认证相关
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
		}

		// 受保护路由
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware(jwtService))
		{
			// 用户相关（需要登录）
			protected.GET("/profile", protectedHandler.GetProfile)
			protected.GET("/resource", protectedHandler.UserResource)

			// 管理员相关（需要 admin 角色）
			admin := protected.Group("/admin")
			admin.Use(middleware.RoleMiddleware(models.RoleAdmin))
			{
				admin.GET("/dashboard", protectedHandler.AdminDashboard)
				admin.GET("/users", protectedHandler.GetAllUsers)
			}
		}
	}

	// 启动服务器
	log.Printf("Server starting on port %s...", cfg.Server.Port)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

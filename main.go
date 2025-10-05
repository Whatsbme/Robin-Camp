package main

import (
	"log"
	"movie-rating-api/internal/config"
	"movie-rating-api/internal/database"
	"movie-rating-api/internal/handlers"
	"movie-rating-api/internal/middleware"
	"movie-rating-api/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 初始化数据库
	db, err := database.Init(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// 运行数据库迁移
	if err := database.Migrate(db); err != nil {
		log.Fatalf("Failed to run database migrations: %v", err)
	}

	// 初始化服务
	boxOfficeService := services.NewBoxOfficeService(cfg.BoxOfficeURL, cfg.BoxOfficeAPIKey)
	movieService := services.NewMovieService(db, boxOfficeService)
	ratingService := services.NewRatingService(db)

	// 初始化处理器
	movieHandler := handlers.NewMovieHandler(movieService)
	ratingHandler := handlers.NewRatingHandler(ratingService)

	// 设置Gin模式
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建路由
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// 健康检查端点
	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API路由组
	api := router.Group("/")
	{
		// 电影相关路由
		movies := api.Group("/movies")
		{
			movies.GET("", movieHandler.ListMovies)
			movies.POST("", middleware.RequireAuth(cfg.AuthToken), movieHandler.CreateMovie)
			movies.GET("/:title/rating", ratingHandler.GetRatingAggregate)
			movies.POST("/:title/ratings", middleware.RequireRaterID(), ratingHandler.SubmitRating)
		}
	}

	// 启动服务器
	log.Printf("Starting server on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

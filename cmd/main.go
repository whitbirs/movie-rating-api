package main

import (
	"log"
	"movie-rating-api/database"
	"movie-rating-api/handlers"
	"movie-rating-api/middleware"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	if err := database.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.CloseDB()

	if err := runMigrations(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	r.GET("/healthz", handlers.HealthCheck)

	movies := r.Group("/movies")
	{
		// GET /movies - 列表和搜索（公开）
		movies.GET("", handlers.ListMovies)

		// POST /movies - 创建电影（需要 Bearer Token）
		movies.POST("", middleware.BearerAuth(), handlers.CreateMovie)

		// 评分相关路由
		ratings := movies.Group("/:title/ratings")
		{
			// POST /movies/:title/ratings - 提交评分（需要 X-Rater-Id）
			ratings.POST("", middleware.RaterIDAuth(), handlers.SubmitRating)
		}

		// GET /movies/:title/rating - 获取评分聚合（公开）
		movies.GET("/:title/rating", handlers.GetRatingAggregate)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on :%s", port)
	if err := r.Run("0.0.0.0:" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// runMigrations 运行数据库迁移
func runMigrations() error {
	migrationSQL, err := os.ReadFile("migrations/001_initial_schema.sql")
	if err != nil {
		return err
	}

	_, err = database.DB.Exec(string(migrationSQL))
	return err
}

package main

import (
	"log"

	"cbw-airdrop/backend/config"
	"cbw-airdrop/backend/database"
	"cbw-airdrop/backend/handlers"
	"cbw-airdrop/backend/middleware"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 加载 .env（项目根或 backend 目录），未找到不报错
	_ = godotenv.Load("../.env", ".env")

	cfg := config.Load()
	db, err := database.Init(cfg)
	if err != nil {
		log.Fatal(err)
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	h := handlers.New(db, cfg)
	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Set("jwt_secret", cfg.JWTSecret)
		c.Next()
	})

	// 公开接口：前台
	r.GET("/api/campaigns", h.ListCampaigns)
	r.GET("/api/campaigns/:id", h.GetCampaign)
	r.GET("/api/campaigns/:id/eligibility/:address", h.CheckEligibility)
	r.POST("/api/claim", h.Claim)
	r.POST("/api/claim/report-tx", h.ReportTx)
	r.GET("/api/claims/:address", h.MyClaims)
	r.GET("/api/stats", h.Stats)
	r.GET("/api/info", func(c *gin.Context) {
		c.JSON(200, gin.H{"token_name": cfg.TokenName, "token_symbol": cfg.TokenSymbol})
	})

	// 管理端：需要登录
	admin := r.Group("/api/admin")
	admin.Use(middleware.AdminAuth(cfg.JWTSecret))
	{
		admin.POST("/campaigns", h.CreateCampaign)
		admin.PUT("/campaigns/:id", h.UpdateCampaign)
		admin.DELETE("/campaigns/:id", h.DeleteCampaign)
		admin.GET("/campaigns/:id/whitelist", h.GetWhitelist)
		admin.POST("/campaigns/:id/whitelist", h.AddWhitelist)
		admin.POST("/campaigns/:id/whitelist/bulk", h.BulkAddWhitelist)
		admin.DELETE("/campaigns/:id/whitelist/:address", h.RemoveWhitelist)
		admin.GET("/campaigns/:id/claims", h.ListClaims)
	}

	r.POST("/api/admin/login", h.AdminLogin)

	log.Println("CBW Airdrop API listening on :" + cfg.Port)
	r.Run(":" + cfg.Port)
}

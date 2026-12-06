package main

import (
	"log"
	"time"
	_ "time/tzdata"

	"go-auth/config"
	"go-auth/controllers"
	"go-auth/middlewares"
	"go-auth/services"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	if config.Env("GIN_MODE", "release") != "release" {
		r.Use(gin.Logger())
	}
	r.SetTrustedProxies([]string{"127.0.0.1", "::1"})
	r.Use(middlewares.CORSMiddleware())

	r.GET("/ping", controllers.Ping)
	r.GET("/push/key", controllers.PushKey)
	r.POST("/push/renew", controllers.PushRenew)
	r.POST("/register", middlewares.RateLimit(5, time.Hour), controllers.Register)
	r.POST("/login", middlewares.RateLimit(10, 5*time.Minute), controllers.Login)
	r.POST("/forgot-password", middlewares.RateLimit(3, 15*time.Minute), controllers.ForgotPassword)
	r.POST("/reset-password", middlewares.RateLimit(10, 15*time.Minute), controllers.ResetPassword)

	auth := r.Group("/")
	auth.Use(middlewares.AuthMiddleware())
	{
		auth.GET("/me", controllers.Me)
		auth.PATCH("/me", controllers.UpdateMe)
		auth.POST("/me/password", middlewares.RateLimit(10, 15*time.Minute), controllers.ChangePassword)
		auth.DELETE("/me", middlewares.RateLimit(5, 15*time.Minute), controllers.DeleteMe)

		auth.GET("/transactions", controllers.GetTransactions)
		auth.POST("/transactions", controllers.CreateTransaction)
		auth.POST("/transactions/bulk", controllers.BulkTransactions)
		auth.PUT("/transactions/:id", controllers.UpdateTransaction)
		auth.DELETE("/transactions/:id", controllers.DeleteTransaction)
		auth.POST("/transfers", controllers.CreateTransfer)
		auth.GET("/summary", controllers.GetSummary)
		auth.GET("/insights", controllers.GetInsights)

		auth.GET("/wallets", controllers.ListWallets)
		auth.POST("/wallets", controllers.CreateWallet)
		auth.POST("/wallets/bootstrap", controllers.BootstrapWallets)
		auth.PUT("/wallets/:id", controllers.UpdateWallet)
		auth.DELETE("/wallets/:id", controllers.DeleteWallet)

		auth.GET("/budgets", controllers.ListBudgets)
		auth.POST("/budgets", controllers.SaveBudget)
		auth.DELETE("/budgets/:id", controllers.DeleteBudget)

		auth.GET("/recurring", controllers.ListRecurring)
		auth.POST("/recurring", controllers.CreateRecurring)
		auth.PUT("/recurring/:id", controllers.UpdateRecurring)
		auth.DELETE("/recurring/:id", controllers.DeleteRecurring)
		auth.POST("/recurring/:id/pay", controllers.PayRecurring)

		auth.GET("/goals", controllers.ListGoals)
		auth.POST("/goals", controllers.CreateGoal)
		auth.PUT("/goals/:id", controllers.UpdateGoal)
		auth.DELETE("/goals/:id", controllers.DeleteGoal)
		auth.POST("/goals/:id/deposit", controllers.DepositGoal)

		auth.GET("/notifications", controllers.ListNotifications)
		auth.POST("/notifications/read", controllers.ReadNotifications)
		auth.POST("/push/subscribe", controllers.PushSubscribe)
		auth.POST("/push/unsubscribe", controllers.PushUnsubscribe)
		auth.POST("/push/test", controllers.PushTest)
	}
	return r
}

func main() {
	config.LoadEnv(".env")
	if tz := config.Env("TZ", "Asia/Jakarta"); tz != "" {
		if loc, err := time.LoadLocation(tz); err == nil {
			time.Local = loc
		}
	}
	gin.SetMode(config.Env("GIN_MODE", gin.ReleaseMode))
	config.ConnectDatabase(config.DatabaseTarget())
	config.LoadSecrets()
	services.InitVapid()
	services.StartScheduler()

	port := config.Env("PORT", "8080")
	log.Printf("FinTrack API berjalan di http://localhost:%s", port)
	if err := SetupRouter().Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

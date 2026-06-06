package main

import (
	"fmt"
	"go-auth/config"
	"go-auth/controllers"
	"go-auth/middlewares"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDatabase()

	r := gin.Default()

	r.Use(middlewares.CORSMiddleware())

	r.GET("/ping", controllers.Ping)
	r.POST("/register", controllers.Register)
	r.POST("/login", controllers.Login)

	auth := r.Group("/")
	auth.Use(middlewares.AuthMiddleware())
	{
		auth.GET("/dashboard", controllers.Dashboard)
		auth.GET("/transactions", controllers.GetTransactions)
		auth.POST("/transactions", controllers.CreateTransaction)
		auth.DELETE("/transactions/:id", controllers.DeleteTransaction)
		auth.GET("/summary", controllers.GetSummary)
	}

	fmt.Println("Server berhasil dijalankan di http://localhost:8080")
	r.Run(":8080")
}

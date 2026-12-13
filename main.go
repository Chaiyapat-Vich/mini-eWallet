package main

import (
	"fmt"
	"log"
	"os"

	"github.com/Chaiyapat-Vich/mini-eWallet/handler"
	"github.com/Chaiyapat-Vich/mini-eWallet/middleware"
	"github.com/Chaiyapat-Vich/mini-eWallet/model"
	"github.com/Chaiyapat-Vich/mini-eWallet/service"
	"github.com/Chaiyapat-Vich/mini-eWallet/storage"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, reading system environment")
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Bangkok",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
	)

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-change-me"
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect to postgres:", err)
	}

	if err := db.AutoMigrate(&model.User{}, &model.Account{}, &model.Transaction{}); err != nil {
		log.Fatal("failed to migrate database:", err)
	}

	store := storage.NewPostgresStore(db)
	walletService := service.NewWalletService(store)
	authService := service.NewAuthService(store)

	walletHandler := handler.NewWalletHandler(walletService)
	authHandler := handler.NewAuthHandler(authService)

	r := gin.Default()

	r.POST("/auth/register", authHandler.Register)
	r.POST("/auth/login", authHandler.Login)

	protected := r.Group("/")
	protected.Use(middleware.JWTAuth(jwtSecret))
	{
		protected.POST("/accounts", walletHandler.CreateAccount)
		protected.GET("/accounts/:id", walletHandler.GetAccount)
		protected.POST("/deposit", walletHandler.Deposit)
		protected.POST("/withdraw", walletHandler.Withdraw)
		protected.POST("/transfers", walletHandler.Transfer)
		protected.GET("/transactions/:id", walletHandler.GetTransactions)
	}

	if err := r.Run(":8080"); err != nil {
		log.Fatal("failed to start server:", err)
	}
}

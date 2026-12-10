package main

import (
	"fmt"
	"log"
	"os"

	"github.com/Chaiyapat-Vich/mini-eWallet/handler"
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

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect to postgres:", err)
	}

	if err := db.AutoMigrate(&model.Account{}, &model.Transaction{}); err != nil {
		log.Fatal("failed to migrate database:", err)
	}

	store := storage.NewPostgresStore(db)
	walletService := service.NewWalletService(store)
	walletHandler := handler.NewWalletHandler(walletService)

	r := gin.Default()

// ดูบช
	r.GET("/accounts/:id", walletHandler.GetAccount)

// สร้าง
	r.POST("/accounts", walletHandler.CreateAccount)

// โอน
	r.POST("/transfers", walletHandler.Transfer)

// ประวัติ
	r.GET("/transactions/:id", walletHandler.GetTransactions)

// ฝาก
	r.POST("/deposit", walletHandler.Deposit)

// ถอน
	r.POST("/withdraw", walletHandler.Withdraw)

	if err := r.Run(":8080"); err != nil {
		log.Fatal("failed to start server:", err)
	}
}

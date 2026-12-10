package main

import (
	"github.com/Chaiyapat-Vich/mini-eWallet/handler"
	"github.com/Chaiyapat-Vich/mini-eWallet/service"
	"github.com/Chaiyapat-Vich/mini-eWallet/storage" //ตัวไว้บันทึก
	"github.com/gin-gonic/gin"
)

func main() {

	store := storage.NewMemoryStore()
	walletService := service.NewWalletService(store)
	walletHandler := handler.NewWalletHandler(walletService)
	r := gin.Default()

	//ดูบช

	r.GET("/accounts/:id", walletHandler.GetAccount)

	//สร้างบช

	r.POST("/accounts", walletHandler.CreateAccount)

	//โอน

	r.POST("/transfers", walletHandler.Transfer)

	//ประวัติการโอน

	r.GET("/transactions/:id", walletHandler.GetTransactions)

	//ฝากเงิน

	r.POST("/deposit", walletHandler.Deposit)

	//ถอนเงิน

	r.POST("/withdraw", walletHandler.Withdraw)

	r.Run(":8080")
}

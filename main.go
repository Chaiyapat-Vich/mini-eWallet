package main

import (
	"github.com/Chaiyapat-Vich/mini-eWallet/model"   //โครงตัวรับ
	"github.com/Chaiyapat-Vich/mini-eWallet/storage" //ตัวไว้บันทึก

	"github.com/gin-gonic/gin"
	"net/http"
)

func main() {

	store := storage.NewMemoryStore()
	r := gin.Default()

	//ดูบช

	r.GET("/accounts/:id", func(c *gin.Context) {
		id := c.Param("id")
		acc, err := store.GetAccount(id)

		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, acc)
	})

	//สร้างบช

	r.POST("/accounts", func(c *gin.Context) {
		var req model.CreateAccountRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		acc := store.CreateAccount(req.OwnerName, req.InitialBalance)
		c.JSON(http.StatusCreated, acc)
	})

	//โอน

	r.POST("/transfers", func(c *gin.Context) {
		var req model.TransferRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		balance, err := store.Transfer(req.FromID, req.ToID, req.Amount)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Completed Transfer Process", "account_balance": balance})

	})

	//ประวัติการโอน

	r.GET("/transfers/:id", func(c *gin.Context) {
		id := c.Param("id")
		acc, err := store.GetAccount(id)

		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, acc.Transaction)
	})

	//ฝากเงิน

	r.POST("/deposit", func(c *gin.Context) {
		var req model.DepositWithdrawRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		balance, err := store.Deposit(req.AccID, req.Amount, req.Channel)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Completed Deposit Process", "account_balance": balance})

	})

	//ถอนเงิน

	r.POST("/withdraw", func(c *gin.Context) {
		var req model.DepositWithdrawRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		balance, err := store.Withdraw(req.AccID, req.Amount, req.Channel)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Completed withdraw Process", "account_balance": balance})

	})

	r.Run(":8080")
}

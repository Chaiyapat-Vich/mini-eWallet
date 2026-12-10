package handler

import (
	"net/http"

	"github.com/Chaiyapat-Vich/mini-eWallet/model"
	"github.com/Chaiyapat-Vich/mini-eWallet/service"
	"github.com/gin-gonic/gin"
)

type WalletHandler struct {
	svc *service.WalletService
}

func NewWalletHandler(svc *service.WalletService) *WalletHandler {
	return &WalletHandler{
		svc: svc,
	}
}

func (w *WalletHandler) GetAccount(c *gin.Context) {
	id := c.Param("id")
	acc, err := w.svc.GetAccount(id)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, acc)
}

func (w *WalletHandler) CreateAccount(c *gin.Context) {
	var req model.CreateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	acc, err := w.svc.CreateAccount(req.OwnerName, req.InitialBalance)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, acc)
}

func (w *WalletHandler) Transfer(c *gin.Context) {
	var req model.TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	arr, err := w.svc.Transfer(req.FromID, req.ToID, req.Amount)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Completed Transfer Process", "account_balance": arr.Balance})

}

func (w *WalletHandler) GetTransactions(c *gin.Context) {
	id := c.Param("id")
	acc, err := w.svc.GetTransactions(id)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, acc)
}

func (w *WalletHandler) Deposit(c *gin.Context) {
	var req model.DepositWithdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	balance, err := w.svc.Deposit(req.AccID, req.Amount, req.Channel)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Completed Deposit Process", "account_balance": balance})

}

func (w *WalletHandler) Withdraw(c *gin.Context) {
	var req model.DepositWithdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	balance, err := w.svc.Withdraw(req.AccID, req.Amount, req.Channel)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Completed Withdraw Process", "account_balance": balance})

}

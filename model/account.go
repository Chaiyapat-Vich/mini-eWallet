package model

import (
	"time"
)

//------------รวมโครงสร้างข้อมูล

type Account struct {
	ID          string        `json:"id"`
	OwnerName   string        `json:"owner_name"`
	Balance     float64       `json:"balance"`
	Currency    string        `json:"currency"`
	Transaction []Transaction `json:"transaction" gorm:"-"` //ค่อยทำ เชื่อมตาราง
}

type Transaction struct {
	TransactionID string    `json:"transaction_id"`
	FromAccountID string    `json:"from_account_id"`
	ToAccountID   string    `json:"to_account_id"`
	Amount        float64   `json:"amount"`
	Type          string    `json:"type"`
	Channel       string    `json:"channel"`
	CreatedAt     time.Time `json:"created_at"`
}

type CreateAccountRequest struct {
	OwnerName      string  `json:"owner_name" binding:"required"`
	InitialBalance float64 `json:"initial_balance" binding:"gte=0"`
}

type TransferRequest struct {
	FromID string  `json:"from_id" binding:"required"`
	ToID   string  `json:"to_id" binding:"required"`
	Amount float64 `json:"amount" binding:"gte=1"`
}

type DepositWithdrawRequest struct {
	AccID   string  `json:"acc_id" binding:"required"`
	Amount  float64 `json:"amount" binding:"gte=1"`
	Channel string  `json:"channel" binding:"required"`
}

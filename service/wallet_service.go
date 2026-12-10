package service

import (
	"errors"

	"github.com/Chaiyapat-Vich/mini-eWallet/model"
)

type WalletStore interface {
	CreateAccount(ownerName string, initialBalance float64) (*model.Account, error)

	GetAccountByID(id string) (*model.Account, error)

	Transfer(fromID, toID string, amount float64) (float64, error)

	Deposit(accountID string, amount float64, channel string) (float64, error)

	Withdraw(accountID string, amount float64, channel string) (float64, error)

	GetTransactions(accountID string) ([]model.Transaction, error)
}

type WalletService struct {
	store WalletStore
}

func NewWalletService(store WalletStore) *WalletService {
	return &WalletService{
		store: store,
	}
}

func (s *WalletService) GetAccount(id string) (*model.Account, error) {
	return s.store.GetAccountByID(id)
}

func (s *WalletService) CreateAccount(ownerName string, initialBalance float64) (*model.Account, error) {
	if ownerName == "" {
		return nil, errors.New("owner name is required")
	}
	if initialBalance < 0 {
		return nil, errors.New("initial balance cannot be negative")
	}

	return s.store.CreateAccount(ownerName, initialBalance)
}

func (s *WalletService) Transfer(fromID string, toID string, amount float64) (*model.Account, error) {
	if amount <= 0 {
		return nil, errors.New("amount must be greater than 0")
	}
	if fromID == toID {
		return nil, errors.New("accounts are same")
	}

	newBalance, err := s.store.Transfer(fromID, toID, amount)
	if err != nil {
		return nil, err
	}

	acc, err := s.store.GetAccountByID(fromID)
	if err != nil {
		return nil, err
	}
	acc.Balance = newBalance

	return acc, nil
}

func (s *WalletService) GetTransactions(id string) ([]model.Transaction, error) {
	if _, err := s.store.GetAccountByID(id); err != nil {
		return nil, err
	}

	return s.store.GetTransactions(id)
}

func (s *WalletService) Deposit(accID string, amount float64, channel string) (float64, error) {
	if amount <= 0 {
		return 0, errors.New("amount must be greater than 0")
	}

	return s.store.Deposit(accID, amount, channel)
}

func (s *WalletService) Withdraw(accID string, amount float64, channel string) (float64, error) {
	if amount <= 0 {
		return 0, errors.New("amount must be greater than 0")
	}

	return s.store.Withdraw(accID, amount, channel)
}
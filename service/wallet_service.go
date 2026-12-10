package service

import (
	"errors"

	"github.com/Chaiyapat-Vich/mini-eWallet/model"
	"github.com/Chaiyapat-Vich/mini-eWallet/storage"
)

type WalletService struct {
	store *storage.MemoryStore
}

func NewWalletService(store *storage.MemoryStore) *WalletService {
	return &WalletService{
		store: store,
	}
}

func (s *WalletService) GetAccount(id string) (*model.Account, error) {
	acc, err := s.store.GetAccount(id)

	if err != nil {
		return nil, err
	}
	return acc, nil
}

func (s *WalletService) CreateAccount(ownerName string, initialBalance float64) (*model.Account, error) {

	if ownerName == "" {
		return nil, errors.New("owner name is required")
	}
	if initialBalance < 0 {
		return nil, errors.New("initial balance cannot be negative")
	}

	return s.store.CreateAccount(ownerName, initialBalance), nil
}

func (s *WalletService) Transfer(fromID string, toID string, amount float64) (*model.Account, error) {
	if amount <= 0 {
		return nil, errors.New("amount must be greater than 0")
	}

	if fromID == toID {
		return nil, errors.New("accounts are same")
	}

	acc, err := s.GetAccount(fromID)
	if err != nil {
		return nil, err
	}
	if !(acc.Balance >= amount) {
		return nil, errors.New("your money Not enough")
	}

	if _, err := s.store.GetAccount(toID); err != nil {
		return nil, err
	}

	acc, err = s.store.Transfer(fromID, toID, amount)
	if err != nil {
		return nil, err
	}

	return acc, nil

}

func (s *WalletService) GetTransactions(id string) ([]model.Transaction, error) {
	acc, err := s.store.GetAccount(id)
	if err != nil {
		return nil, err
	}

	return acc.Transaction, nil

}

func (s *WalletService) Deposit(accID string, amount float64, channel string) (float64, error) {

	if amount <= 0 {
		return 0, errors.New("amount must be greater than 0")
	}

	acc, err := s.store.Deposit(accID, amount, channel)
	if err != nil {
		return 0, err
	}
	return acc.Balance, nil

}

func (s *WalletService) Withdraw(accID string, amount float64, channel string) (float64, error) {

	if amount <= 0 {
		return 0, errors.New("amount must be greater than 0")
	}

	acc, err := s.store.GetAccount(accID)
	if err != nil {
		return 0, err
	}

	if acc.Balance < amount {
		return 0, errors.New("your money Not enough")
	}

	acc, err = s.store.Withdraw(accID, amount, channel)
	if err != nil {
		return 0, err
	}

	return acc.Balance, nil

}

package storage

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/Chaiyapat-Vich/mini-eWallet/model"
)

type MemoryStore struct {
	mu      sync.Mutex
	account map[string]*model.Account
	seq     int
	txSeq   int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		account: make(map[string]*model.Account),
	}
}

//----------method

// สร้างบช
func (s *MemoryStore) CreateAccount(ownerName string, initialBalance float64) *model.Account {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.seq++
	id := fmt.Sprintf("acc_%d", s.seq)

	acc := &model.Account{
		ID:          id,
		OwnerName:   ownerName,
		Balance:     initialBalance,
		Currency:    "THB",
		Transaction: []model.Transaction{},
	}

	s.account[id] = acc
	return acc
}

//ดูบช

func (s *MemoryStore) GetAccount(id string) (*model.Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	acc, exists := s.account[id]
	if !exists {
		return nil, errors.New("account not found")
	}
	return acc, nil
}

// โอน
func (s *MemoryStore) Transfer(fromID string, toID string, amount float64) (*model.Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	fromAcc, fromExists := s.account[fromID]
	if !fromExists {
		return nil, errors.New("account not found")
	}

	toAcc, toExists := s.account[toID]
	if !toExists {
		return nil, errors.New("account not found")
	}

	fromAcc.Balance -= amount
	toAcc.Balance += amount

	s.txSeq++
	now := time.Now()
	txTransOut := model.Transaction{
		TransactionID: fmt.Sprintf("tx_%d_out", s.txSeq),
		FromAccountID: fromID,
		ToAccountID:   toID,
		Amount:        amount,
		Type:          "TRANSFER_OUT",
		CreatedAt:     now,
	}

	txTransIn := model.Transaction{
		TransactionID: fmt.Sprintf("tx_%d_in", s.txSeq),
		FromAccountID: fromID,
		ToAccountID:   toID,
		Amount:        amount,
		Type:          "TRANSFER_IN",
		CreatedAt:     now,
	}

	fromAcc.Transaction = append(fromAcc.Transaction, txTransOut)
	toAcc.Transaction = append(toAcc.Transaction, txTransIn)

	return fromAcc, nil
}

//ฝาก

func (s *MemoryStore) Deposit(accID string, amount float64, channel string) (*model.Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	acc, exists := s.account[accID]
	if !exists {
		return nil, errors.New("account not found")
	}

	acc.Balance += amount

	s.txSeq++
	now := time.Now()
	txTransIn := model.Transaction{
		TransactionID: fmt.Sprintf("tx_%d_in", s.txSeq),
		FromAccountID: channel,
		ToAccountID:   accID,
		Amount:        amount,
		Type:          fmt.Sprintf("Deposit via %s", channel),
		CreatedAt:     now,
	}

	acc.Transaction = append(acc.Transaction, txTransIn)

	return acc, nil
}

//ถอน

func (s *MemoryStore) Withdraw(accID string, amount float64, channel string) (*model.Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	acc, exists := s.account[accID]
	if !exists {
		return nil, errors.New("account not found")
	}

	acc.Balance -= amount

	s.txSeq++
	now := time.Now()
	txTransOut := model.Transaction{
		TransactionID: fmt.Sprintf("tx_%d_out", s.txSeq),
		FromAccountID: accID,
		ToAccountID:   channel,
		Amount:        amount,
		Type:          fmt.Sprintf("Withdraw via %s", channel),
		CreatedAt:     now,
	}

	acc.Transaction = append(acc.Transaction, txTransOut)

	return acc, nil

}

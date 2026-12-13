package storage

import (
	"errors"
	"fmt"
	"time"

	"github.com/Chaiyapat-Vich/mini-eWallet/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PostgresStore struct {
	db *gorm.DB
}

func NewPostgresStore(db *gorm.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

// --------สร้าง
func (s *PostgresStore) CreateAccount(ownerName string, initialBalance float64) (*model.Account, error) {
	acc := &model.Account{
		ID:        fmt.Sprintf("acc_%d", time.Now().UnixNano()),
		OwnerName: ownerName,
		Balance:   initialBalance,
		Currency:  "THB",
	}

	if err := s.db.Create(acc).Error; err != nil {
		return nil, err
	}

	return acc, nil
}

// --------------ดูบช
func (s *PostgresStore) GetAccountByID(id string) (*model.Account, error) {
	var acc model.Account
	if err := s.db.First(&acc, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("account not found")
		}
		return nil, err
	}
	return &acc, nil
}

// --------------โอน
func (s *PostgresStore) Transfer(fromID, toID string, amount float64) (float64, error) {
	var newFromBalance float64

	err := s.db.Transaction(func(tx *gorm.DB) error {
		var fromAcc, toAcc model.Account

		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&fromAcc, "id = ?", fromID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("account not found")
			}
			return err
		}

		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&toAcc, "id = ?", toID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("account not found")
			}
			return err
		}

		if fromAcc.Balance < amount {
			return errors.New("your money Not enough")
		}

		fromAcc.Balance -= amount
		toAcc.Balance += amount
		newFromBalance = fromAcc.Balance

		if err := tx.Save(&fromAcc).Error; err != nil {
			return err
		}
		if err := tx.Save(&toAcc).Error; err != nil {
			return err
		}

		now := time.Now()
		txIDBase := fmt.Sprintf("tx_%d", now.UnixNano())
		entries := []model.Transaction{
			{
				TransactionID: txIDBase + "_out",
				FromAccountID: fromAcc.ID,
				ToAccountID:   toAcc.ID,
				Amount:        amount,
				Type:          "TRANSFER_OUT",
				CreatedAt:     now,
			},
			{
				TransactionID: txIDBase + "_in",
				FromAccountID: fromAcc.ID,
				ToAccountID:   toAcc.ID,
				Amount:        amount,
				Type:          "TRANSFER_IN",
				CreatedAt:     now,
			},
		}

		return tx.Create(&entries).Error
	})

	if err != nil {
		return 0, err
	}

	return newFromBalance, nil
}

// --------------ฝาก
func (s *PostgresStore) Deposit(accountID string, amount float64, channel string) (float64, error) {
	var newBalance float64

	err := s.db.Transaction(func(tx *gorm.DB) error {
		var acc model.Account

		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&acc, "id = ?", accountID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("account not found")
			}
			return err
		}

		acc.Balance += amount
		newBalance = acc.Balance

		if err := tx.Save(&acc).Error; err != nil {
			return err
		}

		now := time.Now()
		entry := model.Transaction{
			TransactionID: fmt.Sprintf("tx_%d_dep", now.UnixNano()),
			FromAccountID: acc.ID,
			ToAccountID:   acc.ID,
			Amount:        amount,
			Type:          "DEPOSIT",
			Channel:       channel,
			CreatedAt:     now,
		}

		return tx.Create(&entry).Error
	})

	if err != nil {
		return 0, err
	}

	return newBalance, nil
}

// --------------ถอน
func (s *PostgresStore) Withdraw(accountID string, amount float64, channel string) (float64, error) {
	var newBalance float64

	err := s.db.Transaction(func(tx *gorm.DB) error {
		var acc model.Account

		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&acc, "id = ?", accountID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("account not found")
			}
			return err
		}

		if acc.Balance < amount {
			return errors.New("your money Not enough")
		}

		acc.Balance -= amount
		newBalance = acc.Balance

		if err := tx.Save(&acc).Error; err != nil {
			return err
		}

		now := time.Now()
		entry := model.Transaction{
			TransactionID: fmt.Sprintf("tx_%d_wd", now.UnixNano()),
			FromAccountID: acc.ID,
			ToAccountID:   acc.ID,
			Amount:        amount,
			Type:          "WITHDRAW",
			Channel:       channel,
			CreatedAt:     now,
		}

		return tx.Create(&entry).Error
	})

	if err != nil {
		return 0, err
	}

	return newBalance, nil
}

// ประวัติ
func (s *PostgresStore) GetTransactions(accountID string) ([]model.Transaction, error) {
	var txs []model.Transaction

	err := s.db.
		Where(
			"(from_account_id = ? AND type <> ?) OR (to_account_id = ? AND type <> ?)",
			accountID, "TRANSFER_IN",
			accountID, "TRANSFER_OUT",
		).
		Order("created_at DESC").
		Find(&txs).Error
	if err != nil {
		return nil, err
	}

	return txs, nil
}

func (s * PostgresStore) CreateUser(user *model.User) error {
	return s.db.Create(user).Error
}

func (s * PostgresStore) GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	if err := s.db.First(&user, "email = ?", email).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid email or password")
		}
		return nil, err
	}
	return &user, nil
}
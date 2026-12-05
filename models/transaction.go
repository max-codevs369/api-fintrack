package models

import "time"

type Transaction struct {
	Id          uint      `gorm:"primaryKey" json:"id"`
	UserId      uint      `gorm:"index" json:"user_id"`
	WalletId    *uint     `gorm:"index" json:"wallet_id"`
	Type        string    `json:"type"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	Amount      float64   `json:"amount"`
	Date        time.Time `gorm:"index" json:"date"`
	TransferId  string    `gorm:"index" json:"transfer_id,omitempty"`
	RecurringId *uint     `json:"recurring_id,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

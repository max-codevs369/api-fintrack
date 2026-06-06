package models

import "time"

type Transaction struct {
	Id          uint      `gorm:"primaryKey" json:"id"`
	UserId      uint      `json:"user_id"`
	Type        string    `json:"type"`        
	Category    string    `json:"category"`
	Description string    `json:"description"`
	Amount      float64   `json:"amount"`
	Date        time.Time `json:"date"`
	CreatedAt   time.Time `json:"created_at"`
}

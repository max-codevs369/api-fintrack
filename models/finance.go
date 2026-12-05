package models

import "time"

type Wallet struct {
	Id             uint      `gorm:"primaryKey" json:"id"`
	UserId         uint      `gorm:"index" json:"-"`
	Name           string    `json:"name"`
	Type           string    `json:"type"`
	Color          string    `json:"color"`
	InitialBalance float64   `json:"initial_balance"`
	CreatedAt      time.Time `json:"created_at"`
}

type Budget struct {
	Id         uint      `gorm:"primaryKey" json:"id"`
	UserId     uint      `gorm:"index" json:"-"`
	Category   string    `json:"category"`
	Limit      float64   `gorm:"column:limit_amount" json:"limit"`
	AlertMonth string    `json:"-"`
	AlertLevel int       `json:"-"`
	CreatedAt  time.Time `json:"created_at"`
}

type Recurring struct {
	Id            uint      `gorm:"primaryKey" json:"id"`
	UserId        uint      `gorm:"index" json:"-"`
	Name          string    `json:"name"`
	Type          string    `json:"type"`
	Category      string    `json:"category"`
	Amount        float64   `json:"amount"`
	WalletId      *uint     `json:"wallet_id"`
	Day           int       `json:"day"`
	NextDate      time.Time `json:"next_date"`
	AutoCreate    bool      `json:"auto_create"`
	RemindDays    int       `json:"remind_days"`
	Active        bool      `json:"active"`
	LastRemindFor string    `json:"-"`
	CreatedAt     time.Time `json:"created_at"`
}

type Goal struct {
	Id         uint       `gorm:"primaryKey" json:"id"`
	UserId     uint       `gorm:"index" json:"-"`
	Name       string     `json:"name"`
	Emoji      string     `json:"emoji"`
	Color      string     `json:"color"`
	Target     float64    `json:"target"`
	Saved      float64    `json:"saved"`
	Deadline   *time.Time `json:"deadline"`
	AchievedAt *time.Time `json:"achieved_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

type PushSubscription struct {
	Id        uint      `gorm:"primaryKey" json:"id"`
	UserId    uint      `gorm:"index" json:"-"`
	Endpoint  string    `gorm:"uniqueIndex" json:"-"`
	P256dh    string    `json:"-"`
	Auth      string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

type Notification struct {
	Id        uint      `gorm:"primaryKey" json:"id"`
	UserId    uint      `gorm:"index" json:"-"`
	Kind      string    `json:"kind"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Url       string    `json:"url"`
	Read      bool      `json:"read"`
	CreatedAt time.Time `json:"created_at"`
}

type Setting struct {
	Key   string `gorm:"primaryKey"`
	Value string
}

package models

import "time"

type User struct {
	Id                uint      `gorm:"primaryKey" json:"id"`
	Name              string    `json:"name"`
	Email             string    `gorm:"uniqueIndex" json:"email"`
	Password          string    `json:"-"`
	ResetToken        string    `json:"-"`
	ResetTokenExpiry  time.Time `json:"-"`
	TokenVersion      int       `gorm:"default:0" json:"-"`
	ReminderEnabled   bool      `gorm:"default:true" json:"reminder_enabled"`
	ReminderHour      int       `gorm:"default:20" json:"reminder_hour"`
	WeeklyRecap       bool      `gorm:"default:true" json:"weekly_recap"`
	LastDailyReminder string    `json:"-"`
	LastWeeklyRecap   string    `json:"-"`
	CreatedAt         time.Time `json:"created_at"`
}

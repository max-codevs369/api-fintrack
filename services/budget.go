package services

import (
	"fmt"
	"time"

	"go-auth/config"
	"go-auth/models"
)

func SpentInMonth(userId uint, category, month string) float64 {
	start, end, err := MonthRange(month)
	if err != nil {
		return 0
	}
	var total float64
	config.DB.Model(&models.Transaction{}).
		Where("user_id = ? AND type = ? AND category = ? AND transfer_id = '' AND date >= ? AND date < ?", userId, "pengeluaran", category, start, end).
		Select("COALESCE(SUM(amount), 0)").Scan(&total)
	return total
}

func CheckBudget(userId uint, category string, date time.Time) {
	month := date.Format("2006-01")
	if month != Today().Format("2006-01") {
		return
	}
	var b models.Budget
	if config.DB.Where("user_id = ? AND category = ?", userId, category).First(&b).Error != nil || b.Limit <= 0 {
		return
	}
	spent := SpentInMonth(userId, category, month)
	level := 0
	if spent >= b.Limit {
		level = 2
	} else if spent >= b.Limit*0.8 {
		level = 1
	}
	if b.AlertMonth != month {
		b.AlertMonth, b.AlertLevel = month, 0
	}
	if level > b.AlertLevel {
		if level == 2 {
			Notify(userId, "budget", fmt.Sprintf("Anggaran %s terlampaui", category),
				fmt.Sprintf("Sudah terpakai %s dari batas %s bulan ini.", Rupiah(spent), Rupiah(b.Limit)), "/dashboard?tab=budget")
		} else {
			Notify(userId, "budget", fmt.Sprintf("Anggaran %s hampir habis", category),
				fmt.Sprintf("Terpakai %.0f%%. Sisa %s untuk bulan ini.", spent/b.Limit*100, Rupiah(b.Limit-spent)), "/dashboard?tab=budget")
		}
		b.AlertLevel = level
	}
	if level < b.AlertLevel {
		b.AlertLevel = level
	}
	config.DB.Model(&b).Updates(map[string]any{"alert_month": b.AlertMonth, "alert_level": b.AlertLevel})
}

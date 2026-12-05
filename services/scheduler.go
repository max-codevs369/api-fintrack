package services

import (
	"fmt"
	"log"
	"strconv"
	"time"

	"go-auth/config"
	"go-auth/models"
)

func StartScheduler() {
	go func() {
		RunJobs(time.Now())
		minutes, err := strconv.Atoi(config.Env("SCHEDULER_MINUTES", "5"))
		if err != nil || minutes < 1 {
			minutes = 5
		}
		ticker := time.NewTicker(time.Duration(minutes) * time.Minute)
		for now := range ticker.C {
			RunJobs(now)
		}
	}()
}

func RunJobs(now time.Time) {
	defer func() {
		if r := recover(); r != nil {
			log.Println("Penjadwal error:", r)
		}
	}()
	ProcessRecurring(now)
	DailyReminders(now)
	WeeklyRecaps(now)
}

func ProcessRecurring(now time.Time) {
	today := DateOnly(now)
	var items []models.Recurring
	config.DB.Where("active = ?", true).Find(&items)
	for _, r := range items {
		if r.RemindDays > 0 {
			key := r.NextDate.Format("2006-01-02")
			remindOn := r.NextDate.AddDate(0, 0, -r.RemindDays)
			if !today.Before(remindOn) && today.Before(r.NextDate) && r.LastRemindFor != key {
				days := int(r.NextDate.Sub(today).Hours() / 24)
				Notify(r.UserId, "recurring", fmt.Sprintf("%s jatuh tempo %d hari lagi", r.Name, days),
					fmt.Sprintf("%s pada %s.", Rupiah(r.Amount), Tanggal(r.NextDate)), "/dashboard?tab=recurring")
				config.DB.Model(&r).Update("last_remind_for", key)
			}
		}
		count := 0
		for !r.NextDate.After(today) && count < 24 {
			due := r.NextDate
			if r.AutoCreate {
				id := r.Id
				tx := models.Transaction{UserId: r.UserId, WalletId: r.WalletId, Type: r.Type, Category: r.Category, Description: r.Name, Amount: r.Amount, Date: due, RecurringId: &id}
				config.DB.Create(&tx)
				if r.Type == "pengeluaran" {
					CheckBudget(r.UserId, r.Category, due)
				}
				Notify(r.UserId, "recurring", fmt.Sprintf("%s dicatat otomatis", r.Name),
					fmt.Sprintf("%s %s pada %s.", map[bool]string{true: "Pemasukan", false: "Pengeluaran"}[r.Type == "pemasukan"], Rupiah(r.Amount), Tanggal(due)), "/dashboard?tab=transactions")
			} else {
				Notify(r.UserId, "recurring", fmt.Sprintf("%s jatuh tempo hari ini", r.Name),
					fmt.Sprintf("%s. Tandai sudah dibayar agar tercatat.", Rupiah(r.Amount)), "/dashboard?tab=recurring")
			}
			r.NextDate = NextMonthly(due, r.Day)
			count++
		}
		if count > 0 {
			config.DB.Model(&r).Update("next_date", r.NextDate)
		}
	}
}

func DailyReminders(now time.Time) {
	todayKey := now.Format("2006-01-02")
	var users []models.User
	config.DB.Where("reminder_enabled = ? AND reminder_hour <= ? AND (last_daily_reminder IS NULL OR last_daily_reminder <> ?)", true, now.Hour(), todayKey).Find(&users)
	for _, u := range users {
		config.DB.Model(&u).Update("last_daily_reminder", todayKey)
		if !HasPush(u.Id) {
			continue
		}
		var n int64
		config.DB.Model(&models.Transaction{}).Where("user_id = ? AND date = ?", u.Id, DateOnly(now)).Count(&n)
		if n > 0 {
			continue
		}
		streak := Streak(u.Id, DateOnly(now).AddDate(0, 0, -1))
		body := "Catat pengeluaran hari ini sebelum lupa. Cukup 10 detik."
		if streak >= 2 {
			body = fmt.Sprintf("Streak kamu %d hari. Catat transaksi hari ini supaya tidak putus.", streak)
		}
		Notify(u.Id, "reminder", "Sudah catat keuangan hari ini?", body, "/dashboard?add=1")
	}
}

func WeeklyRecaps(now time.Time) {
	if now.Weekday() != time.Monday || now.Hour() < 8 {
		return
	}
	todayKey := now.Format("2006-01-02")
	today := DateOnly(now)
	var users []models.User
	config.DB.Where("weekly_recap = ? AND (last_weekly_recap IS NULL OR last_weekly_recap <> ?)", true, todayKey).Find(&users)
	for _, u := range users {
		config.DB.Model(&u).Update("last_weekly_recap", todayKey)
		lastOut := sumRange(u.Id, "pengeluaran", today.AddDate(0, 0, -7), today)
		lastIn := sumRange(u.Id, "pemasukan", today.AddDate(0, 0, -7), today)
		prevOut := sumRange(u.Id, "pengeluaran", today.AddDate(0, 0, -14), today.AddDate(0, 0, -7))
		if lastOut == 0 && lastIn == 0 && prevOut == 0 {
			continue
		}
		body := fmt.Sprintf("Pemasukan %s, pengeluaran %s.", Rupiah(lastIn), Rupiah(lastOut))
		if prevOut > 0 {
			diff := (lastOut - prevOut) / prevOut * 100
			if diff <= -1 {
				body += fmt.Sprintf(" Hemat %.0f%% dari minggu sebelumnya, mantap!", -diff)
			} else if diff >= 1 {
				body += fmt.Sprintf(" Naik %.0f%% dari minggu sebelumnya.", diff)
			}
		}
		Notify(u.Id, "recap", "Rekap minggu lalu", body, "/dashboard?tab=insights")
	}
}

func sumRange(userId uint, kind string, from, to time.Time) float64 {
	var total float64
	config.DB.Model(&models.Transaction{}).
		Where("user_id = ? AND type = ? AND transfer_id = '' AND date >= ? AND date < ?", userId, kind, from, to).
		Select("COALESCE(SUM(amount), 0)").Scan(&total)
	return total
}

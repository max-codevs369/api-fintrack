package services

import (
	"fmt"
	"math"
	"sort"
	"time"

	"go-auth/config"
	"go-auth/models"
)

func Streak(userId uint, from time.Time) int {
	var dates []time.Time
	config.DB.Model(&models.Transaction{}).Where("user_id = ? AND date <= ? AND date > ?", userId, from, from.AddDate(0, 0, -400)).
		Distinct("date").Order("date desc").Pluck("date", &dates)
	seen := map[string]bool{}
	for _, d := range dates {
		seen[DateOnly(d).Format("2006-01-02")] = true
	}
	streak := 0
	for d := from; seen[d.Format("2006-01-02")]; d = d.AddDate(0, 0, -1) {
		streak++
	}
	return streak
}

type CategoryTotal struct {
	Category string  `json:"category"`
	Amount   float64 `json:"amount"`
	Previous float64 `json:"previous"`
}

func Insights(userId uint, now time.Time) map[string]any {
	today := DateOnly(now)
	start := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	prevStart := start.AddDate(0, -1, 0)
	dayOfMonth := today.Day()
	daysInMonth := end.AddDate(0, 0, -1).Day()
	prevSameDay := ClampDay(prevStart.Year(), prevStart.Month(), dayOfMonth).AddDate(0, 0, 1)

	var txs []models.Transaction
	config.DB.Where("user_id = ? AND transfer_id = '' AND date >= ? AND date < ?", userId, prevStart, end).Find(&txs)

	var income, expense, prevIncome, prevExpenseToDate, prevExpense float64
	cats := map[string]*CategoryTotal{}
	spendDays := map[int]bool{}
	daily := make([]float64, daysInMonth)
	for _, t := range txs {
		d := DateOnly(t.Date)
		inMonth := !d.Before(start)
		if inMonth {
			if t.Type == "pemasukan" {
				income += t.Amount
			} else {
				expense += t.Amount
				spendDays[d.Day()] = true
				daily[d.Day()-1] += t.Amount
				if cats[t.Category] == nil {
					cats[t.Category] = &CategoryTotal{Category: t.Category}
				}
				cats[t.Category].Amount += t.Amount
			}
			continue
		}
		if t.Type == "pemasukan" {
			prevIncome += t.Amount
			continue
		}
		prevExpense += t.Amount
		if d.Before(prevSameDay) {
			prevExpenseToDate += t.Amount
		}
		if cats[t.Category] == nil {
			cats[t.Category] = &CategoryTotal{Category: t.Category}
		}
		cats[t.Category].Previous += t.Amount
	}

	categories := []CategoryTotal{}
	for _, c := range cats {
		categories = append(categories, *c)
	}
	sort.Slice(categories, func(i, j int) bool { return categories[i].Amount > categories[j].Amount })

	avgDaily := expense / float64(dayOfMonth)
	projected := expense
	if dayOfMonth < daysInMonth {
		projected = expense + avgDaily*float64(daysInMonth-dayOfMonth)
	}
	noSpend := 0
	for d := 1; d <= dayOfMonth; d++ {
		if !spendDays[d] {
			noSpend++
		}
	}
	var changePct *float64
	if prevExpenseToDate > 0 {
		v := math.Round((expense-prevExpenseToDate)/prevExpenseToDate*1000) / 10
		changePct = &v
	}
	savingsRate := 0.0
	if income > 0 {
		savingsRate = math.Round((income-expense)/income*1000) / 10
	}

	var budgets []models.Budget
	config.DB.Where("user_id = ?", userId).Find(&budgets)
	overBudget, budgetCount := 0, len(budgets)
	for _, b := range budgets {
		if c := cats[b.Category]; c != nil && c.Amount > b.Limit {
			overBudget++
		}
	}
	streak := Streak(userId, today)
	if streak == 0 {
		streak = Streak(userId, today.AddDate(0, 0, -1))
	}

	score := 50.0
	switch {
	case income == 0 && expense == 0:
		score = 50
	case income == 0:
		score = 35
	default:
		score = 40 + math.Max(-30, math.Min(35, savingsRate*0.7))
	}
	if budgetCount > 0 {
		score += 15 * float64(budgetCount-overBudget) / float64(budgetCount)
	} else {
		score += 5
	}
	score += math.Min(10, float64(streak))
	score = math.Max(0, math.Min(100, math.Round(score)))

	tips := []string{}
	if changePct != nil && *changePct >= 15 {
		tips = append(tips, fmt.Sprintf("Pengeluaran naik %.0f%% dibanding periode yang sama bulan lalu.", *changePct))
	}
	if changePct != nil && *changePct <= -10 {
		tips = append(tips, fmt.Sprintf("Kamu lebih hemat %.0f%% dari bulan lalu. Pertahankan!", -*changePct))
	}
	for _, c := range categories {
		if c.Previous > 0 && c.Amount > c.Previous*1.3 && c.Amount-c.Previous >= 50000 {
			tips = append(tips, fmt.Sprintf("Kategori %s sudah %s, lebih besar dari total bulan lalu (%s).", c.Category, Rupiah(c.Amount), Rupiah(c.Previous)))
			break
		}
	}
	if income > 0 && projected > income {
		tips = append(tips, fmt.Sprintf("Dengan pola sekarang, pengeluaran akhir bulan diperkirakan %s, melebihi pemasukan.", Rupiah(projected)))
	}
	if overBudget > 0 {
		tips = append(tips, fmt.Sprintf("%d anggaran sudah terlampaui bulan ini.", overBudget))
	}
	if budgetCount == 0 && expense > 0 {
		tips = append(tips, "Coba atur anggaran untuk kategori terbesar supaya dapat peringatan otomatis.")
	}
	if noSpend >= 3 {
		tips = append(tips, fmt.Sprintf("Ada %d hari tanpa pengeluaran bulan ini. Keren!", noSpend))
	}
	if len(tips) == 0 {
		tips = append(tips, "Keuanganmu stabil. Terus catat setiap transaksi agar analisisnya makin akurat.")
	}

	return map[string]any{
		"month":             start.Format("2006-01"),
		"income":            income,
		"expense":           expense,
		"previous_income":   prevIncome,
		"previous_expense":  prevExpense,
		"change_pct":        changePct,
		"avg_daily":         math.Round(avgDaily),
		"projected_expense": math.Round(projected),
		"no_spend_days":     noSpend,
		"streak":            streak,
		"savings_rate":      savingsRate,
		"score":             score,
		"categories":        categories,
		"daily":             daily,
		"over_budget":       overBudget,
		"tips":              tips,
		"days_in_month":     daysInMonth,
		"day_of_month":      dayOfMonth,
	}
}

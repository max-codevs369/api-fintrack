package controllers

import (
	"fmt"
	"math"
	"net/http"
	"time"

	"go-auth/config"
	"go-auth/models"
	"go-auth/services"

	"github.com/gin-gonic/gin"
)

type budgetView struct {
	models.Budget
	Spent float64 `json:"spent"`
}

func budgetViews(userId uint) []budgetView {
	var budgets []models.Budget
	config.DB.Where("user_id = ?", userId).Order("category").Find(&budgets)
	month := services.Today().Format("2006-01")
	out := make([]budgetView, 0, len(budgets))
	for _, b := range budgets {
		out = append(out, budgetView{Budget: b, Spent: services.SpentInMonth(userId, b.Category, month)})
	}
	return out
}

func ListBudgets(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"budgets": budgetViews(uid(c))})
}

func SaveBudget(c *gin.Context) {
	var in struct {
		Category string  `json:"category"`
		Limit    float64 `json:"limit"`
	}
	if c.ShouldBindJSON(&in) != nil {
		fail(c, http.StatusBadRequest, "Data tidak valid.")
		return
	}
	cat := clean(in.Category, 40)
	if cat == "" || !validAmount(in.Limit) {
		fail(c, http.StatusBadRequest, "Isi kategori dan batas anggaran.")
		return
	}
	var b models.Budget
	if config.DB.Where("user_id = ? AND category = ?", uid(c), cat).First(&b).Error == nil {
		config.DB.Model(&b).Updates(map[string]any{"limit_amount": in.Limit, "alert_level": 0})
	} else {
		config.DB.Create(&models.Budget{UserId: uid(c), Category: cat, Limit: in.Limit})
	}
	services.CheckBudget(uid(c), cat, services.Today())
	c.JSON(http.StatusOK, gin.H{"budgets": budgetViews(uid(c))})
}

func DeleteBudget(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	config.DB.Where("id = ? AND user_id = ?", id, uid(c)).Delete(&models.Budget{})
	c.JSON(http.StatusOK, gin.H{"budgets": budgetViews(uid(c))})
}

type recurringInput struct {
	Name       string  `json:"name"`
	Type       string  `json:"type"`
	Category   string  `json:"category"`
	Amount     float64 `json:"amount"`
	WalletId   *uint   `json:"wallet_id"`
	Day        int     `json:"day"`
	AutoCreate bool    `json:"auto_create"`
	RemindDays int     `json:"remind_days"`
	Active     *bool   `json:"active"`
}

func (in *recurringInput) validate(userId uint) string {
	in.Name = clean(in.Name, 60)
	in.Category = clean(in.Category, 40)
	if in.Category == "" {
		in.Category = "Tagihan"
	}
	if in.WalletId != nil && *in.WalletId == 0 {
		in.WalletId = nil
	}
	switch {
	case in.Name == "":
		return "Nama wajib diisi."
	case !validType(in.Type):
		return "Jenis tidak valid."
	case !validAmount(in.Amount):
		return "Jumlah harus lebih dari 0."
	case in.Day < 1 || in.Day > 31:
		return "Tanggal harus 1 sampai 31."
	case in.RemindDays < 0 || in.RemindDays > 14:
		return "Pengingat maksimal 14 hari sebelumnya."
	case !ownWallet(userId, in.WalletId):
		return "Dompet tidak ditemukan."
	}
	return ""
}

func listRecurring(userId uint) []models.Recurring {
	var items []models.Recurring
	config.DB.Where("user_id = ?", userId).Order("active desc, next_date").Find(&items)
	return items
}

func ListRecurring(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"recurring": listRecurring(uid(c))})
}

func CreateRecurring(c *gin.Context) {
	var in recurringInput
	if c.ShouldBindJSON(&in) != nil {
		fail(c, http.StatusBadRequest, "Data tidak valid.")
		return
	}
	if msg := in.validate(uid(c)); msg != "" {
		fail(c, http.StatusBadRequest, msg)
		return
	}
	r := models.Recurring{UserId: uid(c), Name: in.Name, Type: in.Type, Category: in.Category, Amount: in.Amount, WalletId: in.WalletId,
		Day: in.Day, NextDate: services.FirstDue(in.Day, services.Today()), AutoCreate: in.AutoCreate, RemindDays: in.RemindDays, Active: true}
	config.DB.Create(&r)
	c.JSON(http.StatusCreated, gin.H{"recurring": listRecurring(uid(c))})
}

func UpdateRecurring(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var r models.Recurring
	if config.DB.Where("id = ? AND user_id = ?", id, uid(c)).First(&r).Error != nil {
		fail(c, http.StatusNotFound, "Data tidak ditemukan.")
		return
	}
	var in recurringInput
	if c.ShouldBindJSON(&in) != nil {
		fail(c, http.StatusBadRequest, "Data tidak valid.")
		return
	}
	if msg := in.validate(uid(c)); msg != "" {
		fail(c, http.StatusBadRequest, msg)
		return
	}
	updates := map[string]any{"name": in.Name, "type": in.Type, "category": in.Category, "amount": in.Amount, "wallet_id": in.WalletId,
		"day": in.Day, "auto_create": in.AutoCreate, "remind_days": in.RemindDays}
	if in.Day != r.Day {
		updates["next_date"] = services.FirstDue(in.Day, services.Today())
	}
	if in.Active != nil {
		updates["active"] = *in.Active
		if *in.Active && !r.Active {
			updates["next_date"] = services.FirstDue(in.Day, services.Today())
		}
	}
	config.DB.Model(&r).Updates(updates)
	c.JSON(http.StatusOK, gin.H{"recurring": listRecurring(uid(c))})
}

func DeleteRecurring(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	config.DB.Where("id = ? AND user_id = ?", id, uid(c)).Delete(&models.Recurring{})
	c.JSON(http.StatusOK, gin.H{"recurring": listRecurring(uid(c))})
}

func PayRecurring(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var r models.Recurring
	if config.DB.Where("id = ? AND user_id = ?", id, uid(c)).First(&r).Error != nil {
		fail(c, http.StatusNotFound, "Data tidak ditemukan.")
		return
	}
	today := services.Today()
	rid := r.Id
	tx := models.Transaction{UserId: r.UserId, WalletId: r.WalletId, Type: r.Type, Category: r.Category, Description: r.Name, Amount: r.Amount, Date: today, RecurringId: &rid}
	config.DB.Create(&tx)
	if r.Type == "pengeluaran" {
		services.CheckBudget(r.UserId, r.Category, today)
	}
	next := r.NextDate
	if !next.After(today.AddDate(0, 0, 14)) {
		next = services.NextMonthly(next, r.Day)
		for !next.After(today) {
			next = services.NextMonthly(next, r.Day)
		}
	}
	config.DB.Model(&r).Updates(map[string]any{"next_date": next, "last_remind_for": ""})
	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("%s dicatat.", r.Name), "recurring": listRecurring(uid(c)), "transaction": tx})
}

type goalInput struct {
	Name     string  `json:"name"`
	Emoji    string  `json:"emoji"`
	Color    string  `json:"color"`
	Target   float64 `json:"target"`
	Deadline string  `json:"deadline"`
}

func (in *goalInput) validate() (*time.Time, string) {
	in.Name = clean(in.Name, 60)
	in.Emoji = clean(in.Emoji, 4)
	if in.Emoji == "" {
		in.Emoji = "🎯"
	}
	if !colorRe.MatchString(in.Color) {
		in.Color = "#6366f1"
	}
	if in.Name == "" {
		return nil, "Nama target wajib diisi."
	}
	if !validAmount(in.Target) {
		return nil, "Target harus lebih dari 0."
	}
	if in.Deadline == "" {
		return nil, ""
	}
	d, ok := parseDate(in.Deadline)
	if !ok {
		return nil, "Tanggal target tidak valid."
	}
	return &d, ""
}

type goalView struct {
	models.Goal
	MonthlyNeeded float64 `json:"monthly_needed"`
	MonthsLeft    int     `json:"months_left"`
}

func listGoals(userId uint) []goalView {
	var goals []models.Goal
	config.DB.Where("user_id = ?", userId).Order("achieved_at IS NOT NULL, id").Find(&goals)
	today := services.Today()
	out := make([]goalView, 0, len(goals))
	for _, g := range goals {
		v := goalView{Goal: g}
		if g.Deadline != nil && g.Saved < g.Target {
			months := (g.Deadline.Year()-today.Year())*12 + int(g.Deadline.Month()-today.Month())
			if g.Deadline.Day() >= today.Day() {
				months++
			}
			if months < 1 {
				months = 1
			}
			v.MonthsLeft = months
			v.MonthlyNeeded = math.Ceil((g.Target - g.Saved) / float64(months))
		}
		out = append(out, v)
	}
	return out
}

func ListGoals(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"goals": listGoals(uid(c))})
}

func CreateGoal(c *gin.Context) {
	var in goalInput
	if c.ShouldBindJSON(&in) != nil {
		fail(c, http.StatusBadRequest, "Data tidak valid.")
		return
	}
	deadline, msg := in.validate()
	if msg != "" {
		fail(c, http.StatusBadRequest, msg)
		return
	}
	config.DB.Create(&models.Goal{UserId: uid(c), Name: in.Name, Emoji: in.Emoji, Color: in.Color, Target: in.Target, Deadline: deadline})
	c.JSON(http.StatusCreated, gin.H{"goals": listGoals(uid(c))})
}

func UpdateGoal(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var g models.Goal
	if config.DB.Where("id = ? AND user_id = ?", id, uid(c)).First(&g).Error != nil {
		fail(c, http.StatusNotFound, "Target tidak ditemukan.")
		return
	}
	var in goalInput
	if c.ShouldBindJSON(&in) != nil {
		fail(c, http.StatusBadRequest, "Data tidak valid.")
		return
	}
	deadline, msg := in.validate()
	if msg != "" {
		fail(c, http.StatusBadRequest, msg)
		return
	}
	updates := map[string]any{"name": in.Name, "emoji": in.Emoji, "color": in.Color, "target": in.Target, "deadline": deadline}
	if g.Saved < in.Target {
		updates["achieved_at"] = nil
	}
	config.DB.Model(&g).Updates(updates)
	c.JSON(http.StatusOK, gin.H{"goals": listGoals(uid(c))})
}

func DeleteGoal(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	config.DB.Where("id = ? AND user_id = ?", id, uid(c)).Delete(&models.Goal{})
	c.JSON(http.StatusOK, gin.H{"goals": listGoals(uid(c))})
}

func DepositGoal(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var g models.Goal
	if config.DB.Where("id = ? AND user_id = ?", id, uid(c)).First(&g).Error != nil {
		fail(c, http.StatusNotFound, "Target tidak ditemukan.")
		return
	}
	var in struct {
		Amount float64 `json:"amount"`
	}
	if c.ShouldBindJSON(&in) != nil || in.Amount == 0 || math.Abs(in.Amount) >= 1e13 {
		fail(c, http.StatusBadRequest, "Jumlah tidak valid.")
		return
	}
	saved := math.Max(0, g.Saved+in.Amount)
	updates := map[string]any{"saved": saved}
	if saved >= g.Target && g.AchievedAt == nil {
		now := time.Now()
		updates["achieved_at"] = now
		services.Notify(uid(c), "goal", fmt.Sprintf("Target %s tercapai! %s", g.Name, g.Emoji),
			fmt.Sprintf("Selamat, tabunganmu sudah %s.", services.Rupiah(saved)), "/dashboard?tab=goals")
	} else if saved < g.Target {
		updates["achieved_at"] = nil
		if g.Target > 0 && g.Saved < g.Target/2 && saved >= g.Target/2 {
			services.Notify(uid(c), "goal", fmt.Sprintf("Setengah jalan menuju %s", g.Name),
				fmt.Sprintf("Sudah terkumpul %s dari %s. Lanjutkan!", services.Rupiah(saved), services.Rupiah(g.Target)), "/dashboard?tab=goals")
		}
	}
	config.DB.Model(&g).Updates(updates)
	c.JSON(http.StatusOK, gin.H{"goals": listGoals(uid(c))})
}

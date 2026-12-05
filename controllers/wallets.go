package controllers

import (
	"net/http"
	"regexp"

	"go-auth/config"
	"go-auth/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var colorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
var walletTypes = map[string]bool{"cash": true, "bank": true, "ewallet": true, "card": true, "other": true}

type walletView struct {
	models.Wallet
	Balance float64 `json:"balance"`
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
	Count   int64   `json:"count"`
}

func walletViews(userId uint) []walletView {
	var wallets []models.Wallet
	config.DB.Where("user_id = ?", userId).Order("id").Find(&wallets)
	type agg struct {
		WalletId uint
		Type     string
		Total    float64
		N        int64
	}
	var rows []agg
	config.DB.Model(&models.Transaction{}).Select("wallet_id, type, COALESCE(SUM(amount),0) AS total, COUNT(*) AS n").
		Where("user_id = ? AND wallet_id IS NOT NULL", userId).Group("wallet_id, type").Scan(&rows)
	out := make([]walletView, 0, len(wallets))
	for _, w := range wallets {
		v := walletView{Wallet: w, Balance: w.InitialBalance}
		for _, r := range rows {
			if r.WalletId != w.Id {
				continue
			}
			v.Count += r.N
			if r.Type == "pemasukan" {
				v.Income += r.Total
				v.Balance += r.Total
			} else {
				v.Expense += r.Total
				v.Balance -= r.Total
			}
		}
		out = append(out, v)
	}
	return out
}

type walletInput struct {
	Name           string  `json:"name"`
	Type           string  `json:"type"`
	Color          string  `json:"color"`
	InitialBalance float64 `json:"initial_balance"`
}

func (in *walletInput) validate() string {
	in.Name = clean(in.Name, 40)
	if in.Name == "" {
		return "Nama dompet wajib diisi."
	}
	if !walletTypes[in.Type] {
		in.Type = "other"
	}
	if !colorRe.MatchString(in.Color) {
		in.Color = "#10b981"
	}
	if in.InitialBalance < -1e13 || in.InitialBalance > 1e13 {
		return "Saldo awal tidak valid."
	}
	return ""
}

func ListWallets(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"wallets": walletViews(uid(c))})
}

func CreateWallet(c *gin.Context) {
	var in walletInput
	if c.ShouldBindJSON(&in) != nil {
		fail(c, http.StatusBadRequest, "Data tidak valid.")
		return
	}
	if msg := in.validate(); msg != "" {
		fail(c, http.StatusBadRequest, msg)
		return
	}
	var n int64
	config.DB.Model(&models.Wallet{}).Where("user_id = ?", uid(c)).Count(&n)
	if n >= 30 {
		fail(c, http.StatusBadRequest, "Maksimal 30 dompet.")
		return
	}
	w := models.Wallet{UserId: uid(c), Name: in.Name, Type: in.Type, Color: in.Color, InitialBalance: in.InitialBalance}
	config.DB.Create(&w)
	c.JSON(http.StatusCreated, gin.H{"wallet": w, "wallets": walletViews(uid(c))})
}

func UpdateWallet(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var w models.Wallet
	if config.DB.Where("id = ? AND user_id = ?", id, uid(c)).First(&w).Error != nil {
		fail(c, http.StatusNotFound, "Dompet tidak ditemukan.")
		return
	}
	var in walletInput
	if c.ShouldBindJSON(&in) != nil {
		fail(c, http.StatusBadRequest, "Data tidak valid.")
		return
	}
	if msg := in.validate(); msg != "" {
		fail(c, http.StatusBadRequest, msg)
		return
	}
	config.DB.Model(&w).Updates(map[string]any{"name": in.Name, "type": in.Type, "color": in.Color, "initial_balance": in.InitialBalance})
	c.JSON(http.StatusOK, gin.H{"wallets": walletViews(uid(c))})
}

func DeleteWallet(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var w models.Wallet
	if config.DB.Where("id = ? AND user_id = ?", id, uid(c)).First(&w).Error != nil {
		fail(c, http.StatusNotFound, "Dompet tidak ditemukan.")
		return
	}
	var used int64
	config.DB.Model(&models.Transaction{}).Where("user_id = ? AND wallet_id = ?", uid(c), id).Count(&used)
	var target *uint
	if used > 0 {
		var in struct {
			MoveTo uint `json:"move_to"`
		}
		c.ShouldBindJSON(&in)
		if in.MoveTo == 0 || in.MoveTo == id || !ownWallet(uid(c), &in.MoveTo) {
			c.JSON(http.StatusConflict, gin.H{"error": "Dompet ini masih punya transaksi. Pilih dompet tujuan untuk memindahkannya.", "count": used})
			return
		}
		target = &in.MoveTo
	}
	config.DB.Transaction(func(tx *gorm.DB) error {
		if target != nil {
			tx.Model(&models.Transaction{}).Where("user_id = ? AND wallet_id = ?", uid(c), id).Update("wallet_id", *target)
			tx.Model(&models.Transaction{}).Where("user_id = ? AND transfer_id <> '' AND wallet_id = ?", uid(c), *target).
				Where("transfer_id IN (?)", tx.Model(&models.Transaction{}).Select("transfer_id").Where("user_id = ? AND transfer_id <> ''", uid(c)).Group("transfer_id").Having("COUNT(DISTINCT wallet_id) = 1")).
				Delete(&models.Transaction{})
		}
		tx.Model(&models.Recurring{}).Where("user_id = ? AND wallet_id = ?", uid(c), id).Update("wallet_id", target)
		return tx.Delete(&w).Error
	})
	c.JSON(http.StatusOK, gin.H{"wallets": walletViews(uid(c))})
}

func BootstrapWallets(c *gin.Context) {
	var in struct {
		Wallets []walletInput `json:"wallets"`
		Budgets []struct {
			Category string  `json:"category"`
			Limit    float64 `json:"limit"`
		} `json:"budgets"`
	}
	c.ShouldBindJSON(&in)
	userId := uid(c)
	var count int64
	config.DB.Model(&models.Wallet{}).Where("user_id = ?", userId).Count(&count)
	if count == 0 {
		created := 0
		for i := range in.Wallets {
			if created >= 10 || in.Wallets[i].validate() != "" {
				continue
			}
			w := in.Wallets[i]
			config.DB.Create(&models.Wallet{UserId: userId, Name: w.Name, Type: w.Type, Color: w.Color, InitialBalance: w.InitialBalance})
			created++
		}
		if created == 0 {
			config.DB.Create(&models.Wallet{UserId: userId, Name: "Dompet Tunai", Type: "cash", Color: "#10b981"})
		}
	}
	var first models.Wallet
	if config.DB.Where("user_id = ?", userId).Order("id").First(&first).Error == nil {
		config.DB.Model(&models.Transaction{}).Where("user_id = ? AND wallet_id IS NULL", userId).Update("wallet_id", first.Id)
	}
	var budgetCount int64
	config.DB.Model(&models.Budget{}).Where("user_id = ?", userId).Count(&budgetCount)
	if budgetCount == 0 {
		seen := map[string]bool{}
		for _, b := range in.Budgets {
			cat := clean(b.Category, 40)
			if cat == "" || seen[cat] || !validAmount(b.Limit) || len(seen) >= 30 {
				continue
			}
			seen[cat] = true
			config.DB.Create(&models.Budget{UserId: userId, Category: cat, Limit: b.Limit})
		}
	}
	c.JSON(http.StatusOK, gin.H{"wallets": walletViews(userId)})
}

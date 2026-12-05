package controllers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"go-auth/config"
	"go-auth/models"
	"go-auth/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type txInput struct {
	Type        string  `json:"type"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Amount      float64 `json:"amount"`
	Date        string  `json:"date"`
	WalletId    *uint   `json:"wallet_id"`
}

func (in *txInput) build(userId uint) (models.Transaction, string) {
	if !validType(in.Type) {
		return models.Transaction{}, "Jenis transaksi tidak valid."
	}
	if !validAmount(in.Amount) {
		return models.Transaction{}, "Jumlah harus lebih dari 0."
	}
	cat := clean(in.Category, 40)
	if cat == "" {
		cat = "Lainnya"
	}
	date, ok := parseDate(in.Date)
	if !ok {
		date = services.Today()
	}
	if in.WalletId != nil && *in.WalletId == 0 {
		in.WalletId = nil
	}
	if !ownWallet(userId, in.WalletId) {
		return models.Transaction{}, "Dompet tidak ditemukan."
	}
	return models.Transaction{UserId: userId, Type: in.Type, Category: cat, Description: clean(in.Description, 200), Amount: in.Amount, Date: date, WalletId: in.WalletId}, ""
}

func GetTransactions(c *gin.Context) {
	q := config.DB.Where("user_id = ?", uid(c))
	if m := c.Query("month"); m != "" {
		if start, end, err := services.MonthRange(m); err == nil {
			q = q.Where("date >= ? AND date < ?", start, end)
		}
	}
	var txs []models.Transaction
	q.Order("date desc, id desc").Find(&txs)
	c.JSON(http.StatusOK, gin.H{"transactions": txs})
}

func CreateTransaction(c *gin.Context) {
	var in txInput
	if c.ShouldBindJSON(&in) != nil {
		fail(c, http.StatusBadRequest, "Data tidak valid.")
		return
	}
	tx, msg := in.build(uid(c))
	if msg != "" {
		fail(c, http.StatusBadRequest, msg)
		return
	}
	if err := config.DB.Create(&tx).Error; err != nil {
		fail(c, http.StatusInternalServerError, "Gagal menyimpan transaksi.")
		return
	}
	if tx.Type == "pengeluaran" {
		services.CheckBudget(tx.UserId, tx.Category, tx.Date)
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Transaksi dicatat.", "transaction": tx})
}

func UpdateTransaction(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var existing models.Transaction
	if config.DB.Where("id = ? AND user_id = ?", id, uid(c)).First(&existing).Error != nil {
		fail(c, http.StatusNotFound, "Transaksi tidak ditemukan.")
		return
	}
	if existing.TransferId != "" {
		fail(c, http.StatusBadRequest, "Transfer tidak bisa diedit. Hapus lalu buat ulang.")
		return
	}
	var in txInput
	if c.ShouldBindJSON(&in) != nil {
		fail(c, http.StatusBadRequest, "Data tidak valid.")
		return
	}
	tx, msg := in.build(uid(c))
	if msg != "" {
		fail(c, http.StatusBadRequest, msg)
		return
	}
	config.DB.Model(&existing).Select("type", "category", "description", "amount", "date", "wallet_id").Updates(tx)
	config.DB.First(&existing, id)
	if existing.Type == "pengeluaran" {
		services.CheckBudget(existing.UserId, existing.Category, existing.Date)
	}
	c.JSON(http.StatusOK, gin.H{"message": "Transaksi diperbarui.", "transaction": existing})
}

func DeleteTransaction(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var tx models.Transaction
	if config.DB.Where("id = ? AND user_id = ?", id, uid(c)).First(&tx).Error != nil {
		fail(c, http.StatusNotFound, "Transaksi tidak ditemukan.")
		return
	}
	if tx.TransferId != "" {
		config.DB.Where("user_id = ? AND transfer_id = ?", uid(c), tx.TransferId).Delete(&models.Transaction{})
	} else {
		config.DB.Delete(&tx)
	}
	c.JSON(http.StatusOK, gin.H{"message": "Transaksi dihapus."})
}

func BulkTransactions(c *gin.Context) {
	var in struct {
		Transactions []txInput `json:"transactions"`
	}
	if c.ShouldBindJSON(&in) != nil || len(in.Transactions) == 0 {
		fail(c, http.StatusBadRequest, "Tidak ada transaksi untuk diimpor.")
		return
	}
	if len(in.Transactions) > 1000 {
		fail(c, http.StatusBadRequest, "Maksimal 1000 transaksi sekali impor.")
		return
	}
	rows := make([]models.Transaction, 0, len(in.Transactions))
	skipped := 0
	for i := range in.Transactions {
		tx, msg := in.Transactions[i].build(uid(c))
		if msg != "" {
			skipped++
			continue
		}
		rows = append(rows, tx)
	}
	if len(rows) > 0 {
		if err := config.DB.CreateInBatches(rows, 200).Error; err != nil {
			fail(c, http.StatusInternalServerError, "Gagal menyimpan impor.")
			return
		}
	}
	seen := map[string]bool{}
	for _, r := range rows {
		if r.Type == "pengeluaran" && !seen[r.Category] {
			seen[r.Category] = true
			services.CheckBudget(r.UserId, r.Category, services.Today())
		}
	}
	c.JSON(http.StatusCreated, gin.H{"imported": len(rows), "skipped": skipped})
}

func CreateTransfer(c *gin.Context) {
	var in struct {
		From        uint    `json:"from_wallet_id"`
		To          uint    `json:"to_wallet_id"`
		Amount      float64 `json:"amount"`
		Date        string  `json:"date"`
		Description string  `json:"description"`
	}
	if c.ShouldBindJSON(&in) != nil {
		fail(c, http.StatusBadRequest, "Data tidak valid.")
		return
	}
	if in.From == 0 || in.To == 0 || in.From == in.To {
		fail(c, http.StatusBadRequest, "Pilih dua dompet yang berbeda.")
		return
	}
	if !validAmount(in.Amount) {
		fail(c, http.StatusBadRequest, "Jumlah harus lebih dari 0.")
		return
	}
	var wallets []models.Wallet
	config.DB.Where("user_id = ? AND id IN ?", uid(c), []uint{in.From, in.To}).Find(&wallets)
	if len(wallets) != 2 {
		fail(c, http.StatusNotFound, "Dompet tidak ditemukan.")
		return
	}
	names := map[uint]string{}
	for _, w := range wallets {
		names[w.Id] = w.Name
	}
	date, ok := parseDate(in.Date)
	if !ok {
		date = services.Today()
	}
	buf := make([]byte, 8)
	rand.Read(buf)
	group := hex.EncodeToString(buf)
	desc := clean(in.Description, 200)
	from, to := in.From, in.To
	outDesc := strings.TrimSpace("Ke " + names[to] + " " + desc)
	inDesc := strings.TrimSpace("Dari " + names[from] + " " + desc)
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&models.Transaction{UserId: uid(c), WalletId: &from, Type: "pengeluaran", Category: "Transfer", Description: outDesc, Amount: in.Amount, Date: date, TransferId: group}).Error; err != nil {
			return err
		}
		return tx.Create(&models.Transaction{UserId: uid(c), WalletId: &to, Type: "pemasukan", Category: "Transfer", Description: inDesc, Amount: in.Amount, Date: date, TransferId: group}).Error
	})
	if err != nil {
		fail(c, http.StatusInternalServerError, "Gagal menyimpan transfer.")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Transfer dicatat."})
}

func GetSummary(c *gin.Context) {
	var totalIn, totalOut float64
	config.DB.Model(&models.Transaction{}).Where("user_id = ? AND type = ? AND transfer_id = ''", uid(c), "pemasukan").Select("COALESCE(SUM(amount), 0)").Scan(&totalIn)
	config.DB.Model(&models.Transaction{}).Where("user_id = ? AND type = ? AND transfer_id = ''", uid(c), "pengeluaran").Select("COALESCE(SUM(amount), 0)").Scan(&totalOut)
	c.JSON(http.StatusOK, gin.H{"total_pemasukan": totalIn, "total_pengeluaran": totalOut, "saldo": totalIn - totalOut})
}

func GetInsights(c *gin.Context) {
	c.JSON(http.StatusOK, services.Insights(uid(c), time.Now()))
}

package controllers

import (
	"net/http"
	"time"

	"go-auth/config"
	"go-auth/models"

	"github.com/gin-gonic/gin"
)

func GetTransactions(c *gin.Context) {
	userIdRaw, _ := c.Get("user_id")
	userId := uint(userIdRaw.(float64))

	var transactions []models.Transaction
	config.DB.Where("user_id = ?", userId).Order("date desc").Find(&transactions)

	c.JSON(http.StatusOK, gin.H{
		"transactions": transactions,
	})
}

func CreateTransaction(c *gin.Context) {
	userIdRaw, _ := c.Get("user_id")
	userId := uint(userIdRaw.(float64))

	var input struct {
		Type        string  `json:"type"`
		Category    string  `json:"category"`
		Description string  `json:"description"`
		Amount      float64 `json:"amount"`
		Date        string  `json:"date"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid"})
		return
	}

	date, err := time.Parse("2006-01-02", input.Date)
	if err != nil {
		date = time.Now()
	}

	transaction := models.Transaction{
		UserId:      userId,
		Type:        input.Type,
		Category:    input.Category,
		Description: input.Description,
		Amount:      input.Amount,
		Date:        date,
	}

	if err := config.DB.Create(&transaction).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan transaksi"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":     "Transaksi berhasil ditambahkan",
		"transaction": transaction,
	})
}

func DeleteTransaction(c *gin.Context) {
	userIdRaw, _ := c.Get("user_id")
	userId := uint(userIdRaw.(float64))
	id := c.Param("id")

	result := config.DB.Where("id = ? AND user_id = ?", id, userId).Delete(&models.Transaction{})
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Transaksi tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Transaksi berhasil dihapus"})
}

func GetSummary(c *gin.Context) {
	userIdRaw, _ := c.Get("user_id")
	userId := uint(userIdRaw.(float64))

	var totalIn, totalOut float64
	config.DB.Model(&models.Transaction{}).
		Where("user_id = ? AND type = ?", userId, "pemasukan").
		Select("COALESCE(SUM(amount), 0)").Scan(&totalIn)

	config.DB.Model(&models.Transaction{}).
		Where("user_id = ? AND type = ?", userId, "pengeluaran").
		Select("COALESCE(SUM(amount), 0)").Scan(&totalOut)

	c.JSON(http.StatusOK, gin.H{
		"total_pemasukan":   totalIn,
		"total_pengeluaran": totalOut,
		"saldo":             totalIn - totalOut,
	})
}

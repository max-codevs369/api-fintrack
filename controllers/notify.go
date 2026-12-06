package controllers

import (
	"net/http"
	"strings"

	"go-auth/config"
	"go-auth/models"
	"go-auth/services"

	"github.com/gin-gonic/gin"
)

func PushKey(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"key": services.VapidPublicKey()})
}

func PushSubscribe(c *gin.Context) {
	var in struct {
		Endpoint string `json:"endpoint"`
		Keys     struct {
			P256dh string `json:"p256dh"`
			Auth   string `json:"auth"`
		} `json:"keys"`
	}
	if c.ShouldBindJSON(&in) != nil || !strings.HasPrefix(in.Endpoint, "https://") || len(in.Endpoint) > 1000 || in.Keys.P256dh == "" || in.Keys.Auth == "" {
		fail(c, http.StatusBadRequest, "Langganan notifikasi tidak valid.")
		return
	}
	var sub models.PushSubscription
	if config.DB.Where("endpoint = ?", in.Endpoint).First(&sub).Error == nil {
		config.DB.Model(&sub).Updates(map[string]any{"user_id": uid(c), "p256dh": in.Keys.P256dh, "auth": in.Keys.Auth})
	} else {
		config.DB.Create(&models.PushSubscription{UserId: uid(c), Endpoint: in.Endpoint, P256dh: in.Keys.P256dh, Auth: in.Keys.Auth})
	}
	c.JSON(http.StatusOK, gin.H{"message": "Notifikasi aktif di perangkat ini."})
}

func PushRenew(c *gin.Context) {
	var in struct {
		OldEndpoint string `json:"old_endpoint"`
		Endpoint    string `json:"endpoint"`
		Keys        struct {
			P256dh string `json:"p256dh"`
			Auth   string `json:"auth"`
		} `json:"keys"`
	}
	if c.ShouldBindJSON(&in) != nil || in.OldEndpoint == "" || !strings.HasPrefix(in.Endpoint, "https://") || len(in.Endpoint) > 1000 || in.Keys.P256dh == "" || in.Keys.Auth == "" {
		fail(c, http.StatusBadRequest, "Langganan notifikasi tidak valid.")
		return
	}
	var sub models.PushSubscription
	if config.DB.Where("endpoint = ?", in.OldEndpoint).First(&sub).Error != nil {
		fail(c, http.StatusNotFound, "Langganan lama tidak ditemukan.")
		return
	}
	config.DB.Where("endpoint = ? AND id <> ?", in.Endpoint, sub.Id).Delete(&models.PushSubscription{})
	config.DB.Model(&sub).Updates(map[string]any{"endpoint": in.Endpoint, "p256dh": in.Keys.P256dh, "auth": in.Keys.Auth})
	c.JSON(http.StatusOK, gin.H{"message": "Langganan diperbarui."})
}

func PushUnsubscribe(c *gin.Context) {
	var in struct {
		Endpoint string `json:"endpoint"`
	}
	c.ShouldBindJSON(&in)
	config.DB.Where("user_id = ? AND endpoint = ?", uid(c), in.Endpoint).Delete(&models.PushSubscription{})
	c.JSON(http.StatusOK, gin.H{"message": "Notifikasi dimatikan di perangkat ini."})
}

func PushTest(c *gin.Context) {
	sent := services.SendPush(uid(c), "test", "Notifikasi FinTrack aktif 🎉", "Kamu akan menerima pengingat, peringatan anggaran, dan tagihan di sini.", "/dashboard")
	if sent == 0 {
		fail(c, http.StatusBadRequest, "Belum ada perangkat yang menerima notifikasi. Aktifkan dulu di perangkat ini.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Notifikasi uji terkirim.", "sent": sent})
}

func ListNotifications(c *gin.Context) {
	var items []models.Notification
	config.DB.Where("user_id = ?", uid(c)).Order("id desc").Limit(50).Find(&items)
	var unread int64
	config.DB.Model(&models.Notification{}).Where("user_id = ? AND read = ?", uid(c), false).Count(&unread)
	c.JSON(http.StatusOK, gin.H{"notifications": items, "unread": unread})
}

func ReadNotifications(c *gin.Context) {
	config.DB.Model(&models.Notification{}).Where("user_id = ? AND read = ?", uid(c), false).Update("read", true)
	config.DB.Where("user_id = ? AND id NOT IN (?)", uid(c),
		config.DB.Model(&models.Notification{}).Select("id").Where("user_id = ?", uid(c)).Order("id desc").Limit(100)).Delete(&models.Notification{})
	c.JSON(http.StatusOK, gin.H{"unread": 0})
}

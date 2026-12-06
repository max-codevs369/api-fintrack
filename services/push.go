package services

import (
	"encoding/json"
	"log"

	"go-auth/config"
	"go-auth/models"

	webpush "github.com/SherClockHolmes/webpush-go"
)

var vapidPublic, vapidPrivate string

func InitVapid() {
	var pub, priv models.Setting
	if config.DB.First(&pub, "key = ?", "vapid_public").Error == nil && config.DB.First(&priv, "key = ?", "vapid_private").Error == nil {
		vapidPublic, vapidPrivate = pub.Value, priv.Value
		return
	}
	privateKey, publicKey, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		log.Println("Gagal membuat kunci push:", err)
		return
	}
	config.DB.Save(&models.Setting{Key: "vapid_public", Value: publicKey})
	config.DB.Save(&models.Setting{Key: "vapid_private", Value: privateKey})
	vapidPublic, vapidPrivate = publicKey, privateKey
}

func VapidPublicKey() string {
	return vapidPublic
}

func HasPush(userId uint) bool {
	var n int64
	config.DB.Model(&models.PushSubscription{}).Where("user_id = ?", userId).Count(&n)
	return n > 0
}

func Notify(userId uint, kind, title, body, url string) {
	n := models.Notification{UserId: userId, Kind: kind, Title: title, Body: body, Url: url}
	config.DB.Create(&n)
	SendPush(userId, kind, title, body, url)
}

func SendPush(userId uint, kind, title, body, url string) int {
	if vapidPublic == "" {
		return 0
	}
	var subs []models.PushSubscription
	config.DB.Where("user_id = ?", userId).Find(&subs)
	if len(subs) == 0 {
		return 0
	}
	payload, _ := json.Marshal(map[string]string{"title": title, "body": body, "url": url, "tag": kind})
	sent := 0
	for _, s := range subs {
		resp, err := webpush.SendNotification(payload, &webpush.Subscription{
			Endpoint: s.Endpoint,
			Keys:     webpush.Keys{P256dh: s.P256dh, Auth: s.Auth},
		}, &webpush.Options{
			Subscriber:      config.Env("VAPID_SUBJECT", config.FrontendURL()),
			VAPIDPublicKey:  vapidPublic,
			VAPIDPrivateKey: vapidPrivate,
			TTL:             86400,
			Urgency:         webpush.UrgencyHigh,
		})
		if err != nil {
			log.Printf("push: user %d send failed: %v", userId, err)
			continue
		}
		resp.Body.Close()
		switch {
		case resp.StatusCode == 404 || resp.StatusCode == 410:
			config.DB.Delete(&s)
			log.Printf("push: user %d subscription expired, removed", userId)
		case resp.StatusCode < 300:
			sent++
		default:
			log.Printf("push: user %d rejected with status %d", userId, resp.StatusCode)
		}
	}
	return sent
}

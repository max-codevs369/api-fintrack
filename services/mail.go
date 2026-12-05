package services

import (
	"fmt"
	"html"
	"log"
	"strconv"

	"go-auth/config"

	"gopkg.in/mail.v2"
)

func SendResetEmail(toEmail, name, link string) error {
	user := config.Env("SMTP_USER", config.Setting("smtp_user"))
	if user == "" {
		log.Println("SMTP belum diatur. Link reset:", link)
		return nil
	}
	m := mail.NewMessage()
	from := config.Env("MAIL_FROM", config.Setting("mail_from"))
	if from == "" {
		from = user
	}
	m.SetHeader("From", from)
	m.SetHeader("To", toEmail)
	m.SetHeader("Subject", "Atur ulang kata sandi FinTrack")
	m.SetBody("text/plain", fmt.Sprintf("Halo %s,\n\nBuka link berikut untuk mengatur ulang kata sandi FinTrack kamu (berlaku 15 menit):\n%s\n\nAbaikan email ini jika kamu tidak memintanya.", name, link))
	m.AddAlternative("text/html", fmt.Sprintf(`<div style="font-family:Arial,sans-serif;max-width:520px;margin:0 auto;padding:24px;border:1px solid #e2e8f0;border-radius:16px;color:#0f172a">
<h2 style="margin:0 0 4px;color:#059669">FinTrack Money</h2>
<p>Halo %s,</p>
<p>Kami menerima permintaan untuk mengatur ulang kata sandi akunmu. Abaikan email ini jika kamu tidak memintanya.</p>
<p style="text-align:center;margin:28px 0"><a href="%s" style="background:#10b981;color:#fff;padding:12px 24px;border-radius:10px;text-decoration:none;font-weight:bold">Atur ulang kata sandi</a></p>
<p style="font-size:13px;color:#64748b">Link ini berlaku 15 menit.</p>
</div>`, html.EscapeString(name), html.EscapeString(link)))
	port, _ := strconv.Atoi(config.Env("SMTP_PORT", "587"))
	d := mail.NewDialer(config.Env("SMTP_HOST", "smtp.gmail.com"), port, user, config.Env("SMTP_PASS", config.Setting("smtp_pass")))
	return d.DialAndSend(m)
}

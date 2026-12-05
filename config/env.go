package config

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"os"
	"strings"
)

var JWTSecret []byte

func LoadEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if _, exists := os.LookupEnv(k); !exists {
			os.Setenv(k, v)
		}
	}
}

func Env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func LoadSecrets() {
	if s := Env("JWT_SECRET", ""); len(s) >= 32 {
		JWTSecret = []byte(s)
		return
	}
	if s := Setting("jwt_secret"); len(s) >= 32 {
		JWTSecret = []byte(s)
		return
	}
	secret := ""
	if b, err := os.ReadFile(Env("JWT_SECRET_FILE", ".jwt_secret")); err == nil && len(strings.TrimSpace(string(b))) >= 32 {
		secret = strings.TrimSpace(string(b))
	} else {
		buf := make([]byte, 32)
		rand.Read(buf)
		secret = hex.EncodeToString(buf)
	}
	SaveSetting("jwt_secret", secret)
	JWTSecret = []byte(secret)
}

func FrontendURL() string {
	return strings.TrimRight(Env("FRONTEND_URL", "https://fintrack-money.netlify.app"), "/")
}

func AllowedOrigins() map[string]bool {
	out := map[string]bool{FrontendURL(): true}
	for _, o := range strings.Split(Env("FRONTEND_ORIGINS", ""), ",") {
		if o = strings.TrimRight(strings.TrimSpace(o), "/"); o != "" {
			out[o] = true
		}
	}
	return out
}

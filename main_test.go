package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go-auth/config"
	"go-auth/models"
	"go-auth/services"

	"github.com/gin-gonic/gin"
)

type client struct {
	t     *testing.T
	r     *gin.Engine
	token string
	ip    int
}

func setup(t *testing.T) *client {
	gin.SetMode(gin.TestMode)
	config.JWTSecret = []byte("test-secret-test-secret-test-secret-1234")
	if pg := os.Getenv("TEST_DATABASE_URL"); pg != "" {
		db, err := config.Open(pg)
		if err != nil {
			t.Fatal(err)
		}
		db.Exec("DROP SCHEMA public CASCADE; CREATE SCHEMA public")
		config.ConnectDatabase(pg)
	} else {
		config.ConnectDatabase(filepath.Join(t.TempDir(), "test.db"))
	}
	t.Cleanup(func() {
		if sqlDB, err := config.DB.DB(); err == nil {
			sqlDB.Close()
		}
	})
	return &client{t: t, r: SetupRouter()}
}

func (c *client) do(method, path string, body any) (int, map[string]any) {
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	c.ip++
	req.RemoteAddr = fmt.Sprintf("10.0.%d.%d:1234", c.ip/250, c.ip%250+1)
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	w := httptest.NewRecorder()
	c.r.ServeHTTP(w, req)
	out := map[string]any{}
	json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

func (c *client) register(email string) {
	code, out := c.do("POST", "/register", map[string]string{"name": "Uji", "email": email, "password": "rahasia123"})
	if code != http.StatusCreated {
		c.t.Fatalf("register %d %v", code, out)
	}
	c.token = out["token"].(string)
}

func walletID(t *testing.T, out map[string]any, i int) float64 {
	ws := out["wallets"].([]any)
	return ws[i].(map[string]any)["id"].(float64)
}

func TestAuthFlow(t *testing.T) {
	c := setup(t)
	c.register("Ani@Mail.com")
	if code, _ := c.do("POST", "/register", map[string]string{"name": "X", "email": "ani@mail.com", "password": "rahasia123"}); code != http.StatusConflict {
		t.Fatalf("duplicate email allowed: %d", code)
	}
	c.token = ""
	code, out := c.do("POST", "/login", map[string]string{"email": " ANI@mail.com ", "password": "rahasia123"})
	if code != 200 || out["token"] == nil {
		t.Fatalf("login failed %d %v", code, out)
	}
	c.token = out["token"].(string)
	if code, _ := c.do("GET", "/me", nil); code != 200 {
		t.Fatalf("me %d", code)
	}
	code, out = c.do("POST", "/me/password", map[string]string{"current_password": "rahasia123", "new_password": "rahasiabaru1"})
	if code != 200 {
		t.Fatalf("change password %d %v", code, out)
	}
	old := c.token
	c.token = out["token"].(string)
	if code, _ := c.do("GET", "/me", nil); code != 200 {
		t.Fatalf("new token rejected %d", code)
	}
	c.token = old
	if code, _ := c.do("GET", "/me", nil); code != 401 {
		t.Fatalf("old token still valid after password change: %d", code)
	}
	c.token = "garbage"
	if code, _ := c.do("GET", "/transactions", nil); code != 401 {
		t.Fatalf("garbage token: %d", code)
	}
}

func TestTransactionsAreIsolatedAndEditable(t *testing.T) {
	a := setup(t)
	a.register("a@mail.com")
	_, w := a.do("GET", "/wallets", nil)
	wid := walletID(t, w, 0)
	code, out := a.do("POST", "/transactions", map[string]any{"type": "pengeluaran", "category": "Makanan", "amount": 25000, "date": "2026-12-01", "wallet_id": wid})
	if code != 201 {
		t.Fatalf("create %d %v", code, out)
	}
	id := out["transaction"].(map[string]any)["id"].(float64)
	if code, _ := a.do("POST", "/transactions", map[string]any{"type": "pengeluaran", "amount": -5}); code != 400 {
		t.Fatalf("negative amount accepted")
	}

	b := &client{t: t, r: a.r, ip: 100}
	b.register("b@mail.com")
	if code, _ := b.do("DELETE", fmt.Sprintf("/transactions/%.0f", id), nil); code != 404 {
		t.Fatalf("other user deleted tx: %d", code)
	}
	if code, _ := b.do("POST", "/transactions", map[string]any{"type": "pemasukan", "amount": 1, "wallet_id": wid}); code != 400 {
		t.Fatalf("other user used foreign wallet: %d", code)
	}

	code, out = a.do("PUT", fmt.Sprintf("/transactions/%.0f", id), map[string]any{"type": "pengeluaran", "category": "Transportasi", "amount": 30000, "date": "2026-12-02", "wallet_id": wid})
	if code != 200 || out["transaction"].(map[string]any)["category"] != "Transportasi" {
		t.Fatalf("update %d %v", code, out)
	}
	_, w = a.do("GET", "/wallets", nil)
	if bal := w["wallets"].([]any)[0].(map[string]any)["balance"].(float64); bal != -30000 {
		t.Fatalf("wallet balance %v", bal)
	}
}

func TestTransferExcludedFromSummary(t *testing.T) {
	c := setup(t)
	c.register("t@mail.com")
	_, out := c.do("POST", "/wallets", map[string]any{"name": "Bank", "type": "bank", "initial_balance": 100000})
	w1, w2 := walletID(t, out, 0), walletID(t, out, 1)
	c.do("POST", "/transactions", map[string]any{"type": "pemasukan", "category": "Gaji", "amount": 500000, "wallet_id": w1})
	if code, out := c.do("POST", "/transfers", map[string]any{"from_wallet_id": w1, "to_wallet_id": w2, "amount": 200000}); code != 201 {
		t.Fatalf("transfer %d %v", code, out)
	}
	_, s := c.do("GET", "/summary", nil)
	if s["total_pemasukan"].(float64) != 500000 || s["total_pengeluaran"].(float64) != 0 {
		t.Fatalf("summary counted transfer: %v", s)
	}
	_, w := c.do("GET", "/wallets", nil)
	ws := w["wallets"].([]any)
	if ws[0].(map[string]any)["balance"].(float64) != 300000 || ws[1].(map[string]any)["balance"].(float64) != 300000 {
		t.Fatalf("balances after transfer %v", ws)
	}
	_, list := c.do("GET", "/transactions", nil)
	txs := list["transactions"].([]any)
	var transferID float64
	for _, x := range txs {
		if x.(map[string]any)["transfer_id"] != nil {
			transferID = x.(map[string]any)["id"].(float64)
		}
	}
	c.do("DELETE", fmt.Sprintf("/transactions/%.0f", transferID), nil)
	_, list = c.do("GET", "/transactions", nil)
	if n := len(list["transactions"].([]any)); n != 1 {
		t.Fatalf("transfer pair not deleted together, %d left", n)
	}
}

func TestBudgetAlertsOncePerLevel(t *testing.T) {
	c := setup(t)
	c.register("bud@mail.com")
	c.do("POST", "/budgets", map[string]any{"category": "Makanan", "limit": 100000})
	today := services.Today().Format("2006-01-02")
	for _, amt := range []float64{50000, 35000, 5000, 20000, 10000} {
		c.do("POST", "/transactions", map[string]any{"type": "pengeluaran", "category": "Makanan", "amount": amt, "date": today})
	}
	_, out := c.do("GET", "/notifications", nil)
	if n := len(out["notifications"].([]any)); n != 2 {
		t.Fatalf("expected 2 budget alerts (80%% and 100%%), got %d", n)
	}
	_, b := c.do("GET", "/budgets", nil)
	if spent := b["budgets"].([]any)[0].(map[string]any)["spent"].(float64); spent != 120000 {
		t.Fatalf("spent %v", spent)
	}
}

func TestRecurringAutoCreateAndCatchUp(t *testing.T) {
	c := setup(t)
	c.register("rec@mail.com")
	code, out := c.do("POST", "/recurring", map[string]any{"name": "Netflix", "type": "pengeluaran", "category": "Hiburan", "amount": 54000, "day": 31, "auto_create": true})
	if code != 201 {
		t.Fatalf("create recurring %d %v", code, out)
	}
	var r models.Recurring
	config.DB.First(&r)
	config.DB.Model(&r).Update("next_date", time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC))
	services.ProcessRecurring(time.Date(2026, 3, 10, 9, 0, 0, 0, time.Local))
	var n int64
	config.DB.Model(&models.Transaction{}).Count(&n)
	if n != 2 {
		t.Fatalf("expected Jan 31 + Feb 28 occurrences, got %d", n)
	}
	config.DB.First(&r, r.Id)
	if got := r.NextDate.Format("2006-01-02"); got != "2026-03-31" {
		t.Fatalf("next date %s", got)
	}
	services.ProcessRecurring(time.Date(2026, 3, 10, 12, 0, 0, 0, time.Local))
	config.DB.Model(&models.Transaction{}).Count(&n)
	if n != 2 {
		t.Fatalf("processed twice: %d", n)
	}
}

func TestGoalDepositAndBootstrap(t *testing.T) {
	c := setup(t)
	c.register("goal@mail.com")
	_, out := c.do("POST", "/goals", map[string]any{"name": "Laptop", "target": 1000000})
	gid := out["goals"].([]any)[0].(map[string]any)["id"].(float64)
	c.do("POST", fmt.Sprintf("/goals/%.0f/deposit", gid), map[string]any{"amount": 600000})
	_, out = c.do("POST", fmt.Sprintf("/goals/%.0f/deposit", gid), map[string]any{"amount": 500000})
	g := out["goals"].([]any)[0].(map[string]any)
	if g["saved"].(float64) != 1100000 || g["achieved_at"] == nil {
		t.Fatalf("goal not achieved %v", g)
	}

	var user models.User
	config.DB.First(&user)
	config.DB.Where("user_id = ?", user.Id).Delete(&models.Wallet{})
	config.DB.Create(&models.Transaction{UserId: user.Id, Type: "pemasukan", Category: "Gaji", Amount: 1000, Date: services.Today()})
	_, out = c.do("POST", "/wallets/bootstrap", map[string]any{
		"wallets": []map[string]any{{"name": "Dompet Tunai", "type": "cash", "color": "#10b981", "initial_balance": 5000}, {"name": "BCA", "type": "bank", "color": "#6366f1"}},
		"budgets": []map[string]any{{"category": "Makanan", "limit": 500000}},
	})
	ws := out["wallets"].([]any)
	if len(ws) != 2 || ws[0].(map[string]any)["balance"].(float64) != 6000 {
		t.Fatalf("bootstrap wallets %v", ws)
	}
	_, out = c.do("POST", "/wallets/bootstrap", map[string]any{"wallets": []map[string]any{{"name": "Lagi"}}})
	if len(out["wallets"].([]any)) != 2 {
		t.Fatalf("bootstrap ran twice")
	}
	_, b := c.do("GET", "/budgets", nil)
	if len(b["budgets"].([]any)) != 1 {
		t.Fatalf("budgets not imported")
	}
}

func TestInsights(t *testing.T) {
	c := setup(t)
	c.register("ins@mail.com")
	today := services.Today().Format("2006-01-02")
	c.do("POST", "/transactions", map[string]any{"type": "pemasukan", "category": "Gaji", "amount": 1000000, "date": today})
	c.do("POST", "/transactions", map[string]any{"type": "pengeluaran", "category": "Makanan", "amount": 200000, "date": today})
	code, out := c.do("GET", "/insights", nil)
	if code != 200 || out["savings_rate"].(float64) != 80 || out["streak"].(float64) != 1 {
		t.Fatalf("insights %d %v", code, out)
	}
	if s := out["score"].(float64); s < 0 || s > 100 {
		t.Fatalf("score %v", s)
	}
}

func TestRupiah(t *testing.T) {
	for in, want := range map[float64]string{0: "Rp0", 1500: "Rp1.500", 1250000: "Rp1.250.000", -999: "-Rp999"} {
		if got := services.Rupiah(in); got != want {
			t.Fatalf("Rupiah(%v)=%s want %s", in, got, want)
		}
	}
}

package main

import (
	"net/http"
	"net/url"
	"testing"
	"time"
)

func (app *shopHarness) issueTestCheckoutCode(address string) {
	app.t.Helper()
	_, err := app.rm.GetDB().Exec(`INSERT INTO checkout_codes(email,code_hash,expires_at,attempts,sent_at) VALUES(?,?,?,0,?) ON CONFLICT(email) DO UPDATE SET code_hash=excluded.code_hash, expires_at=excluded.expires_at, attempts=0, sent_at=excluded.sent_at`, address, codeHash(address, "12345678"), time.Now().Unix()+900, time.Now().Unix())
	if err != nil {
		app.t.Fatal(err)
	}
}
func TestCheckoutCodeAndBlockedCustomer(t *testing.T) {
	app := newShopHarness(t)
	client := app.visitor()
	app.addToCart(client, "dzwonek", "", "1")
	data := url.Values{"payment_method": {"bank_transfer"}, "name": {"Jan Test"}, "email": {"jan@example.com"}, "phone": {"500100200"}, "address": {"Długa 1"}, "postcode": {"05-250"}, "city": {"Radzymin"}, "is_adult": {"on"}, "accept_tos": {"on"}, "password": {"haslo12345"}}
	if status, _ := app.post(client, "/checkout/submit", data, true); status != http.StatusForbidden {
		t.Fatalf("missing code: %d", status)
	}
	app.issueTestCheckoutCode("jan@example.com")
	data.Set("email_code", "00000000")
	if status, _ := app.post(client, "/checkout/submit", data, true); status != http.StatusForbidden {
		t.Fatalf("wrong code: %d", status)
	}
	data.Set("email_code", "12345678")
	if status, _ := app.post(client, "/checkout/submit", data, true); status != http.StatusOK {
		t.Fatalf("verified checkout: %d", status)
	}
	if err := app.server.consumeCheckoutCode(t.Context(), "jan@example.com", "12345678"); err == nil {
		t.Fatal("code reused")
	}
	var id string
	if err := app.rm.GetDB().QueryRow(`SELECT id FROM users WHERE email='jan@example.com'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	admin := app.asAdmin()
	if status, _ := app.post(admin, "/admin/user/"+id+"/block", url.Values{"blocked": {"1"}}, false); status != http.StatusSeeOther {
		t.Fatalf("block: %d", status)
	}
	app.issueTestCheckoutCode("jan@example.com")
	if err := app.server.consumeCheckoutCode(t.Context(), "jan@example.com", "12345678"); err == nil {
		t.Fatal("blocked address accepted")
	}
	if status, _ := app.post(admin, "/admin/user/"+id+"/delete", nil, false); status != http.StatusSeeOther {
		t.Fatalf("delete: %d", status)
	}
	var deleted int
	var name string
	if err := app.rm.GetDB().QueryRow(`SELECT is_deleted,name FROM users WHERE id=?`, id).Scan(&deleted, &name); err != nil || deleted != 1 || name != "Usunięty klient" {
		t.Fatalf("deleted account: %d %q %v", deleted, name, err)
	}
}
func TestCustomerValidation(t *testing.T) {
	if validateCustomer("Jan Test", "jan@example.com", "500100200", "Radzymin") != nil {
		t.Fatal("valid customer rejected")
	}
	for _, tc := range []struct{ name, email, phone, address string }{{"chuj", "chuj@chuj.pl", "123", "chuj"}, {"Jan Test", "jan@example.com", "123", "Radzymin"}, {"Jan Test", "invalid", "500100200", "Radzymin"}} {
		if validateCustomer(tc.name, tc.email, tc.phone, tc.address) == nil {
			t.Fatalf("accepted %+v", tc)
		}
	}
}

func TestCheckoutCodeExpiresAndLimitsAttempts(t *testing.T) {
	app := newShopHarness(t)
	ctx := t.Context()
	app.issueTestCheckoutCode("jan@example.com")
	for i := 0; i < 5; i++ {
		if err := app.server.consumeCheckoutCode(ctx, "jan@example.com", "00000000"); err == nil {
			t.Fatal("incorrect code accepted")
		}
	}
	if err := app.server.consumeCheckoutCode(ctx, "jan@example.com", "12345678"); err == nil {
		t.Fatal("code accepted after five failed attempts")
	}
	app.issueTestCheckoutCode("jan@example.com")
	if _, err := app.rm.GetDB().Exec(`UPDATE checkout_codes SET expires_at=? WHERE email=?`, time.Now().Unix()-1, "jan@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := app.server.consumeCheckoutCode(ctx, "jan@example.com", "12345678"); err == nil {
		t.Fatal("expired code accepted")
	}
}

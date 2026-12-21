package main

import (
	"net/http"
	"testing"
)

func TestCargoBranding(t *testing.T) {
	app := newShopHarness(t)
	_, home, _ := app.get(app.visitor(), "/")
	assertContains(t, home, "Cała ekipa", "na pokład!", `href="#oferta"`, `id="oferta"`,
		`href="/product/cargo"`, "/static/brand/logo.svg", "/static/brand/logo-jasne.svg",
		"/static/brand/piknik.webp", `property="og:site_name" content="Cargo Mleczki"`)
	status, _, _ := app.get(app.visitor(), "/admin/branding")
	if status != http.StatusFound {
		t.Fatalf("expected login redirect for a visitor, got %d", status)
	}
	status, panel, _ := app.get(app.asAdmin(), "/admin/branding")
	if status != http.StatusOK {
		t.Fatalf("brand panel returned %d for the admin", status)
	}
	assertContains(t, panel, `download href="/static/brand/logo.png"`, "/static/brand/facebook.jpg",
		"/static/brand/avatar.png", "/static/brand/final-9x16.png", "noindex")
}

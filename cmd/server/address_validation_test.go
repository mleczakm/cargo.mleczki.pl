package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestAddressVerificationRequiresExactAddress(t *testing.T) {
	for _, tc := range []struct {
		name, payload string
		valid         bool
	}{
		{"confirmed", `{"type":"address","returned objects":1,"results":{"1":{"city":"Marki","street":"Generała Władysława Andersa","number":"1","code":"05-270"}}}`, true},
		{"wrong number", `{"type":"address","results":{"1":{"city":"Marki","street":"Andersa","number":"10","code":"05-270"}}}`, false},
		{"wrong city", `{"type":"address","results":{"1":{"city":"Warszawa","street":"Andersa","number":"1","code":"05-270"}}}`, false},
		{"wrong postcode", `{"type":"address","results":{"1":{"city":"Marki","street":"Andersa","number":"1","code":"00-001"}}}`, false},
		{"street only", `{"type":"address","results":{"1":{"city":"Marki","street":"Andersa","number":"","code":"05-270"}}}`, false},
		{"no results", `{"type":"address","returned objects":0,"results":null}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Query().Get("exact_number") != "1" || r.URL.Query().Get("address") != "Marki, Andersa 1" {
					t.Error("invalid request or leaked apartment number")
				}
				_, _ = w.Write([]byte(tc.payload))
			}))
			defer api.Close()
			err := verifyAddressWithGUGiK(t.Context(), api.Client(), api.URL, customerAddress{Street: "Andersa 1/5", PostalCode: "05-270", City: "Marki"})
			if (err == nil) != tc.valid {
				t.Fatalf("verification: %v", err)
			}
		})
	}
}
func TestCheckoutRejectsUnconfirmedAddress(t *testing.T) {
	app := newShopHarness(t)
	app.server.addressVerifier = func(context.Context, customerAddress) error { return errAddressUnconfirmed }
	client := app.visitor()
	app.addToCart(client, "dzwonek", "", "1")
	app.issueTestCheckoutCode("jan@example.com")
	values := url.Values{"payment_method": {"bank_transfer"}, "name": {"Jan Test"}, "email": {"jan@example.com"}, "phone": {"500100200"}, "address": {"Długa 1"}, "postcode": {"05-250"}, "city": {"Radzymin"}, "is_adult": {"on"}, "accept_tos": {"on"}, "password": {"haslo12345"}, "email_code": {"12345678"}}
	if status, _ := app.post(client, "/checkout/submit", values, true); status != http.StatusUnprocessableEntity {
		t.Fatalf("invalid address: %d", status)
	}
	if level := app.level("dzwonek"); level.Reserved != 0 {
		t.Fatalf("stock reserved: %+v", level)
	}
	orders, err := app.rm.GetAllOrders()
	if err != nil || len(orders) != 0 {
		t.Fatalf("orders created: %+v %v", orders, err)
	}
}
func TestUnavailableAddressServiceFailsClosed(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer api.Close()
	if err := verifyAddressWithGUGiK(t.Context(), api.Client(), api.URL, customerAddress{Street: "Andersa 1", PostalCode: "05-270", City: "Marki"}); err == nil || errors.Is(err, errAddressUnconfirmed) {
		t.Fatalf("unexpected result: %v", err)
	}
}

func TestCheckoutContinuesWhenAddressServiceUnavailable(t *testing.T) {
	app := newShopHarness(t)
	app.server.addressVerifier = func(context.Context, customerAddress) error { return errors.New("service unavailable") }
	client := app.visitor()
	app.addToCart(client, "dzwonek", "", "1")
	_, _, id := app.checkout(client, "cash_pickup")
	if id == "" {
		t.Fatal("checkout failed during outage")
	}
	order, err := app.rm.GetOrderDetail(id)
	if err != nil || !order.AddressUnverified {
		t.Fatalf("missing manual check flag: %+v %v", order, err)
	}
	admin := app.asAdmin()
	_, page, _ := app.get(admin, "/admin/order/"+id)
	assertContains(t, page, "Adres klienta wymaga ręcznego sprawdzenia", "Długa 1, 05-250 Radzymin")
	_, panel, _ := app.get(admin, "/admin")
	assertContains(t, panel, "Adres wymaga ręcznej weryfikacji")
}

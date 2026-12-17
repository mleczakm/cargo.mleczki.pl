package main

import (
	"net/http"
	"net/url"
	"testing"

	"cargo.mleczki.pl/internal/shipping"
)

func TestAdminDeleteOrderReleasesReservationsAndHidesOrder(t *testing.T) {
	app := newShopHarness(t)
	customer := app.visitor()
	app.addToCart(customer, "dzwonek", "", "1")
	_, _, id := app.checkout(customer, "bank_transfer")
	if id == "" {
		t.Fatal("checkout failed")
	}
	if level := app.level("dzwonek"); level.Reserved != 1 {
		t.Fatalf("stock not held: %+v", level)
	}
	if status, _ := app.post(customer, "/admin/order/"+id+"/delete", nil, false); status == http.StatusSeeOther {
		t.Fatal("non-admin deleted order")
	}
	admin := app.asAdmin()
	if status, _ := app.post(admin, "/admin/order/"+id+"/delete", nil, false); status != http.StatusSeeOther {
		t.Fatalf("delete: %d", status)
	}
	if level := app.level("dzwonek"); level.Reserved != 0 || level.OnHand != 3 {
		t.Fatalf("stock after deletion: %+v", level)
	}
	if status, _, _ := app.get(admin, "/admin/order/"+id); status != http.StatusNotFound {
		t.Fatalf("deleted order detail: %d", status)
	}
	if status, _, _ := app.get(customer, "/payment/"+id); status != http.StatusNotFound {
		t.Fatalf("deleted payment: %d", status)
	}
	orders, err := app.rm.GetAllOrders()
	if err != nil {
		t.Fatal(err)
	}
	for _, order := range orders {
		if order["ID"] == id {
			t.Fatal("deleted order visible")
		}
	}
	events, err := app.server.eventStore.GetEvents(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) < 2 || events[len(events)-1].EventType != "OrderDeleted" {
		t.Fatalf("missing deletion event: %+v", events)
	}
}

func TestAdminDeleteOrderRejectsActiveShipment(t *testing.T) {
	app := newShopHarness(t)
	customer := app.visitor()
	app.addToCart(customer, "dzwonek", "", "1")
	_, _, id := app.checkout(customer, "bank_transfer")
	if id == "" {
		t.Fatal("checkout failed")
	}
	_, err := app.rm.Shipments().Insert(t.Context(), shipping.Shipment{OrderID: id, Carrier: "test", ExternalNumber: "parcel", StatusCode: "N"})
	if err != nil {
		t.Fatal(err)
	}
	admin := app.asAdmin()
	if status, _ := app.post(admin, "/admin/order/"+id+"/delete", url.Values{}, false); status != http.StatusConflict {
		t.Fatalf("active shipment: %d", status)
	}
	if level := app.level("dzwonek"); level.Reserved != 1 {
		t.Fatalf("reservation released: %+v", level)
	}
}

func TestAdminDeleteOrderFreesRentalDates(t *testing.T) {
	app := newShopHarness(t)
	client := app.visitor()
	status, _ := app.addRental(client, url.Values{"product_id": {"cargo"}, "start_date": {"2099-06-10"}, "end_date": {"2099-06-11"}})
	if status != http.StatusFound {
		t.Fatalf("add rental: %d", status)
	}
	_, _, id := app.checkout(client, "cash_pickup")
	if id == "" {
		t.Fatal("checkout failed")
	}
	var count int
	if err := app.rm.GetDB().QueryRow(`SELECT COUNT(*) FROM product_bookings WHERE order_id=?`, id).Scan(&count); err != nil || count != 2 {
		t.Fatalf("booking count: %d, %v", count, err)
	}
	admin := app.asAdmin()
	if status, _ := app.post(admin, "/admin/order/"+id+"/delete", nil, false); status != http.StatusSeeOther {
		t.Fatalf("delete: %d", status)
	}
	if err := app.rm.GetDB().QueryRow(`SELECT COUNT(*) FROM product_bookings WHERE order_id=?`, id).Scan(&count); err != nil || count != 0 {
		t.Fatalf("remaining bookings: %d, %v", count, err)
	}
}

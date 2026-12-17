package main

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"cargo.mleczki.pl/internal/domain"
	"cargo.mleczki.pl/internal/eventstore"
)

// handleAdminOrderDelete removes the order from operational views while keeping
// the event history and any financial or shipment records for audit purposes.
func (s *Server) handleAdminOrderDelete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if _, err := s.readModels.GetOrderDetail(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "Nie można odczytać zamówienia.", http.StatusInternalServerError)
		return
	}
	shipments, err := s.shipments().ForOrder(r.Context(), id)
	if err != nil {
		http.Error(w, "Nie można odczytać przesyłek.", http.StatusInternalServerError)
		return
	}
	for _, shipment := range shipments {
		if shipment.Tracked() {
			http.Error(w, "Najpierw anuluj aktywną przesyłkę lub zaczekaj na jej zakończenie.", http.StatusConflict)
			return
		}
	}
	event, err := eventstore.ToEvent(id, "order", &domain.OrderDeletedEvent{OrderID: id, Timestamp: time.Now().UTC()}, 0)
	if err != nil {
		http.Error(w, "Nie można usunąć zamówienia.", http.StatusInternalServerError)
		return
	}
	if err = s.eventStore.Save(r.Context(), event); err != nil {
		log.Printf("Failed to record order deletion: %v", err)
		http.Error(w, "Nie można usunąć zamówienia.", http.StatusInternalServerError)
		return
	}
	if err = s.projector.Run(r.Context()); err != nil {
		log.Printf("Failed to project order deletion: %v", err)
		http.Error(w, "Usunięcie oczekuje na przetworzenie. Odśwież stronę później.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin#orders", http.StatusSeeOther)
}

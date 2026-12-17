package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/go-chi/chi/v5"

	"cargo.mleczki.pl/internal/email"
)

const retryLater = "Spróbuj później."

var offensiveWord = regexp.MustCompile(`(?i)(^|[^\pL])(?:chuj|kurwa|pizda|pierdol|jebac|jebać)([^\pL]|$)`)

func validEmail(s string) bool {
	a, err := mail.ParseAddress(s)
	return err == nil && a.Address == s && len(s) <= 254 && strings.Contains(strings.Split(s, "@")[1], ".")
}
func validateCustomer(name, addressEmail, phone, address string) error {
	if !validEmail(addressEmail) || len(strings.Fields(name)) < 2 || len([]rune(address)) < 6 || len(name) > 150 || len(address) > 300 {
		return fmt.Errorf("invalid data")
	}
	digits := 0
	for _, c := range phone {
		if unicode.IsDigit(c) {
			digits++
		} else if !strings.ContainsRune("+ -()", c) {
			return fmt.Errorf("invalid phone")
		}
	}
	if digits < 9 || digits > 15 || offensiveWord.MatchString(name+" "+addressEmail+" "+address) {
		return fmt.Errorf("invalid data")
	}
	return nil
}
func codeHash(emailAddress, code string) string {
	h := sha256.Sum256([]byte(emailAddress + ":" + code))
	return hex.EncodeToString(h[:])
}
func (s *Server) handleSendCheckoutCode(w http.ResponseWriter, r *http.Request) {
	address := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	if !validEmail(address) || offensiveWord.MatchString(address) {
		http.Error(w, "Podaj poprawny adres e-mail.", 400)
		return
	}
	if s.mailer == nil || !s.mailer.Configured() {
		http.Error(w, "Wysyłka wiadomości jest obecnie niedostępna. Spróbuj później.", 503)
		return
	}
	code, status, message := s.issueCheckoutCode(r.Context(), r.RemoteAddr, address)
	if status != 0 {
		http.Error(w, message, status)
		return
	}
	ctx := r.Context()
	body := fmt.Sprintf("<p>Twój kod do potwierdzenia adresu e-mail przy składaniu zamówienia:</p><p><strong>%s</strong></p><p>Kod jest ważny 15 minut. Jeśli nie składasz zamówienia, zignoruj tę wiadomość.</p>", code)
	if err := s.mailer.SendEmail(ctx, email.DefaultSender(), []email.EmailRecipient{{Email: address}}, "Kod potwierdzający zamówienie", body); err != nil {
		http.Error(w, "Nie udało się wysłać kodu. Spróbuj ponownie za minutę.", 503)
		return
	}
	fmt.Fprint(w, "Kod wysłano. Sprawdź skrzynkę e-mail, także folder spam.")
}

// issueCheckoutCode records rate limits and generates a one-time code.
func (s *Server) issueCheckoutCode(ctx context.Context, remoteAddr, address string) (string, int, string) {
	db := s.readModels.GetDB()
	now := time.Now().Unix()
	ip, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		ip = remoteAddr
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return "", 500, retryLater
	}
	defer func() { _ = tx.Rollback() }()
	if status, message := checkCheckoutCodeRate(ctx, tx, ip, address, now); status != 0 {
		return "", status, message
	}
	n, err := rand.Int(rand.Reader, big.NewInt(100000000))
	if err != nil {
		return "", 500, retryLater
	}
	code := fmt.Sprintf("%08d", n.Int64())
	_, err = tx.ExecContext(ctx, `INSERT INTO checkout_codes(email,code_hash,expires_at,attempts,sent_at) VALUES(?,?,?,0,?) ON CONFLICT(email) DO UPDATE SET code_hash=excluded.code_hash, expires_at=excluded.expires_at, attempts=0, sent_at=excluded.sent_at`, address, codeHash(address, code), now+900, now)
	if err == nil {
		_, err = tx.ExecContext(ctx, `INSERT INTO checkout_code_requests(ip,requested_at) VALUES(?,?)`, ip, now)
	}
	if err != nil || tx.Commit() != nil {
		return "", 500, retryLater
	}
	return code, 0, ""
}
func checkCheckoutCodeRate(ctx context.Context, tx *sql.Tx, ip, address string, now int64) (int, string) {
	_, err := tx.ExecContext(ctx, `DELETE FROM checkout_code_requests WHERE requested_at < ?`, now-3600)
	if err != nil {
		return 500, retryLater
	}
	var count int
	err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM checkout_code_requests WHERE ip = ?`, ip).Scan(&count)
	if err != nil {
		return 500, retryLater
	}
	if count >= 20 {
		return 429, "Zbyt wiele prób. Spróbuj później."
	}
	var sent int64
	err = tx.QueryRowContext(ctx, `SELECT sent_at FROM checkout_codes WHERE email = ?`, address).Scan(&sent)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 500, retryLater
	}
	if err == nil && sent > now-60 {
		return 429, "Odczekaj minutę przed wysłaniem kolejnego kodu."
	}
	return 0, ""
}
func (s *Server) consumeCheckoutCode(ctx context.Context, address, code string) error {
	db := s.readModels.GetDB()
	var blocked bool
	if err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE lower(email)=? AND (is_blocked=1 OR is_deleted=1))`, address).Scan(&blocked); err != nil || blocked {
		return fmt.Errorf("unavailable")
	}
	// An atomic update both limits guesses and consumes a successful code.
	var matched int
	err := db.QueryRowContext(ctx, `UPDATE checkout_codes SET attempts = CASE WHEN code_hash = ? THEN 5 ELSE attempts + 1 END WHERE email = ? AND expires_at >= ? AND attempts < 5 RETURNING CASE WHEN code_hash = ? THEN 1 ELSE 0 END`, codeHash(address, code), address, time.Now().Unix(), codeHash(address, code)).Scan(&matched)
	if err != nil || matched != 1 {
		return fmt.Errorf("invalid code")
	}
	return nil
}
func (s *Server) handleAdminBlockUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	db := s.readModels.GetDB()
	blocked := r.FormValue("blocked") == "1"
	tx, err := db.BeginTx(r.Context(), nil)
	if err != nil {
		http.Error(w, "Błąd bazy danych", 500)
		return
	}
	defer func() { _ = tx.Rollback() }()
	result, err := tx.ExecContext(r.Context(), `UPDATE users SET is_blocked=? WHERE id=? AND is_admin=0 AND is_deleted=0`, blocked, id)
	if err != nil {
		http.Error(w, "Błąd bazy danych", 500)
		return
	}
	n, _ := result.RowsAffected()
	if n != 1 {
		http.Error(w, "Nie można zmienić statusu tego konta", 400)
		return
	}
	if blocked {
		if _, err = tx.ExecContext(r.Context(), `DELETE FROM user_sessions WHERE user_id=?`, id); err != nil {
			http.Error(w, "Błąd bazy danych", 500)
			return
		}
	}
	if tx.Commit() != nil {
		http.Error(w, "Błąd bazy danych", 500)
		return
	}
	http.Redirect(w, r, "/admin#users", http.StatusSeeOther)
}
func (s *Server) handleAdminDeleteUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	db := s.readModels.GetDB()
	ctx := r.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		http.Error(w, "Błąd bazy danych", 500)
		return
	}
	defer func() { _ = tx.Rollback() }()
	// Keep the order's customer reference, but remove the account's identifying details.
	result, err := tx.ExecContext(ctx, `UPDATE users SET email='deleted+' || id || '@invalid.local', name='Usunięty klient', phone='', address='', password_hash='', is_deleted=1 WHERE id=? AND is_admin=0 AND is_deleted=0`, id)
	if err != nil {
		http.Error(w, "Błąd bazy danych", 500)
		return
	}
	n, _ := result.RowsAffected()
	if n != 1 {
		http.Error(w, "Nie można usunąć tego konta", 400)
		return
	}
	for _, q := range []string{`DELETE FROM user_sessions WHERE user_id=?`, `DELETE FROM password_reset_tokens WHERE user_id=?`, `DELETE FROM push_subscriptions WHERE user_id=?`} {
		if _, err = tx.ExecContext(ctx, q, id); err != nil {
			http.Error(w, "Błąd bazy danych", 500)
			return
		}
	}
	if tx.Commit() != nil {
		http.Error(w, "Błąd bazy danych", 500)
		return
	}
	http.Redirect(w, r, "/admin#users", http.StatusSeeOther)
}

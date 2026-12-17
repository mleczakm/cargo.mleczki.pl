package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"

	postaladdress "github.com/Boostport/address"
)

var streetAddressPattern = regexp.MustCompile(`^(.+?)\s+([0-9]+[\pL]?(?:-[0-9]+[\pL]?)?)(?:/[^\s]+)?$`)
var errAddressUnconfirmed = errors.New("address not confirmed")

type customerAddress struct{ Street, PostalCode, City string }
type addressVerifier func(context.Context, customerAddress) error

func checkoutAddress(r *http.Request) (customerAddress, error) {
	address := customerAddress{Street: strings.TrimSpace(r.FormValue("address")), PostalCode: strings.TrimSpace(r.FormValue("postcode")), City: strings.TrimSpace(r.FormValue("city"))}
	if len(address.Street) > 200 || !streetAddressPattern.MatchString(address.Street) || len([]rune(address.City)) < 2 || len(address.City) > 100 {
		return address, errAddressUnconfirmed
	}
	if _, err := postaladdress.NewValid(postaladdress.WithCountry("PL"), postaladdress.WithStreetAddress([]string{address.Street}), postaladdress.WithLocality(address.City), postaladdress.WithPostCode(address.PostalCode)); err != nil {
		return address, errAddressUnconfirmed
	}
	return address, nil
}

// gugikAddressVerifier checks Polish addresses against the public GUGiK UUG.
func gugikAddressVerifier(ctx context.Context, address customerAddress) error {
	return verifyAddressWithGUGiK(ctx, &http.Client{Timeout: 8 * time.Second}, "https://services.gugik.gov.pl/uug", address)
}
func normalizeAddressPart(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " ")
}
func verifyAddressWithGUGiK(ctx context.Context, client *http.Client, endpoint string, address customerAddress) error {
	parts := streetAddressPattern.FindStringSubmatch(address.Street)
	if len(parts) != 3 {
		return errAddressUnconfirmed
	}
	endpointURL, err := url.Parse(endpoint)
	if err != nil {
		return errors.New("invalid address service configuration")
	}
	query := endpointURL.Query()
	query.Set("request", "GetAddress")
	query.Set("address", address.City+", "+parts[1]+" "+parts[2])
	query.Set("accuracy", "1")
	query.Set("exact_number", "1")
	endpointURL.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpointURL.String(), nil)
	if err != nil {
		return errors.New("cannot build address lookup")
	}
	res, err := client.Do(req)
	if err != nil {
		return errors.New("address service unavailable")
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("address service returned status %d", res.StatusCode)
	}
	var result struct {
		Type    string                `json:"type"`
		Results map[string]gugikMatch `json:"results"`
	}
	if err = json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&result); err != nil || result.Type != "address" {
		return errors.New("address service returned invalid response")
	}
	for _, match := range result.Results {
		if matchesAddress(match, address, parts[1], parts[2]) {
			return nil
		}
	}
	return errAddressUnconfirmed
}

type gugikMatch struct {
	City   string `json:"city"`
	Street string `json:"street"`
	Number string `json:"number"`
	Code   string `json:"code"`
}

func matchesAddress(match gugikMatch, address customerAddress, streetName, number string) bool {
	street := normalizeAddressPart(streetName)
	candidate := normalizeAddressPart(match.Street)
	sameStreet := street != "" && (strings.Contains(" "+candidate+" ", " "+street+" ") || (candidate == "" && street == normalizeAddressPart(match.City)))
	return sameStreet && normalizeAddressPart(match.City) == normalizeAddressPart(address.City) && normalizeAddressPart(match.Number) == normalizeAddressPart(number) && match.Code == address.PostalCode
}

// verifyCheckoutIdentity confirms email possession before contacting the address service.
type checkoutIdentity struct {
	Address           string
	AddressUnverified bool
}

func (s *Server) verifyCheckoutIdentity(w http.ResponseWriter, r *http.Request, email string) (checkoutIdentity, bool) {
	address, err := checkoutAddress(r)
	if err != nil {
		http.Error(w, "Podaj ulicę i numer, kod pocztowy oraz miejscowość.", http.StatusBadRequest)
		return checkoutIdentity{}, false
	}
	if err := s.consumeCheckoutCode(r.Context(), email, r.FormValue("email_code")); err != nil {
		http.Error(w, "Kod jest nieprawidłowy, wygasł lub konto jest zablokowane. Wyślij nowy kod.", http.StatusForbidden)
		return checkoutIdentity{}, false
	}
	verifier := s.addressVerifier
	if verifier == nil {
		verifier = gugikAddressVerifier
	}
	if err := verifier(r.Context(), address); err != nil {
		if errors.Is(err, errAddressUnconfirmed) {
			http.Error(w, "Nie udało się potwierdzić adresu. Sprawdź dane i wyślij nowy kod e-mail.", http.StatusUnprocessableEntity)
			return checkoutIdentity{}, false
		}
		return checkoutIdentity{Address: address.Street + ", " + address.PostalCode + " " + address.City, AddressUnverified: true}, true
	}
	return checkoutIdentity{Address: address.Street + ", " + address.PostalCode + " " + address.City}, true
}

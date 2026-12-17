# cargo.mleczki.pl

Aplikacja do rezerwacji sprzętu rowerowego i sprzedaży akcesoriów. Zawiera też blog oraz panel administracyjny.

## Uruchomienie lokalne

Wymagane są Go 1.26.4 lub nowsze oraz kompilator C do obsługi SQLite przez CGO.

W katalogu głównym projektu uruchom `go run ./cmd/server`, a następnie otwórz [localhost:8080](http://localhost:8080). Serwer automatycznie tworzy bazy SQLite w katalogu `db/`.

Testy Go uruchom poleceniem `go test -race ./...`.

## Zarządzanie treścią

Produkty do wypożyczenia, asortyment sklepu i wpisy na blogu są zapisane w plikach Markdown.

- [Sprzęt do wypożyczenia](data/products/)
- [Sklep](docs/shop.md) — `data/shop/`
- [Blog](docs/blog.md) — `data/articles/`

Projekt prywatny.

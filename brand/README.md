# Cargo Mleczki

**Cała ekipa na pokład!** Wypożyczalnia rowerów i przyczepek w Radzyminie.

![Cargo Mleczki](../web/static/brand/logo.svg)

## Gotowe pliki

Po wdrożeniu materiały do pobrania są też w [panelu administratora](https://cargo.mleczki.pl/admin/branding).

| Zastosowanie | Pliki |
| --- | --- |
| Jasne tło | [Logo SVG](../web/static/brand/logo.svg) · [PNG z przezroczystością](../web/static/brand/logo.png) · [Znak](../web/static/brand/znak.svg) |
| Ciemne tło | [Logo SVG](../web/static/brand/logo-jasne.svg) · [PNG z przezroczystością](../web/static/brand/logo-jasne.png) · [Znak](../web/static/brand/znak-jasny.svg) |
| Druk jednokolorowy | [Czarny znak SVG](../web/static/brand/mono.svg) |
| Facebook i Profil Firmy w Google | [Awatar 1080 × 1080](../web/static/brand/avatar.png) · [Oryginalne zdjęcie do Map](../data/images/products/20250828_183209.jpg) |
| Facebook | [Okładka 1980 × 792](../web/static/brand/facebook.jpg) · [Post 1080 × 1350](../web/static/brand/post.jpg) |
| Materiały bez napisów | [Ilustracja](../web/static/brand/radzymin.webp) · [Wizualizacja piknikowa](../web/static/brand/piknik.webp) |
| Zakończenie rolki | [PNG 1080 × 1920](../web/static/brand/final-9x16.png) · [SVG](final-9x16.svg) |
| Zakończenie filmu | [PNG 1920 × 1080](../web/static/brand/final-16x9.png) · [SVG](final-16x9.svg) |
| Podpis w rogu filmu | [PNG z przezroczystością](../web/static/brand/podpis.png) |

![Ruszamy z Radzymina](../web/static/brand/facebook.jpg)

## Jak korzystać ze znaku

Zostaw dookoła logo odstęp co najmniej równy promieniowi tylnego koła. Gdy napis robi się nieczytelny, użyj samego roweru ze słońcem. Awatar można przyciąć do koła. W nagłówkach używamy Nunito Black 900, w opisach i formularzach Inter. Napis w logo jest zapisany jako krzywe i nie wymaga instalacji czcionki.

| Kolor | HEX | Zastosowanie |
| --- | --- | --- |
| Zieleń | `#064E3B` | Znak, tekst, tło planszy końcowej |
| Krem | `#FFF6E5` | Jasne tło i tekst na zieleni |
| Żółty | `#FFCB21` | Słońce, podkreślenie i przycisk z ciemnym napisem |
| Mięta | `#B7DEC1` | Niebo i dalszy plan ilustracji |

**Opis profilu**
W Radzyminie wypożyczysz u nas elektryczny rower cargo, tandem i przyczepki rowerowe. Wybierz sprzęt i sprawdź wolny termin na cargo.mleczki.pl.

**Tekst do posta**
Kto pakuje koc, a kto wybiera miejsce na piknik? Zabierzcie całą ekipę na przejażdżkę elektrycznym cargo. Start w Radzyminie. Sprawdźcie wolny termin na https://cargo.mleczki.pl/product/cargo.

Do galerii w Mapach użyj oryginalnego zdjęcia. Ilustracja nawiązuje do [sekcji Rowerzysta](https://mleczki.pl/). Wizualizację piknikową wygenerowano na podstawie zdjęcia z repozytorium. Kask i koc są rekwizytami. Osoby ze storyboardu są wygenerowane.

## Kolejne wydania

[Generator](export.cjs) zawiera geometrię znaku, napisy i układ plansz. W plikach SVG grupy `rower` i `slonce` można animować osobno. Do kolejnej kampanii zmień teksty i odniesienia do zdjęć w funkcji `campaigns()`. Po zmianie sprawdź długość wierszy i kadr na telefonie. Źródłem do generowania jest lokalny podzbiór [Nunito](https://github.com/google/fonts/tree/main/ofl/nunito) na [licencji OFL](../web/static/brand/OFL.txt).

W katalogu głównym repozytorium z Node.js 24 uruchom poniższe polecenia. Generator nadpisuje eksporty, ikony aplikacji oraz dwa znaki osadzane w podglądach linków Go.

```sh
npm install --prefix brand --no-save --package-lock=false sharp@0.35.6 opentype.js@1.3.4
node brand/export.cjs
git diff --stat
```

[Wstępna plansza kierunku A+B](koncepcja/strona-i-profile.webp) pokazuje założenia projektowe. Przy publikacji korzystaj z plików w tabeli.

## Rolka 15 s · Piknik

![Cztery kadry rolki od pakowania koca do planszy końcowej](koncepcja/rolka-15s.webp)

| Czas | Obraz i ruch kamery | Dźwięk |
| --- | --- | --- |
| 0–3 s | Dłoń wkłada żółty koc w kratkę do skrzyni stojącego roweru. Krótki najazd na tkaninę. | Szelest koca. Dziecko pyta „Jedziemy?” |
| 3–6 s | Cięcie z żółtego koca na kask. Dziecko siedzi przypięte w skrzyni i patrzy w górę na rodzica. | Rodzic odpowiada „No pewnie!” |
| 6–12 s | Kamera jedzie równolegle. Rower mija drzewo, za którym odsłania się rysunkowa panorama z dwiema wieżami. | Dzwonek, potem szum opon. Lektor „Wypożycz rower cargo w Radzyminie.” |
| 12–15 s | Słońce z ilustracji zajmuje miejsce nad skrzynią w znaku. Nieruchome hasło „Cała ekipa na pokład!” oraz adres **cargo.mleczki.pl**. | Lektor „Sprawdź termin na cargo.mleczki.pl”. |

### Wzorzec do generowania następnych ujęć

Generuj osobno każde ujęcie w pionie 9∶16. Połącz poniższy opis z jednym wierszem scenariusza z kolumny „Obraz i ruch kamery”. Do kolejnych ujęć dołącz tę samą referencję postaci i [zdjęcie modelu](../data/images/products/UA_Family_Black_Front_Ketting.png).

> Naturalna scena rodzinnej wycieczki w Radzyminie, ciepłe popołudniowe światło między drzewami. Czarny Urban Arrow Family, dwa koła w jednej linii, mniejsze koło z przodu, głęboka czarna skrzynia między kierownicą a przednim kołem. Dorosła rowerzystka w żółtej kurtce i białym kasku. Dziecko w żółtym kasku z zapiętym paskiem siedzi przypięte pasami w skrzyni. Zachowaj te same osoby, ubrania, rower i kierunek światła. Podczas jazdy ruch od lewej do prawej, obie dłonie na kierownicy, koła obracają się zgodnie z ruchem roweru. Bez napisów, znaków graficznych ani dodatkowych kół. Główny motyw w środku kadru.

W montażu dodaj ilustrację, zatwierdzone logo, napisy i głos. Przed publikacją sprawdź geometrię ramy, mocowanie pasów i zgodność pokazanych dodatków z ofertą. Koc i kask są rekwizytami. W zdjęciach dokumentujących ofertę wykorzystaj oryginalne fotografie.

**Kolejny odcinek „Po drodze na lody”** może zacząć się od żółtego dzwonka. Dziecko wybiera smak, a po przejeździe przez park żółta gałka lodów przechodzi w słońce nad skrzynią.

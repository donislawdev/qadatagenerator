---
translatedFrom: 66b173c225379616318fad6890345c6524a23368
title: Generatory
seoTitle: "Generatory: PESEL, NIP, REGON, IBAN, VIN, ISBN i inne"
description: "Czym QA Data Generator wypełnia kolumny: PESEL, NIP, REGON, KRS, IBAN, imiona, miejsca, e-maile, hasła, UUID, karty testowe, kody walut i krajów, SKU i ISBN."
lead: "Generator wypełnia kolumnę. Przepis wskazuje go kluczem `generator:`, a `qadg quick` wypisuje jego wartości bez przepisu."
---

## Wszystkie generatory

Generatory stoją w tych samych grupach co na ekranie Quick value w oknie. Każda karta mówi to, co wypisuje dla niego `qadg help <generator>`: co daje, czy wartość może należeć do kogoś, jak się ją zapisuje, które flagi `qadg quick` ją zmieniają, oraz komendę z wartością, którą wypisuje. Zdania na kartach są zdaniami programu, więc zostają po angielsku.

{{< generators >}}

`qadg help generators` wypisuje te same generatory prosto z programu, w jednej tabeli i po angielsku, a `qadg help pesel` wypisuje kartę jednego z nich.

## Wartości, które zgadzają się ze sobą

- **Ludzie.** Imiona i nazwiska mogą iść za kolumną płci dzięki `first_name matches: [gender]`.
- **Miejsca.** W `en-US` miasto, jego stan i kod ZIP pasują do siebie. W `pl-PL` miejscowość i województwo są losowane osobno, a kodów pocztowych jeszcze nie ma.
- **PESEL.** Numer PESEL niesie tę samą datę urodzenia i płeć co kolumny obok niego.
- **Adresy e-mail.** Adres powstaje z imienia i nazwiska z tego samego wiersza, bez dodatkowej reguły: wiersz z Adamem Małyszkiem dostaje adres w rodzaju `amalyszek@example.org`. Wiersz bez tych kolumn dostaje imię i nazwisko wylosowane dla samego adresu.
- **Kody bezpieczeństwa kart.** Kod ma tyle cyfr, ile wymaga karta z tego samego wiersza, bez dodatkowej reguły: cztery obok numeru American Express i trzy obok każdego innego.

## Cyfry kontrolne i numery testowe

Każdy identyfikator, który ma cyfrę kontrolną, ma ją poprawną. Numery kart to wyłącznie numery testowe publikowane przez operatorów płatności, nigdy numer wymyślony tak, żeby przeszedł cyfrę kontrolną. Numery SSN zaczynają się od 666, czyli od obszaru, którego nigdy się nie przydziela, więc wygenerowany SSN nie może należeć do nikogo. Aplikacja, która sprawdza obszar, odrzuci je, także w poprawnych wierszach. [Identyfikatory](/identifiers/) opisują każdą cyfrę kontrolną i to, które numery mogą pokryć się z prawdziwymi.

## Numery KRS

Numery Krajowego Rejestru Sądowego (`krs`) mają dziesięć cyfr razem z zerami na początku, na przykład `0009669577`. Importuj tę kolumnę jako tekst, bo odczytana jako liczba traci te zera. Numer nie ma cyfry kontrolnej, więc aplikacja może sprawdzić tylko jego długość i to, czy składa się z samych cyfr, a o resztę musi zapytać rejestr. Rejestr nadaje numery po kolei i 18 grudnia 2026 doszedł do `0001286592`. Program losuje od `0005000000` do `0009999999`, więc wygenerowany numer nie należy dziś do żadnej firmy, a wyszukiwanie w rejestrze niczego pod nim nie znajdzie.

## Karty płatnicze

Numery kart (`card`) mają 16 cyfr, a w American Express 15. Żeby losować numery jednej marki, podaj `brand:` w przepisie albo `--brand` przy `qadg quick`: `visa`, `mastercard`, `amex`, `discover`, `jcb` lub `unionpay`. Żeby zapisać cyfry w grupach, tak jak na karcie, podaj `grouping: spaces`, co daje `3782 822463 10005`, albo `grouping: hyphens`, czyli łączniki zamiast spacji. Na ekranie Quick value oba ustawienia to listy obok wybranego generatora.

Kody bezpieczeństwa (`card_cvc`), nazywane też CVV albo CID, mają cztery cyfry w American Express i trzy w każdej innej marce. W tabeli z kolumną `card` każdy kod idzie za kartą ze swojego wiersza. Bez takiej kolumny idzie za `brand:`, a gdy marki też nie podasz, ma trzy cyfry. Kod może zaczynać się od 0, więc importuj tę kolumnę jako tekst: odczytany jako liczba `072` zamienia się w `72`. Kody są losowe. Stripe i Checkout.com piszą, że z ich kartami testowymi działa dowolny kod o właściwej długości, ale Adyen podaje przy swoich jeden stały kod, więc formularz połączony z Adyen może te odrzucić.

Daty ważności (`card_expiry`) to miesiąc i rok, na przykład `03/31`. Lata są od 2030 do 2039, a `first_year:` i `last_year:` przesuwają ten zakres, oba lata włącznie. Daty nigdy nie zależą od dzisiejszej, więc ten sam przepis i seed dadzą za rok te same. Jeśli potrzebujesz kart po terminie, podaj lata, które już minęły, na przykład `first_year: 2020` i `last_year: 2023`. Żeby zapisać cały rok, jak w `03/2031`, podaj `year_digits: 4`. Przy `qadg quick` te same ustawienia to `--first-year`, `--last-year` i `--year-digits`. Tę kolumnę też importuj jako tekst, bo Excel zamienia wartość taką jak `12/2` na datę `2-Dec`. Stripe i Checkout.com piszą, że z ich kartami testowymi działa dowolna przyszła data, ale Adyen podaje przy swoich `03/2030`, więc formularz połączony z Adyen może odrzucić inne daty.

Żeby sprawdzić, co formularz robi ze złymi danymi karty, dodaj do przepisu `policy:`. Program umie zrobić numer krótszy o cyfrę, kod bezpieczeństwa o długości niepasującej do karty, datę z miesiącem 13 i kartę po terminie. [Co psuje](/docs/damage/) wymienia wszystkie uszkodzenia.

## Adresy e-mail, hasła i UUID

Adresy e-mail kończą się na `example.com`, `example.net` albo `example.org`. Te domeny są wydzielone do dokumentacji i nie przyjmują poczty, więc wiadomość wysłana na taki adres przez twój test nie dotrze do nikogo. Litery tracą znaki diakrytyczne, więc polskie imię daje adres bez polskich liter. `max_length` skraca adres, ale nie poniżej 13 znaków, a krótszy limit jest odrzucany, zanim cokolwiek zostanie zapisane.

Hasła są zapisane jawnie, mają od 12 do 16 znaków i każde zawiera małą literę, wielką literę, cyfrę i jeden ze znaków `! # $ % & * + - = ? @ ^ _`, czyli to, czego wymagają typowe reguły haseł. Żadne nie zaczyna się od `=`, `+`, `-` ani `@`, bo arkusz kalkulacyjny wziąłby je za formułę. W Bashu, zsh albo PowerShellu ujmij hasło w pojedyncze cudzysłowy. `max_length` skraca hasła, ale nie poniżej 4 znaków. Hasła pochodzą z seeda, więc każdy, kto ma twój przepis i seed, dostanie te same: używaj ich do kont testowych, nigdy do prawdziwego.

Hash bcrypt (`bcrypt`) ma 60 znaków i zaczyna się od `$2a$`, czyli od postaci, którą czyta większość bibliotek bcrypt. Postaw go w tabeli obok kolumny z `generator: password`, a każdy hash będzie hashem hasła z jego wiersza, więc test zaloguje się tym hasłem wobec zapisanego hasha. Bez takiej kolumny hashuje własne hasło, którego nigdzie nie widać. Koszt wynosi 4, najmniej, ile ma bcrypt, chyba że podasz `cost:` w przepisie, zapisany jako liczba, na przykład `cost: 10`, albo `--cost` przy `qadg quick`, od 4 do 31. Każdy krok w górę podwaja czas jednego hasha, więc wysoki koszt przy wielu wierszach daje wolny przebieg, a Ctrl+C albo Stop przerywa go w środku hasha. Sól pochodzi z seeda, więc ten sam przepis i seed dają te same hashe. Hasło dłuższe niż 72 bajty, które czyta bcrypt, a które może przynieść tylko lista `values:`, jest odrzucane zamiast obcinane, a `max_length` poniżej 60 jest odrzucane, zanim cokolwiek zostanie zapisane.

UUID to wersja 4 z RFC 9562, losowa i zapisana małymi literami, a `type: uuid` daje te same wartości co `generator: uuid`. UUID-ów nikt nie wydaje, więc nie istnieje wydany UUID, z którym wygenerowany mógłby się pokryć. UUID nie ma cyfry kontrolnej, więc uszkodzenia wymierzone w cyfry kontrolne go nie ruszają. `max_length` poniżej 36 jest odrzucany, zanim cokolwiek zostanie zapisane.

## Kody banków, walut, krajów i SKU

Kody banków (`bic`), nazywane też kodami SWIFT, należą do banku w kraju wybranego locale, na przykład `KJGBPLT0`. Każdy ma 0 na ósmym miejscu, co oznacza adres testowy, którego nigdy nie dostaje działający bank, więc aplikacja przyjmująca wyłącznie działające kody je odrzuci.

Kody walut (`currency`) to trzy litery z ISO 4217, na przykład `PLN`, `USD` albo `JPY`. Każda waluta w obiegu jest tak samo prawdopodobna w każdym locale, więc zestaw `pl-PL` nie dostaje `PLN` częściej niż innych. Fundusze, metale szlachetne oraz kody `XTS` i `XXX` nigdy nie są losowane. Uszkodzenie wymierzone w kody, których nikt nie dostaje, zamienia kod na zaczynający się od `AA`, na przykład `PLN` na `AAN`. Żadna waluta nigdy nie dostaje kodu zaczynającego się od tych liter, więc aplikacja sprawdzająca kody z listą ISO 4217 powinna go odrzucić. Aplikacja sprawdzająca tylko, czy to trzy wielkie litery, go przyjmie, i dlatego manifest oznacza tę odpowiedź jako zależną od twojej aplikacji. To uszkodzenie trafia do kolumny zrobionej z przepisu. `qadg corrupt` nie odróżni w pliku kolumny kodów walut od innego tekstu, więc tam manifest zapisuje je jako niezastosowane, razem z powodem.

Kody krajów (`country_code`) to kody, które ISO 3166-1 nadaje 249 krajom i terytoriom. Mają dwie litery, jak `PL`, chyba że podasz `code_format:` w przepisie albo `--code-format` przy `qadg quick`: `alpha-3` zapisuje trzy litery, jak `POL`, a `numeric` trzy cyfry, jak `616`. Na ekranie Quick value służy do tego lista Code format. Ten sam seed daje te same kraje w każdym zapisie. Każdy kraj jest tak samo prawdopodobny w każdym locale, więc kod nie zgadza się z miastem ani regionem z tego samego wiersza. Lista pochodzi z 22 grudnia 2026. Uszkodzenie wymierzone w kody, których nikt nie dostaje, zamienia `PL` na `AA`, `POL` na `AAL`, a `616` na `916`, a manifest oznacza tę odpowiedź jako zależną od twojej aplikacji, tak samo jak przy kodach walut.

Trzy kody krajów sprawiają programom kłopot. `NA` to Namibia, a pandas czyta ten zapis jako brak wartości. `NO` to Norwegia, a parser YAML zgodny z wersją 1.1 czyta ten zapis bez cudzysłowu jako fałsz. `004` to Afganistan zapisany cyframi, a arkusz, który weźmie kolumnę za liczby, zapisze go jako `4`, więc importuj taką kolumnę jako tekst.

Kody SKU (`sku`) to trzy wielkie litery, łącznik i pięć cyfr, na przykład `KXR-40213`, chyba że podasz wzór. We wzorze `#` to cyfra, `?` wielka litera, a `*` jedno albo drugie, a każdy inny znak zostaje taki, jak jest zapisany, więc `PL-??-####` daje wartości w rodzaju `PL-SV-5753`. Wzór podajesz jako `pattern:` obok `generator: sku` w przepisie albo jako `--pattern` przy `qadg quick`, za każdym razem w cudzysłowie, bo powłoka czyta `#`, `?` i `*`, a w YAML-u `#` po spacji zaczyna komentarz. Wzór nie jest wyrażeniem regularnym. Na ekranie Quick value przyjmuje go pole Pattern.

## Listy słów

Imiona, nazwiska, miasta i regiony pochodzą z list słów dla `en-US` i `pl-PL`. Wybiera je `--locale` albo `locale:` w przepisie.

## Jedna wartość bez przepisu

{{< readme marker="run" kind="run" output="output" >}}

`--count` ustala, ile ich ma być, a `--seed` sprawia, że wartości da się powtórzyć. Bez seeda każdy przebieg losuje nowy i podaje go w kanale logu, więc wartość, która ci się spodobała, da się dostać jeszcze raz.

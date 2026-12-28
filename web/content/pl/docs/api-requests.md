---
translatedFrom: 693a00b1eb73aa85a4263d54ab5b401a7b86e5c6
title: Wyślij dane do swojego API
seoTitle: "Żądania do testów API: Postman, Bruno, curl, k6, JMeter"
description: "Zapisz każdy rekord jako żądanie dla Postmana, Bruno, curla, k6 albo JMetera, razem z oczekiwaną odpowiedzią API, i sprawdź, które złe rekordy przeszły."
lead: "`--requests` zapisuje każdy rekord jako żądanie do twojego API, dla narzędzia, które już znasz. Każde żądanie wie, czy API powinno przyjąć jego rekord, czy odrzucić."
---

## Zapisz żądania

Dodaj `--requests` i `--url` do `qadg generate` albo `qadg corrupt`:

{{< readme marker="run" nth="5" kind="run" output="output" outputNth="4" >}}

Sam `qadg` niczego nie wysyła. Żądania to pliki obok danych, a ostatnie linie to polecenia, które uruchamiasz w następnej kolejności.

Wysyłany jest każdy rekord, także dobry. Bez dobrych rekordów API, które odrzuca wszystko, wyglądałoby tak samo jak to, którego walidacja działa.

## Wyślij je

Przebieg wypisuje polecenie dla wybranego narzędzia i folder, w którym trzeba je uruchomić.

| Narzędzie | Czym wysłać | Gdzie widać wynik |
|---|---|---|
| `postman` | `newman` albo Postman po imporcie pliku | każde żądanie jest testem, który przechodzi albo nie |
| `bruno` | `bru` albo Bruno po otwarciu folderu | każde żądanie jest testem, który przechodzi albo nie |
| `curl` | `curl` w wersji 8.3 lub nowszej | `results.csv` |
| `k6` | `k6` | sprawdzenia w podsumowaniu k6 oraz `results.csv` |
| `jmeter` | `jmeter` | nieudane próbki w JMeterze oraz `results.jtl` |

Plik z wynikami daj poleceniu `qadg verify`. Wymieni ono każdy rekord, z którym API postąpiło źle, i powie, co było w nim popsute:

```bash
qadg verify expectation-manifest.json results.csv
```

Jeśli twoje API zapisuje to, co przyjmie, zaczynaj każdy przebieg od pustych tabel albo zrób nowe dane z innym `--seed`. Drugi przebieg tych samych danych często dostaje 409, bo rekordy już tam są, a `verify` zgłasza to jako błąd, a nie odrzucenie.

## Co jest w żądaniu

Żądanie to jeden rekord jako obiekt JSON. Kolumna liczb idzie jako liczby, `true` i `false` nie mają cudzysłowów, a pusta wartość takiej kolumny to `null`.

Rekordy, które należą do innego rekordu, idą w jego środku. W przebiegu powyżej każdy klient to jedno żądanie z listą jego płatności. Żeby wysłać płatności osobno, daj im własny adres:

```bash
qadg generate shop.yaml --requests curl --url customer=http://localhost:8080/customers --url payment=http://localhost:8080/payments
```

Płatność wysłana osobno niesie klucz swojego klienta. Tabela, która nie ma adresu i nie należy do innej, nie jest wysyłana, a przebieg o tym mówi.

Niektóre uszkodzenia są możliwe tylko tutaj, bo plik z danymi nie umie ich pokazać: żądanie z pustą treścią oraz poprawny JSON wysłany jako zwykły tekst. Manifest oznacza je przez `only_in: requests`.

## Powiedz, co znaczą twoje statusy

Status od 200 do 299 znaczy, że API przyjęło rekord. 400, 413, 415 i 422 znaczą, że odrzuciło dane. Każdy inny, na przykład 401, 404 albo 500, to błąd, bo nie mówi nic o danych. Jeśli twoje API odpowiada inaczej, podaj to:

```bash
qadg generate shop.yaml --requests postman --url http://localhost:8080/customers --accept 201 --reject 422,409
```

Porównując przez `qadg verify`, podaj te same `--accept` i `--reject`.

## Gdy API wymaga tokenu

Dodaj `--auth bearer`. Żądania czytają token ze zmiennej środowiskowej `QADG_API_TOKEN` w chwili wysyłania. Przy `newman` wpisujesz go w poleceniu, a przebieg pokazuje, w którym miejscu. Żaden plik nie zawiera tokenu.

## Upewnij się, że to przez uszkodzenie

Odrzucony rekord nie dowodzi, że API zauważyło uszkodzenie. Mogło go odrzucić z innego powodu, na przykład przez pole, którego nie ma w twoim przepisie. Z `--send-original` każdy rekord, który API powinno odrzucić, jest wysyłany jeszcze raz, już bez uszkodzenia. Jeśli i ten zostanie odrzucony, `qadg verify` powie, że nie widać, by powodem było uszkodzenie.

## Z pliku CSV, który już masz

`qadg corrupt` przyjmuje te same flagi. Plik CSV nie umie powiedzieć, które kolumny są liczbami, więc bez `--types` każda wartość idzie jako tekst:

```bash
qadg corrupt --layers L2,L3 --types quantity=integer,active=boolean --requests bruno --url http://localhost:8080/orders orders.csv
```

Żądania zawierają rekordy z twojego pliku. Jeśli to prawdziwe osoby, wysyłaj je tylko tam, gdzie te dane mogą trafić.

## Z opisu twojego API

Jeśli masz plik OpenAPI, [`qadg recipe`](/docs/openapi/) zapisze przepis na jego podstawie i wypisze polecenie z wypełnionym adresem, metodą i tokenem.

## Wypróbuj na małym API

Folder [examples/api](https://github.com/donislawdev/qadatagenerator/tree/main/examples/api) zawiera małe API z czterema błędami, przepis do niego i kolejne kroki, po angielsku. Zobaczysz, jak `verify` znajduje wszystkie cztery, a po ich naprawieniu nie znajduje już niczego.

## W oknie

Na ekranie Recipe wybierz narzędzie z listy API requests for. Na ekranie Damage a file ta lista jest w sekcji More options, obok pola z typami kolumn. Po przebiegu okno pokazuje polecenie, które wysyła żądania, z przyciskiem do skopiowania. Na ekranie Check results przycisk HTTP statuses ustala, które statusy znaczą przyjęcie, a które odrzucenie.

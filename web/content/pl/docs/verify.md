---
translatedFrom: ec510353effccb6c32a9f5da995ee8299d58e1f8
title: Sprawdź, co zrobiła aplikacja
seoTitle: "Porównaj to, co zrobiła aplikacja, z manifestem"
description: "Zapisz, co twoja aplikacja zrobiła z każdym wierszem, a qadg verify wypisze każdy wiersz niezgodny z manifestem, z kodem wyjścia, na którym build może paść."
lead: "Manifest mówi, co twoja aplikacja powinna zrobić z każdą popsutą wartością. `qadg verify` porównuje to z tym, co naprawdę zrobiła."
---

## Zapisz, co zrobiła twoja aplikacja

Zaimportuj popsuty plik do aplikacji i zapisz, co zrobiła z każdym wierszem, jeden wpis na wiersz. Wystarczy kilka linii na końcu testu. Trzy wpisy takiego zapisu:

{{< readme marker="response response.json customers.corrupted.csv" caption="response.json" >}}

`verdict` to `accepted`, `rejected` albo `error`. To ostatnie jest dla aplikacji, która nie zrobiła ani jednego, ani drugiego, na przykład gdy test nie był zalogowany albo serwer miał awarię. `error` kończy porównanie porażką, bo ten wiersz nie dostał odpowiedzi. `code` jest opcjonalny: to własny kod aplikacji mówiący, co się stało, który `verify` powtarza w raporcie. Gdy możesz odczytać to, co aplikacja zapisała, dodaj `stored`, a `verify` odróżni wartość, która przetrwała, od takiej, którą aplikacja po cichu zmieniła. Każde dodane pole poszerza to, co porównanie może powiedzieć, a raport mówi, na które pytania nie umiał odpowiedzieć.

Test, który wysyła każdy wiersz do API, może zamiast tego zapisać plik CSV z numerami wierszy i statusami HTTP:

```csv
row,status
166,201
167,201
323,422
```

Status od 200 do 299 jest czytany jako `accepted`, 400, 413, 415 i 422 jako `rejected`, a każdy inny jako `error`.

Wysyłaj też wiersze niezepsute, nie tylko zepsute. Bez nich aplikacja, która odrzuca wszystko, wyglądałaby tak samo jak ta, której walidacja działa. `verify` odróżnia jedną od drugiej tylko po wierszach, które powinny przejść.

## Porównaj

{{< readme marker="run exit=4" kind="run" output="output" outputNth="3" exit="4" >}}

Kończy się kodem wyjścia 4. Wiersz 167 to numer karty z dwiema zamienionymi cyframi, który przeszedł, a wiersz 323 to O'Connor, którego odrzucono. Pipeline może paść na tym kodzie. [Użycie w CI](/docs/ci/) opisuje każdy kod wyjścia.

Odpowiedź oznaczona w manifeście `~` zależy od reguł twojej aplikacji, więc `verify` zgłasza przy niej rozbieżność, ale nie kończy się z jej powodu błędem. Mówi o tym pierwsze słowo linii: `error:` kończy przebieg błędem, a `warning:` nie.

## Zachowaj wynik

`--json` wypisuje porównanie jako jeden dokument JSON, dla skryptu. `--junit verify.xml` zapisuje je jako raport JUnit obok zwykłego wyniku, z jednym testem na każdą popsutą wartość, a GitLab, Jenkins i większość innych systemów CI pokazuje taki plik jako wyniki testów:

```bash
qadg verify --junit verify.xml expectation-manifest.json response.json
```

Plik, który już istnieje, zostaje nietknięty, chyba że dodasz `--overwrite`.

## W oknie

Ekran Check results otwiera manifest i zapis tego, co zrobiła twoja aplikacja, przechodzi przez każde zamówione uszkodzenie i pokazuje, gdzie się nie zgadzają. Przycisk Save the result zapisuje ten sam plik JSON albo JUnit.

## Format

Zapis tego, co zrobiła twoja aplikacja, jest opisany w otwartej specyfikacji, po angielsku: [application response record](https://github.com/donislawdev/qadatagenerator/blob/main/spec/application-response.md).

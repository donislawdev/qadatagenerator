---
translatedFrom: d7197737d327564c972b9dca3838ac341acdf8b8
title: Przepisy
seoTitle: "Przepisy danych testowych w YAML: każdy klucz"
description: "Opisz tabele, liczbę wierszy, relacje i reguły kolumn w jednym pliku YAML. Każdy klucz przepisu, co robi i jak validate zgłasza problem."
lead: "Przepis to plik YAML, który trzymasz obok testów. Mówi, jakie tabele utworzyć, ile wierszy ma każda, jak są powiązane i czym wypełnić każdą kolumnę."
readmeTables:
  - heading: Recipes
    rows:
      - from: "Key | Where | What it does"
        to: ["Klucz", "Gdzie", "Co robi"]
      - from: "`seed` | top | makes the run repeatable"
        to: ["`seed`", "główny poziom", "sprawia, że przebieg da się powtórzyć"]
      - from: "`locale` | top | which word lists to draw names and places from"
        to: ["`locale`", "główny poziom", "z których list słów brać imiona i miejsca"]
      - from: "`count` | entity | how many rows"
        to: ["`count`", "encja", "ile wierszy"]
      - from: "`belongs_to` | entity | the parent table and how many rows each parent gets, such as `{ customer: 0-5 }`"
        to: ["`belongs_to`", "encja", "tabela nadrzędna i to, ile wierszy dostaje każdy jej wiersz, na przykład `{ customer: 0-5 }`"]
      - from: "`primary_key` | entity | the column, or columns, that identify a row"
        to: ["`primary_key`", "encja", "kolumna albo kolumny, które identyfikują wiersz"]
      - from: "`consistency` | entity | rules such as `first_name matches: [gender]`"
        to: ["`consistency`", "encja", "reguły takie jak `first_name matches: [gender]`"]
      - from: "`generator` | field | what fills the column"
        to: ["`generator`", "pole", "czym wypełnić kolumnę"]
      - from: "`values` | field | a list to draw from, such as `[free, pro, team]`. For numbers, and for `true` and `false`, add a type and keep the quotes, such as `{ type: integer, values: [\"1\", \"2\"] }`"
        to: ["`values`", "pole", "lista, z której losować, na przykład `[free, pro, team]`. Dla liczb oraz dla `true` i `false` dodaj typ i zostaw cudzysłowy, na przykład `{ type: integer, values: [\"1\", \"2\"] }`"]
      - from: "`pattern` | field | for `generator: sku`, the shape of every value, such as `pattern: \"PL-??-####\"`. `#` is a digit, `?` a capital letter and `*` either, and every other character stays as written. A pattern the generator cannot draw from is refused with its line. Beside any other generator it is not read, and `qadg validate` lists it as not checked, with the reason"
        to: ["`pattern`", "pole", "dla `generator: sku` kształt każdej wartości, na przykład `pattern: \"PL-??-####\"`. `#` to cyfra, `?` wielka litera, a `*` jedno albo drugie, a każdy inny znak zostaje taki, jak jest zapisany. Wzór, z którego generator nie umie losować, jest odrzucany wraz z numerem linii. Przy każdym innym generatorze nie jest czytany, a `qadg validate` wymienia go jako niesprawdzony, z powodem"]
      - from: "`cost` | field | for `generator: bcrypt`, how much work each hash takes, a whole number from 4 to 31 written without quotes, such as `cost: 10`. Each step up doubles the time. Without it the cost is 4. Beside any other generator it is not read, and `qadg validate` lists it as not checked, with the reason"
        to: ["`cost`", "pole", "dla `generator: bcrypt` to, ile pracy wymaga każdy hash: liczba całkowita od 4 do 31 zapisana bez cudzysłowu, na przykład `cost: 10`. Każdy krok w górę podwaja czas. Bez tego klucza koszt wynosi 4. Przy każdym innym generatorze nie jest czytany, a `qadg validate` wymienia go jako niesprawdzony, z powodem"]
      - from: "`brand` | field | for `generator: card` and `generator: card_cvc`, the card brand to draw for: `any`, `visa`, `mastercard`, `amex`, `discover`, `jcb` or `unionpay`. Without it the brand is `any`. A security code beside a card column follows the card of its row, and its `brand` is used only where that card is empty. Beside any other generator `brand` is not read, and `qadg validate` lists it as not checked, with the reason"
        to: ["`brand`", "pole", "dla `generator: card` i `generator: card_cvc` marka karty: `any`, `visa`, `mastercard`, `amex`, `discover`, `jcb` albo `unionpay`. Bez tego klucza marka to `any`, czyli dowolna. Kod bezpieczeństwa obok kolumny z kartą idzie za kartą ze swojego wiersza, a jego `brand` liczy się tylko tam, gdzie ta karta jest pusta. Przy każdym innym generatorze `brand` nie jest czytany, a `qadg validate` wymienia go jako niesprawdzony, z powodem"]
      - from: "`grouping` | field | for `generator: card`, how the digits are written: `none`, `spaces` as in `3782 822463 10005`, or `hyphens`. Without it the digits stand together. Beside any other generator it is not read, and `qadg validate` lists it as not checked, with the reason"
        to: ["`grouping`", "pole", "dla `generator: card` sposób zapisu cyfr: `none`, `spaces` jak w `3782 822463 10005` albo `hyphens`, czyli łączniki. Bez tego klucza cyfry stoją razem. Przy każdym innym generatorze nie jest czytany, a `qadg validate` wymienia go jako niesprawdzony, z powodem"]
      - from: "`first_year` and `last_year` | field | for `generator: card_expiry`, the years the dates are drawn from, both included, from 2000 to 2099 and written without quotes, such as `first_year: 2020` and `last_year: 2023` for cards that have expired. Without them the years are 2030 and 2039, whatever the date is today. A first year after the last one is refused with its line. Beside any other generator they are not read, and `qadg validate` lists them as not checked, with the reason"
        to: ["`first_year` i `last_year`", "pole", "dla `generator: card_expiry` lata, z których losowane są daty, oba włącznie, od 2000 do 2099 i zapisane bez cudzysłowu, na przykład `first_year: 2020` i `last_year: 2023` dla kart po terminie. Bez tych kluczy to lata 2030 i 2039, niezależnie od dzisiejszej daty. Pierwszy rok późniejszy niż ostatni jest odrzucany wraz z numerem linii. Przy każdym innym generatorze nie są czytane, a `qadg validate` wymienia je jako niesprawdzone, z powodem"]
      - from: "`year_digits` | field | for `generator: card_expiry`, how the year is written: `2` as in `03/31`, or `4` as in `03/2031`. Without it the year has two digits. Beside any other generator it is not read, and `qadg validate` lists it as not checked, with the reason"
        to: ["`year_digits`", "pole", "dla `generator: card_expiry` sposób zapisu roku: `2` jak w `03/31` albo `4` jak w `03/2031`. Bez tego klucza rok ma dwie cyfry. Przy każdym innym generatorze nie jest czytany, a `qadg validate` wymienia go jako niesprawdzony, z powodem"]
      - from: "`code_format` | field | for `generator: country_code`, how the code is written: `alpha-2` as in `PL`, `alpha-3` as in `POL`, or `numeric` as in `616`. Without it the code has two letters. Beside any other generator it is not read, and `qadg validate` lists it as not checked, with the reason"
        to: ["`code_format`", "pole", "dla `generator: country_code` sposób zapisu kodu: `alpha-2` jak w `PL`, `alpha-3` jak w `POL` albo `numeric` jak w `616`. Bez tego klucza kod ma dwie litery. Przy każdym innym generatorze nie jest czytany, a `qadg validate` wymienia go jako niesprawdzony, z powodem"]
      - from: "`date_format`, `time_format` and `datetime_format` | field | for `generator: date`, `time` and `datetime`, how the value is written, such as `date_format: DD.MM.YYYY` for `31.12.2026` or `time_format: HH:mm` for `14:05`. `YYYY` is the year, `MM` the month, `MMMM` its name, `DD` the day, `dddd` the day of the week, `HH` the hour, `mm` the minutes, `ss` the seconds, `SSS` the milliseconds and `Z` the offset from UTC. `datetime_format` also takes `unix`, `unix_ms` and `http`. Put a format with a comma or a space in quotes. `qadg help date`, `qadg help time` and `qadg help datetime` list every letter. Without them a date is written as `2026-12-31`, a time as `14:05:00` and the two together with a space between them. Beside any other generator they are not read, and `qadg validate` lists them as not checked, with the reason"
        to: ["`date_format`, `time_format` i `datetime_format`", "pole", "dla `generator: date`, `time` i `datetime` sposób zapisu wartości, na przykład `date_format: DD.MM.YYYY` dla `31.12.2026` albo `time_format: HH:mm` dla `14:05`. `YYYY` to rok, `MM` miesiąc, `MMMM` jego nazwa, `DD` dzień, `dddd` dzień tygodnia, `HH` godzina, `mm` minuty, `ss` sekundy, `SSS` milisekundy, a `Z` przesunięcie względem UTC. `datetime_format` przyjmuje też `unix`, `unix_ms` i `http`. Format z przecinkiem albo spacją ujmij w cudzysłów. `qadg help date`, `qadg help time` i `qadg help datetime` wymieniają wszystkie litery. Bez tych kluczy data ma postać `2026-12-31`, godzina `14:05:00`, a jedno i drugie razem dzieli spacja. Przy każdym innym generatorze nie są czytane, a `qadg validate` wymienia je jako niesprawdzone, z powodem"]
      - from: "`first_date` and `last_date` | field | for `generator: date` and `datetime`, the days the values are drawn from, both included, such as `first_date: 2026-01-01`. Without them the days are 2020-01-01 and 2029-12-31, whatever the date is today. A first date after the last one is refused with its line. Beside any other generator they are not read, and `qadg validate` lists them as not checked, with the reason"
        to: ["`first_date` i `last_date`", "pole", "dla `generator: date` i `datetime` dni, z których losowane są wartości, oba włącznie, na przykład `first_date: 2026-01-01`. Bez tych kluczy to 2020-01-01 i 2029-12-31, niezależnie od dzisiejszej daty. Pierwszy dzień późniejszy niż ostatni jest odrzucany wraz z numerem linii. Przy każdym innym generatorze nie są czytane, a `qadg validate` wymienia je jako niesprawdzone, z powodem"]
      - from: "`dates` | field | for `generator: date` and `datetime`, which of those days are drawn: `any`, or `edge` for the ones programs often get wrong, such as the first and the last day of a month and 29 February. Without it every day is as likely as any other. Beside any other generator it is not read, and `qadg validate` lists it as not checked, with the reason"
        to: ["`dates`", "pole", "dla `generator: date` i `datetime` to, które z tych dni są losowane: `any`, czyli dowolne, albo `edge`, czyli te, na których programy często się mylą, na przykład pierwszy i ostatni dzień miesiąca oraz 29 lutego. Bez tego klucza każdy dzień jest tak samo prawdopodobny. Przy każdym innym generatorze nie jest czytany, a `qadg validate` wymienia go jako niesprawdzony, z powodem"]
      - from: "`first_time` and `last_time` | field | for `generator: time` and `datetime`, the times of day the values are drawn from, both included, such as `first_time: 08:00` and `last_time: 16:00`. Without them it is the whole day. A range stays within one day, so 22:00 to 06:00 is refused with its line. Beside any other generator they are not read, and `qadg validate` lists them as not checked, with the reason"
        to: ["`first_time` i `last_time`", "pole", "dla `generator: time` i `datetime` godziny, z których losowane są wartości, obie włącznie, na przykład `first_time: 08:00` i `last_time: 16:00`. Bez tych kluczy to cała doba. Zakres mieści się w jednej dobie, więc od 22:00 do 06:00 jest odrzucany wraz z numerem linii. Przy każdym innym generatorze nie są czytane, a `qadg validate` wymienia je jako niesprawdzone, z powodem"]
      - from: "`utc_offset` | field | for `generator: datetime`, the offset written where `datetime_format` has `Z`, such as `utc_offset: +01:00`. The time stays as drawn. Without it `Z` is written as the letter Z, which means UTC. With a format that has no `Z` it is refused with its line. Beside any other generator it is not read, and `qadg validate` lists it as not checked, with the reason"
        to: ["`utc_offset`", "pole", "dla `generator: datetime` przesunięcie względem UTC zapisywane tam, gdzie `datetime_format` ma `Z`, na przykład `utc_offset: +01:00`. Godzina zostaje taka, jaka została wylosowana. Bez tego klucza `Z` jest zapisywane jako litera Z, która oznacza UTC. Przy formacie bez `Z` jest odrzucany wraz z numerem linii. Przy każdym innym generatorze nie jest czytany, a `qadg validate` wymienia go jako niesprawdzony, z powodem"]
      - from: "`type: date`, `type: time` or `type: datetime` | field | a random date, time or both, the same as the generator of that name and with the same keys"
        to: ["`type: date`, `type: time` albo `type: datetime`", "pole", "losowa data, godzina albo jedno i drugie, to samo co generator o tej nazwie i z tymi samymi kluczami"]
      - from: "`type: integer` or `type: decimal` | field | a random number: a whole number from 0 to 999999, or one with two decimal places from 0.00 to 999.99"
        to: ["`type: integer` albo `type: decimal`", "pole", "losowa liczba: całkowita od 0 do 999999 albo z dwoma miejscami po przecinku od 0.00 do 999.99"]
      - from: "`type: boolean` | field | `true` or `false`, each as likely as the other"
        to: ["`type: boolean`", "pole", "`true` albo `false`, każde tak samo prawdopodobne"]
      - from: "`type: uuid` | field | a random UUID, the same as `generator: uuid`"
        to: ["`type: uuid`", "pole", "losowy UUID, to samo co `generator: uuid`"]
      - from: "`min_value` and `max_value` | field | the smallest and the largest number a `type: integer` or `type: decimal` field draws, both included, such as `min_value: 1` and `max_value: 10`. Either can be left out, and either can be negative"
        to: ["`min_value` i `max_value`", "pole", "najmniejsza i największa liczba, jaką losuje pole `type: integer` albo `type: decimal`, obie włącznie, na przykład `min_value: 1` i `max_value: 10`. Każdą z nich można pominąć i każda może być ujemna"]
      - from: "`unique` | field | no value repeats"
        to: ["`unique`", "pole", "żadna wartość się nie powtarza"]
      - from: "`required` | field | the column is never empty"
        to: ["`required`", "pole", "kolumna nigdy nie jest pusta"]
      - from: "`max_length` | field | the longest value allowed, counted in characters unless `counted_in` says `bytes` or `graphemes`"
        to: ["`max_length`", "pole", "najdłuższa dozwolona wartość, liczona w znakach, chyba że `counted_in` mówi `bytes` albo `graphemes`"]
      - from: "`empty` | field | the share of rows left empty, such as `15%`. In `sql` an empty cell is `NULL`, and in `json` and `jsonl` it is `null`"
        to: ["`empty`", "pole", "udział wierszy zostawionych pustych, na przykład `15%`. W `sql` pusta komórka to `NULL`, a w `json` i `jsonl` `null`"]
      - from: "`policy` | top | what to damage: `layers`, the share of `rows`, `per_row` and `exclude_fields`"
        to: ["`policy`", "główny poziom", "co popsuć: `layers`, udział wierszy `rows`, `per_row` i `exclude_fields`"]
      - from: "`output` | top | which files a run writes and where, with the keys below"
        to: ["`output`", "główny poziom", "jakie pliki zapisuje przebieg i gdzie, kluczami poniżej"]
      - from: "`format` | output | `csv`, the default, `json`, `jsonl` for JSON with one record on each line, or `sql` for INSERT statements. In `json` and `jsonl` a column of numbers, or of `true` and `false`, holds them without quotes, and a dot in the name of a field opens an object, so `address.city` becomes `\"address\": {\"city\": \"Rome\"}`"
        to: ["`format`", "output", "`csv`, domyślnie, `json`, `jsonl`, czyli JSON z jednym rekordem w każdej linii, albo `sql`, czyli instrukcje INSERT. W `json` i `jsonl` liczby oraz `true` i `false` w kolumnie takiego typu są zapisane bez cudzysłowu, a kropka w nazwie pola otwiera obiekt, więc `address.city` staje się `\"address\": {\"city\": \"Rome\"}`"]
      - from: "`dialect` | output | for `sql`, the database the statements are written for: `postgresql`, `mysql` (MySQL and MariaDB), `sqlserver`, `sqlite` or `oracle`. `sql` needs one"
        to: ["`dialect`", "output", "dla `sql` baza, dla której pisane są instrukcje: `postgresql`, `mysql` (MySQL i MariaDB), `sqlserver`, `sqlite` albo `oracle`. `sql` go wymaga"]
      - from: "`create_tables` | output | for `sql`: `true` starts each table with a `CREATE TABLE` typed from the recipe, with its keys and checks, and `false`, the default, fills tables that are already there"
        to: ["`create_tables`", "output", "dla `sql`: `true` zaczyna każdą tabelę od `CREATE TABLE` z typami z przepisu, z jej kluczami i warunkami, a `false`, domyślnie, wypełnia tabele, które już są"]
      - from: "`dir` | output | the folder the files go to, relative to where you run `qadg`. `--out` takes its place, and the Recipe screen writes to the folder chosen at its top"
        to: ["`dir`", "output", "folder, do którego trafiają pliki, względem miejsca, w którym uruchamiasz `qadg`. `--out` go zastępuje, a ekran Recipe zapisuje do folderu wybranego na jego górze"]
      - from: "`delimiter` | output | for `csv`, the one character between values: a comma when left out, or any other in quotes, such as a semicolon or a tab written `\"\\t\"`. A double quote and a line break are refused"
        to: ["`delimiter`", "output", "dla `csv` jeden znak między wartościami: przecinek, gdy klucza nie ma, albo dowolny inny w cudzysłowie, na przykład średnik albo tabulator zapisany jako `\"\\t\"`. Cudzysłów i koniec linii są odrzucane"]
      - from: "`file_per_entity` | output | for `json`, `jsonl` and `sql`: `true` writes a file per table, such as `customer.json`. `false`, the default, writes one `dataset.json` with each row's children inside it, one `dataset.sql` with the tables in order, or, for `jsonl`, a file for each table without a parent, with each row's children on its line. `csv` always writes a file per table"
        to: ["`file_per_entity`", "output", "dla `json`, `jsonl` i `sql`: `true` zapisuje plik na tabelę, na przykład `customer.json`. `false`, domyślnie, zapisuje jeden `dataset.json` z wierszami podrzędnymi wewnątrz swoich rodziców, jeden `dataset.sql` z tabelami po kolei albo, dla `jsonl`, plik na każdą tabelę bez rodzica, z wierszami podrzędnymi w linii swojego rodzica. `csv` zawsze zapisuje plik na tabelę"]
      - from: "`encoding` | output | `utf-8`, the only encoding written today"
        to: ["`encoding`", "output", "`utf-8`, jedyne kodowanie, w jakim dziś zapisujemy"]
---

## Przepis od początku do końca

{{< readme marker="file shop.yaml" caption="shop.yaml" >}}

Ten przepis tworzy tysiąc klientów i od zera do pięciu płatności dla każdego. Klienci są w `en-US`, więc region to stan, a kod pocztowy to kod ZIP. `seed` sprawia, że każdy przebieg daje te same wiersze.

## Wszystkie klucze

{{< readme-table heading="Recipes" >}}

## Sprawdź przepis przed uruchomieniem

`qadg validate` czyta przepis i zgłasza wszystkie problemy naraz, zamiast zatrzymać się na pierwszym. Przepis, który przejdzie, mówi, co zapisałby przebieg:

{{< readme marker="run" nth="2" kind="run" output="output 1" >}}

Ekran Recipe w oknie sprawdza przepis tak samo, w trakcie pisania.

## Liczby

`type: integer` wypełnia kolumnę losowymi liczbami całkowitymi od 0 do 999999, a `type: decimal` losowymi liczbami z dwoma miejscami po przecinku od 0.00 do 999.99. `min_value` i `max_value` ustawiają najmniejszą i największą liczbę, obie włącznie:

```yaml
fields:
  quantity: { type: integer, min_value: 1, max_value: 10 }
  price:    { type: decimal, min_value: 0.5, max_value: 99.99 }
  change:   { type: integer, min_value: -50, max_value: 50 }
```

Gdy pominiesz jedną z nich, ten koniec zostaje tam, gdzie był, więc samo `max_value: 10` daje liczby od 0 do 10. Granica liczby dziesiętnej ma najwyżej dwa miejsca po przecinku, a granica liczby całkowitej żadnego. Gdy obok stoi `max_length`, oba końce muszą się w nim zmieścić. `validate` mówi, która granica jest zła i dlaczego.

## Prawda i fałsz

`type: boolean` wypełnia kolumnę wartościami `true` i `false`, każdą tak samo prawdopodobną. Jeśli kolumna ma zawsze zawierać jedną z nich, podaj ją na liście: `{ type: boolean, values: ["true"] }`. Kolumna z `unique` pomieści dwa wiersze, więc dłuższą `validate` odrzuca.

## Daty i godziny

`type: date`, `type: time` i `type: datetime` wypełniają kolumnę losowymi dniami, godzinami albo jednym i drugim razem. `date_format`, `time_format` i `datetime_format` mówią, jak je zapisać, `first_date` i `last_date`, z których dni je losować, a `first_time` i `last_time`, z których godzin:

```yaml
fields:
  invoice_date: { type: date, date_format: DD.MM.YYYY, first_date: 2026-01-01, last_date: 2026-12-31 }
  delivery:     { type: time, time_format: HH:mm, first_time: 08:00, last_time: 16:00 }
  created_at:   { type: datetime, datetime_format: "YYYY-MM-DDTHH:mm:ssZ", utc_offset: +01:00 }
  renewal:      { type: date, dates: edge }
```

[Generatory](/docs/generators/#daty-i-godziny) objaśniają każdą literę formatu i dni, które losuje `dates: edge`.

## Gdzie trafiają pliki

`output` mówi, jakie pliki zapisuje przebieg i gdzie. Każdy klucz można pominąć:

```yaml
output:
  format: csv
  dir: ./data
  delimiter: "\t"
```

- `format` to `csv`, domyślnie, `json` albo `jsonl`, opisane w części [Pliki JSON](#pliki-json), albo `sql`, który zapisuje instrukcję INSERT dla każdego wiersza.
- `dialect` wskazuje bazę, dla której jest plik `sql`: `postgresql`, `mysql`, `sqlserver`, `sqlite` albo `oracle`. `mysql` obejmuje też MariaDB. `sql` go wymaga, a `validate` mówi o tym, gdy go brakuje. `qadg generate --dialect` go zastępuje.
- `create_tables: true` sprawia, że plik `sql` zaczyna każdą tabelę od `CREATE TABLE` z typami z przepisu, opisanego w [Tabele z przepisu](#tabele-z-przepisu). `false`, domyślnie, zapisuje same wiersze. Inne formy nie tworzą tabel, a `validate` ostrzega, gdy podasz tam `true`.
- `dir` to folder, do którego trafiają pliki, względem miejsca, w którym uruchamiasz `qadg`, a gdy go nie ma, sam ten folder. `qadg generate --out` go zastępuje, a ekran Recipe zapisuje do folderu wybranego na jego górze.
- `delimiter` to znak między wartościami w pliku `csv`, przecinek, gdy klucza nie ma. Każdy inny pojedynczy znak działa w cudzysłowie, na przykład średnik dla arkusza, który go używa, albo `"\t"` dla tabulatora. Cudzysłów i koniec linii są odrzucane, bo już coś w pliku znaczą. Inne formy nie mają separatora i `validate` ostrzega, gdy go podasz.
- `file_per_entity` ma znaczenie dla `json`, `jsonl` i `sql`. Dla `json` `true` zapisuje plik na tabelę, na przykład `customer.json` i `payment.json`, każdy jako listę wierszy, w której wiersz podrzędny wskazuje rodzica w polu, a `false`, domyślnie, zapisuje jeden `dataset.json` z wierszami podrzędnymi wewnątrz swoich rodziców. Dla `jsonl` `true` zapisuje `customer.jsonl` i `payment.jsonl`, a `false` plik tylko dla tabeli bez rodzica, tutaj `customer.jsonl`, z wierszami podrzędnymi w linii swojego rodzica. Dla `sql` `true` zapisuje `customer.sql` i `payment.sql`, a `false` jeden `dataset.sql` z tabelami nadrzędnymi na początku. `csv` zawsze zapisuje plik na tabelę, więc `validate` ostrzega, że `false` nic tam nie zmienia.
- `encoding` może być tylko `utf-8`, i tak samo zapisuje przebieg bez tego klucza.

## Pliki JSON

`format: json` zapisuje wiersze jako obiekty. `format: jsonl` zapisuje te same obiekty po jednym w linii, a w takiej postaci przyjmują dane importy masowe i narzędzia, które czytają strumień:

```yaml
version: "0.1"
seed: "7"
locale: en-US
entities:
  customer:
    count: 2
    fields:
      age:            { type: integer, min_value: 18, max_value: 90 }
      zip:            { generator: postal_code }
      "address.city": { generator: city }
      coupon:         { values: [WELCOME], empty: 50% }
output:
  format: jsonl
```

```json
{"age":58,"zip":"03766","address":{"city":"Lebanon"},"coupon":null}
{"age":29,"zip":"17982","address":{"city":"Tuscarora"},"coupon":"WELCOME"}
```

- Kolumna liczb zawiera liczby, bez cudzysłowu. Są to `type: integer`, `type: decimal` i uniksowe znaczniki czasu. Lista w `values` jest tekstem, chyba że pole podaje też typ, jak w `{ type: integer, values: ["1", "2"] }`.
- `true` i `false` w kolumnie `type: boolean` też są bez cudzysłowu.
- Cyfry, które coś oznaczają, na przykład kod ZIP, PESEL albo numer karty, są tekstem, więc zero na początku zostaje.
- W kolumnie liczb zepsuta wartość, która nie jest już liczbą, na przykład `abc` albo `007`, jest zapisana jako tekst w cudzysłowie, więc twoja aplikacja dostaje też zły typ.
- Komórka pozostawiona pusta przez `empty` to `null`. Wartość, która jest pustym tekstem, a taki potrafi zapisać uszkodzenie, to `""`.
- Kropka w nazwie pola otwiera obiekt: `address.city` i `address.zip` są zapisane jako `city` i `zip` wewnątrz `address`. W CSV i SQL kolumna zachowuje całą nazwę, tak samo w manifeście.
- Dwa pola, które potrzebowałyby jednego miejsca, na przykład `address` obok `address.city`, są odrzucane przez `validate`, tak samo jak pole nazwane jak tabela, której wiersze są zapisane wewnątrz tego samego obiektu.

## Pliki SQL

`format: sql` zapisuje każdy wiersz jako instrukcję INSERT dla bazy wskazanej w `dialect`:

```yaml
output:
  format: sql
  dialect: postgresql
```

```sql
SET client_encoding = 'UTF8';
INSERT INTO "customer" ("customer_id", "last_name", "coupon") VALUES ('746861', 'Michael', 'WELCOME');
INSERT INTO "customer" ("customer_id", "last_name", "coupon") VALUES ('516920', 'Lara', NULL);

INSERT INTO "order" ("total", "customer") VALUES ('230.73', '746861');
INSERT INTO "order" ("total", "customer") VALUES ('85.20', '516920');
```

Bez `create_tables` plik nie tworzy tabel: wczytaj go do bazy, w której tabele o tych nazwach i kolumnach już są. [Tabele z przepisu](#tabele-z-przepisu) niżej pokazuje, jak sprawić, żeby plik je utworzył.

- Każda wartość jest zapisana jako tekst w apostrofach, a baza zamienia ją na typ swojej kolumny, tak jak przy imporcie pliku CSV. Wartość, której kolumna nie przyjmie, na przykład tekst w kolumnie liczbowej, baza odrzuca, i często właśnie to chce zobaczyć test zepsutych danych.
- Jedynym wyjątkiem jest kolumna `type: boolean`. MySQL, MariaDB i SQLite nie czytają `'true'` jako prawdy, więc dla nich wartości są zapisane jako `TRUE` i `FALSE`, bez apostrofów. Oracle dostaje słowa `true` i `false` jako tekst, więc twoja własna kolumna musi tam być tekstowa.
- Komórka zostawiona pusta przez `empty` to `NULL`. Wartość będąca pustym tekstem, którą potrafi zapisać uszkodzenie, zostaje `''`. Oracle zapamiętuje `''` jako `NULL`, więc po wczytaniu jedno i drugie wygląda tam tak samo.
- Wiersz podrzędny wskazuje rodzica kluczem głównym rodzica. Przy `sql` każda tabela z wierszami podrzędnymi potrzebuje `primary_key` z jednego pola, a w przeciwnym razie `validate` odrzuca przepis, bo w bazie nie ma numerów wierszy, na które wiersz podrzędny mógłby wskazać.
- Nazwy tabel i kolumn są zawsze w cudzysłowach, więc `order` albo `first name` działają takie, jakie są. Nazwę, której baza nie przyjmie, na przykład dłuższą niż 64 bajty w MySQL, 128 znaków w SQL Server albo 128 bajtów w Oracle, program odrzuca, zanim cokolwiek zapisze. MySQL ogranicza też nazwę tabeli nazwą jej pliku na dysku, czego `validate` nie sprawdza.
- W pliku dla Oracle nazwa zapisana małymi literami staje się nazwą z wielkich liter, `customer` to `"CUSTOMER"`, bo taką nazwę Oracle nadaje tabeli utworzonej jako `customer`. Nazwa z wielką literą, spacją albo łącznikiem zostaje taka jak w przepisie, i wtedy Oracle znajdzie tylko tabelę utworzoną dokładnie pod taką nazwą w cudzysłowach.
- Każdy plik zaczyna się od ustawień, których jego baza potrzebuje, żeby przeczytać go tak, jak jest zapisany: kodowania klienta dla PostgreSQL, a dla MySQL `SET NAMES utf8mb4` i linii, która zostawia w tej sesji włączone ucieczki ukośnikiem, przy czym reszta `sql_mode` zostaje taka, jak ma ją twój serwer. Plik dla SQL Server zaczyna się od `SET NOCOUNT ON` i `SET QUOTED_IDENTIFIER ON`, bez którego sqlcmd nie wstawi wiersza do tabeli z indeksem filtrowanym, a po każdej instrukcji stoi w nim `GO`. Plik dla Oracle ustawia, jak sesja czyta daty i liczby, bo inaczej klient ustawiony na polski albo niemiecki odrzuca `230.73`, a kończy się instrukcją `COMMIT`, bo dopiero po niej Oracle zachowuje nowe wiersze.

Każdy wiersz to osobna instrukcja, więc wiersz odrzucony przez bazę zatrzymuje tylko siebie:

| Baza | Wczytanie pliku | Gdy wiersz zostanie odrzucony |
|---|---|---|
| PostgreSQL | `psql -d testdb -f dataset.sql` | psql zgłasza błąd i idzie dalej |
| MySQL, MariaDB | `mysql --force testdb < dataset.sql` | bez `--force` klient staje na pierwszym |
| SQL Server | `sqlcmd -d testdb -f 65001 -i dataset.sql` | sqlcmd zgłasza błąd i idzie dalej |
| SQLite | `sqlite3 test.db < dataset.sql` | sqlite3 zgłasza błąd i idzie dalej |
| Oracle | `sqlplus user@//localhost:1521/FREEPDB1 @dataset.sql` | SQL*Plus zgłasza błąd i idzie dalej |

`-f 65001` sprawia, że sqlcmd czyta plik jako UTF-8. Bez tego sqlcmd czyta plik w bieżącej stronie kodowej, która na Windows zwykle nie jest UTF-8, więc litery spoza angielskiego mogą się zmienić.

SQL*Plus po wczytaniu pliku zostaje otwarty, a zamyka go `exit`. Kończy się kodem 0 nawet wtedy, gdy baza odrzuciła wiersze, więc szukaj w jego wypisie `ORA-`. Wartości zachowują litery spoza angielskiego przy każdym ustawieniu klienta, bo plik zapisuje `Michał` jako `UNISTR('Micha\0142')`. Jeśli takie litery ma nazwa tabeli albo kolumny, przed uruchomieniem SQL*Plus ustaw zmienną środowiskową `NLS_LANG` na `.AL32UTF8`.

Instrukcja na każdy wiersz wczytuje się wolno, gdy plik jest duży: od jednej do kilku milisekund na wiersz w naszych pomiarach. W jednej transakcji ten sam plik wczytuje się wielokrotnie szybciej, ale wtedy jeden odrzucony wiersz oznacza, że nie wczyta się nic:

```bash
psql -d testdb --single-transaction -f dataset.sql
sqlite3 test.db "BEGIN" ".read dataset.sql" "COMMIT"
```

psql kończy się kodem 0 nawet wtedy, gdy wycofał transakcję, więc szukaj w jego wypisie `ERROR`. Plik dla Oracle nie potrzebuje takiej opcji: Oracle nie zatwierdza każdego wiersza osobno, a odrzucony wiersz nadal zatrzymuje tylko siebie.

### Tabele z przepisu

Z `create_tables: true` pod `output` każda tabela zaczyna się od instrukcji `CREATE TABLE`, tabela nadrzędna przed podrzędnymi. Dla przepisu wyżej:

```sql
CREATE TABLE "customer" (
  "customer_id" integer NOT NULL,
  "last_name" text,
  "coupon" text,
  PRIMARY KEY ("customer_id"),
  CHECK ("coupon" IN ('SPRING10', 'WELCOME'))
);

CREATE TABLE "order" (
  "total" numeric(5,2),
  "customer" integer NOT NULL,
  FOREIGN KEY ("customer") REFERENCES "customer" ("customer_id")
);
```

Typ każdej kolumny bierze się z przepisu:

| W przepisie | PostgreSQL | MySQL, MariaDB | SQL Server | SQLite | Oracle |
|---|---|---|---|---|---|
| tekst z `max_length: 40` | `varchar(40)` | `varchar(40)` | `nvarchar(40)` | `varchar(40)` | `varchar2(40 char)`, `clob` powyżej 4000 znaków |
| tekst bez `max_length` | `text` | `longtext` | `nvarchar(max)` | `text` | `varchar2(4000 char)` |
| `type: integer` | `integer`, `bigint` powyżej dziewięciu cyfr | `int`, `bigint` powyżej dziewięciu cyfr | `int`, `bigint` powyżej dziewięciu cyfr | `integer` | `number(10)`, `number(19)` powyżej dziewięciu cyfr |
| `type: decimal` | `numeric(5,2)` | `decimal(5,2)` | `decimal(5,2)` | `decimal(5,2)` | `number(5,2)` |
| `type: boolean` | `boolean` | `boolean` | `bit` | `boolean` | `varchar2(5 char)` |
| data | `date` | `date` | `date` | `date` | `date` |
| godzina | `time` | `time(0)` | `time(0)` | `time` | tekst |
| data z godziną | `timestamp` | `datetime(0)` | `datetime2(0)` | `datetime` | `timestamp(0)` |
| data z godziną i przesunięciem względem UTC | `timestamptz` | tekst | `datetimeoffset(0)` | `datetime` | tekst |
| znacznik czasu Unix | `bigint` | `bigint` | `bigint` | `integer` | `number(19)` |
| UUID | `uuid` | `varchar(36)` | `uniqueidentifier` | `varchar(36)` | `varchar2(36 char)` |

Daty i godziny dostają te typy tylko w formatach, które baza czyta tak samo przy każdych ustawieniach: `YYYY-MM-DD`, `HH:mm`, `HH:mm:ss`, `YYYY-MM-DD HH:mm:ss` ze spacją albo `T` pośrodku oraz `YYYY-MM-DDTHH:mm:ssZ`. W każdym innym formacie, na przykład `DD.MM.YYYY`, kolumna jest tekstem. Z `.SSS` po sekundach liczba w nawiasie wynosi 3, żeby milisekundy zostały zachowane. W Oracle data z godziną jest `timestamp` tylko wtedy, gdy jest zapisana ze spacją, a z `T` jest tekstem.

Kolumna ułamków jest tak szeroka jak najszersza liczba, którą pole może mieć, czyli `999.99` bez `min_value` i `max_value`, i ma dwa miejsca po przecinku albo tyle, ile ma najdłuższa liczba na liście `values`.

- `required: true` i pola `primary_key` są `NOT NULL`. `primary_key` to `PRIMARY KEY`, `unique: true` to `UNIQUE`, a kolumna wskazująca rodzica ma `FOREIGN KEY` do klucza rodzica.
- `min_value` i `max_value` stają się warunkiem `CHECK` na zakres, a lista pod `values` warunkiem `CHECK`, że wartość jest na liście. Pusta komórka przechodzi oba.
- W MySQL i SQL Server kolumna tekstowa w kluczu porównuje tekst dokładnie (`utf8mb4_bin`, `Latin1_General_100_BIN2`), bo ich domyślne porównanie bierze `Zak` i `zak` za jedną wartość i odrzuciłoby wiersz, który przepis nazywa poprawnym. Pole tekstowe w kluczu bez `max_length` jest tam `varchar(255)` albo `nvarchar(255)`, bo żadna z tych baz nie indeksuje dłuższego tekstu. W Oracle jest to `varchar2(255 char)`, żeby zmieścił się klucz z kilku kolumn.
- W Oracle pusty tekst na liście pod `values` nie trafia do `CHECK`, bo Oracle czyta go jako `NULL`, a lista z `NULL` przepuszcza każdą wartość.
- W SQL Server kolumna unikalna, która może być pusta, dostaje indeks filtrowany zamiast `UNIQUE`, bo SQL Server pozwala zostawić pustą kolumnę `UNIQUE` tylko w jednym wierszu.
- Tabela MySQL mówi `DEFAULT CHARSET=utf8mb4`, żeby baza utworzona z innym zestawem znaków przyjęła polskie litery i emoji.
- Plik nigdy nie usuwa tabeli. Tabela, która już jest, sprawia, że `CREATE TABLE` się nie uda, a wiersze trafiają do istniejącej tabeli.

Co dzieje się w bazie, zmierzone na PostgreSQL 18, MySQL, MariaDB 12, SQL Server 2025, SQLite 3.53, Oracle 21c i Oracle 26ai:

- Każdy wiersz przepisu bez uszkodzeń się wczytuje, poza trzema przypadkami niżej. Wiersz zepsuty baza przyjmuje albo odrzuca według typu, klucza lub warunku, który łamie, a wiersze odrzuconego rodzica odrzuca ich klucz obcy.
- SQL Server liczy w `nvarchar(n)` znak taki jak emoji jako dwa, więc wartość n znaków z emoji może zostać odrzucona.
- SQLite trzyma ułamek jako liczbę zmiennoprzecinkową, więc `12.30` wraca jako `12.3`. Nie sprawdza długości `varchar(n)`, a klucze obce sprawdza dopiero po `PRAGMA foreign_keys = ON`.
- Oracle mieści w kolumnie `varchar2` najwyżej 4000 bajtów, niezależnie od liczby znaków, więc wartość bliska 4000 znaków, w której są litery spoza angielskiego, może zostać odrzucona.
- Oracle przyjmuje niektóre zepsute wartości, które inna baza by odrzuciła: `1.6` w kolumnie liczb całkowitych zaokrągla do `2`, `2020/01/02` czyta jako datę, a `20-01-02` jako dzień w roku 20. Pusty tekst w kolumnie `NOT NULL` odrzuca, bo czyta go jako `NULL`.
- MySQL i SQL Server porównują tekst poza kluczem bez względu na wielkość liter, więc `FREE` przechodzi warunek dla `free`.
- `validate` odrzuca tabele, których baza by nie utworzyła: w MySQL klucz dłuższy niż 3072 bajty, wiersz dłuższy niż 65 535 bajtów (4 bajty na każdy znak kolumny tekstowej) albo tabelę, której ograniczeniom MySQL nadałby nazwy dłuższe niż 64 bajty, w SQL Server tekst dłuższy niż 4000 znaków w kluczu, a w Oracle taki sam tekst w kluczu albo klucz główny dłuższy niż 6398 bajtów, czyli najwięcej, ile przyjmuje Oracle 21c.

## Powiązane tabele

`belongs_to` wskazuje tabelę nadrzędną i to, ile wierszy dostaje każdy jej wiersz. `{ customer: 0-5 }` daje każdemu klientowi od zera do pięciu płatności, a każda płatność niesie klucz swojego klienta w kolumnie nazwanej od tabeli nadrzędnej. `primary_key` wskazuje kolumnę albo kolumny, które identyfikują wiersz, i to ich wartość niesie wiersz podrzędny.

## Reguły między kolumnami

`consistency` przechowuje reguły takie jak `first_name matches: [gender]`, która dopasowuje imiona do kolumny płci. Miasto, jego region i kod pocztowy zgadzają się bez reguły, a `validate` o tym mówi.

## Psucie z przepisu

`policy` mówi, co popsuć, gdy przepis jest uruchamiany: jakie rodzaje uszkodzeń w `layers`, jaki udział wierszy w `rows`, ile wartości w jednym wierszu w `per_row` i których kolumn nie ruszać w `exclude_fields`. [Co psuje](/docs/damage/) wymienia każdy rodzaj.

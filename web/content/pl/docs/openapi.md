---
translatedFrom: 13d1f020d48eea6fd234beae6ee6e8db89ef778a
title: Zrób przepis z pliku OpenAPI
seoTitle: "Dane testowe z pliku OpenAPI: dobre i popsute"
description: "Zamień plik OpenAPI 3 w przepis na dane testowe: realistyczne wartości, które trzymają się długości, wzorców i list twojego API, gotowe do wysłania i psucia."
lead: "`qadg recipe` czyta opis twojego API i zapisuje przepis na dane, które przyjmuje jedna z jego operacji. Przeglądasz go i uruchamiasz jak każdy inny przepis."
---

## Zapisz przepis

Załóżmy, że twoje API jest opisane tak, w pliku `openapi.yaml`:

{{< readme marker="file openapi.yaml" caption="openapi.yaml" >}}

Jedno polecenie zapisuje przepis:

{{< readme marker="run" nth="6" kind="run" output="output" outputNth="5" >}}

Żeby go zachować, skieruj go do pliku. Trafia tam tylko przepis, a rady zostają na ekranie:

```bash
qadg recipe openapi.yaml > recipe.yaml
```

Windows PowerShell 5.1 zapisuje taki plik w UTF-16, którego `qadg` nie czyta. Użyj PowerShell 7 albo zapisz przepis przez `| Set-Content -Encoding utf8 recipe.yaml`.

Plik może być w OpenAPI 3.0, 3.1 albo 3.2, jako YAML lub JSON. `qadg` nie łączy się z siecią, więc jeśli opis jest pod adresem w internecie, najpierw zapisz go do pliku. Opis w starszym formacie Swagger 2.0 trzeba wcześniej przekonwertować.

## Wybierz operację

Przepis dotyczy treści jednego żądania. Gdy dane przyjmuje kilka operacji, wskaż tę, o którą ci chodzi, przez jej `operationId` albo przez metodę i ścieżkę:

```bash
qadg recipe openapi.yaml --operation createCustomer > recipe.yaml
qadg recipe openapi.yaml --operation "PUT /customers/{id}" > recipe.yaml
```

Bez `--operation` program wypisze nazwy, z których można wybrać. Nadają się tylko operacje, które przyjmują JSON.

`--locale pl-PL` daje polskie nazwiska, miejscowości i kody pocztowe. Bez tej flagi są amerykańskie.

## Co program wybiera

- Pole o nazwie `email`, `last_name`, `postalCode` albo `iban` dostaje generator, który tworzy takie wartości. Nazwa może być zapisana na każdy z typowych sposobów.
- Format taki jak `date`, `date-time`, `uuid` albo `uri` daje wartości zapisane w ten sposób.
- Lista pod `enum` staje się listą wartości.
- `minimum`, `maximum` i `multipleOf` stają się zakresem liczb.
- Obiekt wewnątrz treści staje się polami takimi jak `address.city`, a lista obiektów osobną tabelą, której rekordy trafiają do środka.

Zanim generator zostanie wybrany, program sprawdza jego wartości z `minLength`, `maxLength`, `pattern` i `enum`. Generator, którego wartości API by odrzuciło, odpada i sprawdzany jest następny.

## Co przejrzeć

To pierwsza wersja. Komentarz nad polem mówi, czego przepis nie mógł spełnić. Najczęściej chodzi o:

- **Listę zwykłych wartości**, na przykład `tags: ["new", "sale"]`. Przepis nie umie jej jeszcze opisać, więc jest pomijana. Jeśli API jej wymaga, `qadg` ostrzega, że każdy rekord zostanie odrzucony, dopóki nie dodasz jej do danych samodzielnie.
- **Treść, która jest tylko listą obiektów**, na przykład `{"users": [...]}`. Przepis potrzebuje pola obok listy, więc dla takiej operacji `qadg` go nie zrobi i powie dlaczego.
- **Regułę, której nie ma w opisie.** `qadg` wie tylko to, co stoi w pliku. Gdy twój kod sprawdza więcej, niż mówi opis, API odrzuci wartość, o której przepis nie mógł wiedzieć. Odpowiedź API zwykle wskazuje to pole.
- **Wybór między kształtami**, czyli `oneOf` albo `anyOf`. Przepis opisuje pierwszy z nich.
- **Wzorzec, do którego nie pasuje żaden generator.** Pole dostaje znaki zgodne ze wzorcem, ale bez znaczenia, a ty możesz znać lepsze wartości.
- **Liczbę rekordów.** Jest ich 50, dopóki nie zmienisz `count`.

## Wyślij dane, a potem je popsuj

`qadg` wypisuje następne polecenie, z adresem, metodą i tokenem, które podaje twój opis. Co ono robi, wyjaśnia strona [Wyślij dane do swojego API](/docs/api-requests/).

Najpierw wyślij dane takie, jakie są. API powinno przyjąć każdy rekord. Jeśli część odrzuci, błąd jest w przepisie albo w opisie i łatwiej go zobaczyć, zanim cokolwiek zostanie celowo popsute.

Potem usuń `#` z czterech ostatnich linii przepisu. Od teraz jeden rekord na pięć jest popsuty, a manifest mówi, co API powinno z nim zrobić. Długości i pola wymagane pochodzą z twojego opisu, więc za długa wartość jest za długa według twoich własnych reguł.

## W oknie

Na ekranie Recipe naciśnij Open an OpenAPI file albo upuść plik na okno. Wybierz operację i locale, a przepis pojawi się w polu, gdzie możesz go zmienić. Adres, metoda i token też zostaną wypełnione, a zobaczysz je po wybraniu narzędzia na liście API requests for.

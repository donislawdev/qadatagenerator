---
translatedFrom: 5f109f03b688175f2eb45a9e2cf95ef4137c5a1d
title: Numer dowodu osobistego
seoTitle: "Generator numeru dowodu osobistego do testów i jego cyfra kontrolna"
description: "Jak liczy się cyfra kontrolna numeru polskiego dowodu osobistego i jak wygenerować poprawne numery oraz zepsute, które aplikacja ma odrzucić."
lead: "Numer polskiego dowodu osobistego to trzy litery i sześć cyfr. Pierwsza z cyfr to cyfra kontrolna."
sources:
  - "Wzór dowodu osobistego na gov.pl, strony o e-dowodzie, czytane 8 grudnia 2026."
  - "PRADO, rejestr dokumentów tożsamości Rady Unii Europejskiej, wpisy POL-BO-03001 i POL-BO-04001, czytane 8 grudnia 2026."
---

## Czym jest numer dowodu

Trzy wielkie litery, czyli seria, a po nich sześć cyfr. Na karcie między nimi stoi spacja, jak w `ZZC 108201`. Program zapisuje dziewięć znaków bez spacji i czyta obie postaci. Numer nic nie mówi o osobie, która ma dowód.

## Cyfra kontrolna

Pierwsza z sześciu cyfr to cyfra kontrolna. Każda litera liczy się jako liczba: A to 10, B to 11 i tak dalej aż do Z, które jest 35. Pomnóż trzy litery przez 7, 3, 1, a pięć cyfr po cyfrze kontrolnej przez 7, 3, 1, 7, 3. Zsumuj iloczyny i podziel przez 10. Reszta to cyfra kontrolna.

Dla wzoru dowodu `ZZC 108201` wychodzi 7×35 + 3×35 + 1×12 + 7×0 + 3×8 + 1×2 + 7×0 + 3×1 = 391, więc cyfra kontrolna to 1.

Ustawa o dowodach osobistych nie opisuje, jak zbudowany jest numer. Tę regułę spełniają numery na wzorach dowodu publikowanych przez państwo.

## Poprawne numery do testów

{{< run "qadg quick pl_id_card --count 5 --seed example" >}}

Seria jest losowana ze wszystkich 26 liter. Żadna seria nie jest wydzielona do testów, więc wygenerowany numer może pokryć się z prawdziwym dowodem: trzymaj go w systemach testowych.

## Co aplikacja ma zrobić z zepsutym

Odrzucić numer, którego cyfra kontrolna się nie zgadza, i taki, który nie jest trzema wielkimi literami i sześcioma cyframi. Zmiana jednej cyfry zawsze wychodzi na jaw. Dwie pomyłki nie wychodzą:

- Litera zamieniona na taką, która stoi w alfabecie 10 albo 20 miejsc dalej, jak A, K i U.
- Zamiana dwóch sąsiednich cyfr, które różnią się o 5.

Program nie liczy takiej zamiany jako uszkodzenia i mówi o tym w manifeście.

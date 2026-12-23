---
translatedFrom: 3c66d66d50cdcce15e2c77bb041865dc934b7cc7
title: Sklep w trzech tabelach
seoTitle: "Przepis na sklep w trzech powiązanych tabelach, w JSON"
description: "Przepis na sklep w trzech powiązanych tabelach, klienci, zamówienia i pozycje zamówień, w jednym pliku JSON, z kluczami, listami wartości i pustymi polami."
lead: "Pięćdziesięciu klientów, ich zamówienia i pozycje każdego zamówienia. O liczbie wierszy decydują relacje, a każde dziecko niesie klucz rodzica."
weight: 5
---

`belongs_to: { customer: 0-5 }` daje każdemu klientowi do pięciu zamówień, niektórym żadnego, a `belongs_to: { order: 1-4 }` daje każdemu zamówieniu od jednej do czterech pozycji. W JSON-ie każde zamówienie stoi wewnątrz swojego klienta, a każda pozycja wewnątrz swojego zamówienia, i mimo to każde nazywa rodzica w osobnym polu.

Statusy, plany i ilości pochodzą z list w przepisie, więc to wartości, które twoja aplikacja zna. Sumy, ceny i ilości są liczbami bez cudzysłowu, a siedem kuponów na dziesięć jest pustych, zapisanych jako `null`, żeby pokazać, jak twój kod traktuje brak wartości. Zmień `format: json` na `csv`, a dostaniesz osobny plik na każdą tabelę.

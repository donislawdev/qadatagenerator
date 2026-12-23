---
translatedFrom: 7332739192bccc369fbfb2c23864f8536e07ac81
title: Popsuj plik, który już masz
seoTitle: "Popsuj plik CSV, który już masz"
description: "Uruchom qadg corrupt na pliku CSV. Program ustala, co zawiera każda kolumna, mówi dlaczego, psuje kopię i zapisuje, co aplikacja ma zrobić z każdą wartością."
lead: "Do testów na złych danych nie potrzebujesz przepisu. `qadg corrupt` bierze plik CSV, który już masz, psuje jego kopię i zapisuje obok niej manifest."
---

## Uruchom

{{< readme marker="run" nth="4" kind="run" output="output" outputNth="2" >}}

Twój plik zostaje taki, jaki był. Popsuta kopia to `customers.corrupted.csv`, zapisana obok manifestu.

Plik musi być zapisany w UTF-8. W Excelu to pozycja „CSV UTF-8” na liście typów pliku. Zwykły CSV z Excela używa kodowania danego kraju, w Polsce Windows-1250, i gdy w takim pliku jest litera typu ł albo é, `qadg corrupt` go odrzuca i podaje pierwszą linię, w której to widać.

## Co program ustala o twoich kolumnach

Nic w zwykłym pliku CSV nie mówi, co zawiera kolumna, więc `qadg corrupt` patrzy na wartości i na nagłówek. Kolumnę, której każda wartość przechodzi walidację numeru karty i nie przechodzi walidacji żadnego innego systemu z cyfrą kontrolną, uznaje za numery kart. Dla każdej kolumny program mówi, co ustalił i dlaczego, jak w liniach wyżej, i wypisuje to, czego nie umiał ustalić, zamiast zgadywać.

Kody bezpieczeństwa i daty ważności kart program rozpoznaje po nagłówku, bo same wartości mogłyby być czymkolwiek. Jeśli plik ma dokładnie jedną kolumnę z numerami kart, a obok niej kolumnę o nazwie `cvc`, `cvv`, `kod_cvc`, `expiry`, `expiry_date`, `valid_thru` albo `data_ważności`, program psuje te wartości jak dane karty. Pod każdym innym nagłówkiem traktuje je jak zwykły tekst.

Uszkodzenie, które wymaga czegoś, czego twój plik nie ma, na przykład kolumny z datami, jest pomijane. Manifest wymienia każdy pominięty rodzaj uszkodzenia, z powodem.

## Wybierz, co popsuć

`--layers` jest wymagane, więc to zawsze ty wybierasz, co atakować. [Co psuje](/docs/damage/) wymienia każdą grupę i każdy rodzaj uszkodzenia w niej. `--rows` ustala udział wierszy do popsucia, domyślnie 5%. Te wiersze dostają tylko takie uszkodzenia, które da się zrobić w twoich kolumnach.

`--dry-run` pokazuje, co program ustalił, ile wierszy by popsuł i jak, i niczego nie zapisuje. W małym pliku mały udział może nie wylosować żadnego wiersza i wtedy mówi o tym zarówno przebieg próbny, jak i prawdziwy.

## Wszystkie flagi

{{< command-flags name="corrupt" >}}

## W oknie

Ekran Damage a file robi to samo: otwórz plik CSV, zobacz, co zawiera każda kolumna i dlaczego, zaznacz, co popsuć, zobacz, co by się stało, a potem uruchom. Pokazuje też polecenie, które robi to samo, gotowe do skopiowania.

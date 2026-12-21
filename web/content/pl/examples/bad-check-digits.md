---
translatedFrom: 3937db337b7dd7d6ef1e9b851eaa3c37b4ea7771
title: Numery do odrzucenia
seoTitle: "Błędna cyfra kontrolna: numery testowe do odrzucenia"
description: "Przepis, który miesza zepsute numery kart, IBAN, ISBN, EAN, IMEI, VIN i ABA z poprawnymi, oraz manifest, który wskazuje każdą zepsutą wartość."
lead: "Tabela [numerów testowych](/examples/test-numbers/) z zamówionym zepsuciem w jednym wierszu na pięć. Twoja aplikacja ma odrzucić każdą zepsutą wartość, a manifest mówi, które to są."
weight: 6
---

Uszkodzenia są takie, jakie robi człowiek przy przepisywaniu numeru albo system przy jego kopiowaniu: cyfra kontrolna przesunięta o jeden, zamienione dwie cyfry, numer karty, w którym arkusz kalkulacyjny zamienił ostatnią cyfrę na 0, numer ABA z puli, której nikt nie wydaje. Każde zachowuje długość i znaki poprawnego numeru, więc wyłapie je tylko prawdziwe sprawdzenie.

Zaimportuj plik, a potem daj poleceniu [`qadg verify`](/docs/verify/) manifest i zapis tego, co twoja aplikacja zrobiła z każdym wierszem. Wypisze każdy wiersz, w którym aplikacja zrobiła coś innego, niż mówi manifest.

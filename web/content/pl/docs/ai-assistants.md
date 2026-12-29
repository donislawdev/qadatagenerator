---
translatedFrom: babd60d23001b931993c3e05ad3295a3caac023c
title: Dane testowe przez asystenta AI
seoTitle: "Serwer MCP do danych testowych: Claude, Copilot, Codex"
description: "Dzięki qadg mcp Claude, Copilot, Codex i inni asystenci AI planują dane testowe, tworzą je i sprawdzają wyniki, tylko w folderach, które im otworzysz."
lead: "Mówisz, czego potrzebuje twój test, a asystent planuje dane, tworzy pliki i odczytuje właściwe odpowiedzi z manifestu. Działa tylko w folderach, które mu otworzysz, i nie może nic, dopóki mu nie pozwolisz."
---

## Przygotowanie

Potrzebujesz aplikacji z asystentem, która działa na twoim komputerze i umie uruchamiać serwery MCP. MCP to sposób, w jaki takie aplikacje korzystają z innych programów. Serwerem jest samo `qadg`, więc nie trzeba niczego doinstalowywać.

**1. Pozwól na to.** Otwórz folder, w którym trzymasz dane testowe. Musi już istnieć:

```bash
qadg mcp allow act --folder ./test-data
```

Z `allow read` zamiast `allow act` asystenci mogą planować dane i czytać pliki w tym folderze, ale żadnego nie utworzą.

**2. Dodaj program do swojej aplikacji.** To polecenie wypisuje tekst dla aplikacji i mówi, gdzie go wkleić:

```bash
qadg mcp config claude-code
```

Można podać `claude-desktop`, `claude-code`, `vs-code`, `codex`, `gemini-cli`, `grok-build`, `kimi-code` albo `qwen-code`. Dla każdej innej aplikacji `qadg mcp config other` wypisuje polecenie i jego argument do wpisania.

**3. Poproś o coś.** Zwykłymi słowami:

- Zrób 50 klientów z numerem PESEL i adresem e-mail, popsuj co dziesiąty wiersz i zapisz ich jako CSV w moim folderze z danymi testowymi.
- Przeczytaj manifest i napisz test, który sprawdza każdy wiersz, jaki mój import powinien odrzucić.
- Zrób przepis z openapi.yaml i żądania dla Postmana, które idą na http://localhost:3000.
- Które z tych numerów IBAN są błędne i dlaczego?

Dwa pierwsze kroki można też zrobić w oknie, na ekranie Settings.

## Co mu wolno

| Pozwolono na | Asystent może |
|---|---|
| nic | tylko dowiedzieć się, jak mu na coś pozwolić |
| `read` | wypisać, co umie zrobić `qadg`, sprawdzić wartości, zaplanować zestaw danych albo uszkodzenia i pokazać ci pierwsze wiersze, a także czytać przepisy, pliki CSV, manifesty i opisy API w otwartych folderach |
| `act` | to wszystko, a do tego zapisywać pliki z planu i przepisy w otwartych folderach |

Nigdy nie nadpisuje pliku i żadnego nie usuwa. Nie wyjdzie poza otwarte foldery, także przez dowiązanie w jednym z nich, i nie zmieni tego, na co mu pozwolono. Jeśli plik, który miał popsuć, zmienił się od czasu planu, musi zaplanować wszystko od nowa.

Ma polecenie pokazać ci plan, zanim utworzy pliki. Większość aplikacji pyta też o zgodę przed każdym jego krokiem i to pytanie warto czytać.

## Co opuszcza twój komputer

`qadg` nie otwiera żadnego połączenia z siecią. Z aplikacją asystenta jest inaczej: to, co asystent przeczyta, trafia do firmy, która go prowadzi, razem z wierszami pliku, o który go zapytasz.

Dlatego otwórz folder, w którym są dane testowe i nic więcej. Folderu z danymi prawdziwych klientów nie otwieraj. `qadg` odmawia otwarcia całego dysku, całego folderu domowego i folderów na innym komputerze.

Plik od kogoś innego może też zawierać tekst napisany po to, żeby wprowadzić asystenta w błąd. Otwarte foldery wyznaczają granicę tego, do czego taki tekst mógłby dotrzeć przez `qadg`.

## Cofnięcie zgody

```bash
qadg mcp status
qadg mcp deny act
qadg mcp deny --folder ./test-data
qadg mcp deny
```

`status` mówi, na co teraz pozwalasz. Dwa następne polecenia cofają zgodę na tworzenie plików i zamykają jeden folder, a ostatnie cofa wszystko. Każde działa od następnej prośby asystenta i zatrzymuje to, co akurat tworzy. Niczego nie trzeba uruchamiać ponownie.

## Gdy coś trwa za długo

Jeden krok asystenta może trwać 45 sekund, bo niewiele później aplikacje przestają czekać. Większy zestaw danych zostaje przerwany, nic po nim nie zostaje, a asystent podaje ci polecenie, które utworzy go w terminalu, gdzie limitu nie ma.

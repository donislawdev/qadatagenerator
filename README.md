# QA Data Generator - good test data, bad test data, and the right answer for each
<p align="center">
  <b>Follow me:</b>
  &nbsp
  <a href="https://discord.gg/bDTu8HX"><img src="https://cdn.simpleicons.org/discord/5865F2" alt="Discord" height="26" align="absmiddle"></a>
  &nbsp
  <a href="https://facebook.com/donislawdev"><img src="https://cdn.simpleicons.org/facebook/0866FF" alt="Facebook" height="26" align="absmiddle"></a>
  &nbsp
  <a href="https://x.com/donislawdev"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.simpleicons.org/x/FFFFFF"><img src="https://cdn.simpleicons.org/x/000000" alt="X (Twitter)" height="26" align="absmiddle"></picture></a>
  &nbsp
  <a href="https://bsky.app/profile/donislawdev.bsky.social"><img src="https://cdn.simpleicons.org/bluesky/0285FF" alt="Bluesky" height="26" align="absmiddle"></a>
  &nbsp
 <a href="https://store.steampowered.com/developer/DonislawDev"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.simpleicons.org/steam/FFFFFF"><img src="https://cdn.simpleicons.org/steam/000000" alt="Steam" height="26" align="absmiddle"></picture></a>
</p>

[![License: GPLv3](https://img.shields.io/badge/License-GPLv3-blue.svg)](LICENSE)
![Platform: Windows](https://img.shields.io/badge/platform-Windows-0078D6)
![Platform: Linux](https://img.shields.io/badge/platform-Linux-FCC624)
![Platform: macOS](https://img.shields.io/badge/platform-macOS-000000)
![Status: early development](https://img.shields.io/badge/status-early%20development-orange)

**QA Data Generator** makes test data for QA engineers and developers, and then breaks it on purpose.

You describe your tables in a short YAML recipe, say a thousand customers with up to five payments
each, and get them as CSV, JSON or SQL. The values agree with each other: first names fit the gender
column, the city, state and ZIP code belong together, and every card number, ISBN or VIN carries a
correct check digit. Data like that gets past your validation instead of failing on the first screen.

Then it breaks the data, a dataset it made or a CSV file you already have, and writes a manifest
beside it. For every value it changed, the manifest says what your application should do with it:
reject the card number whose check digit is off by one, accept the customer called O'Brien. Your test
reads the answer from that file instead of you writing it by hand. A desktop window and a command
line, over one engine.

⭐ **If it found a bug before your users did, leave a star.** That is how the next tester who needs it
finds out it exists.

**What it can do**

- **Whole datasets from a recipe** - describe your tables, how many rows each one has and how they
  relate, in one YAML file. A customer can have zero to five payments, every payment points at its
  customer, and one command writes all of them.
- **Values that agree with each other** - a first name fits the gender, a city, state and ZIP code
  belong together, and a Polish national ID number carries the same birth date and gender as the
  columns beside it.
- **Identifiers that pass validation** - card numbers, ISBN, EAN, IMEI, VIN, US social security and
  routing numbers, and national numbers for Poland, all with correct check digits. Card numbers are
  only the published test numbers.
- **Damage on purpose, with the answer** - a check digit off by one, two digits swapped, a card
  number a spreadsheet has spoiled, a date that does not exist, a value longer than its column
  allows, an empty required field, an emoji, an invisible zero-width space. Each damaged value goes
  into the manifest with what your application should do about it.
- **Valid values your app may wrongly refuse** - O'Brien, José, 美咲 and the surname Null are real
  names, and the manifest says they should be accepted. A false rejection turns away a real customer.
- **Damage a file you already have** - point `qadg corrupt` at a CSV file. It works out what each
  column holds by looking at the values, says why it decided so, and lists what it could not work
  out rather than guessing.
- **Check what your app did** - `qadg verify` compares the manifest with a record of what your
  application did with each row, lists every row where the two disagree, and ends with an exit code
  your pipeline can fail on.
- **Send the data to your API** - `--requests` also writes every record as a request for Postman,
  Bruno, curl, k6 or JMeter, with the answer each one should get. `qadg` itself sends nothing.
- **Start from your OpenAPI file** - `qadg recipe` reads the description of your API and writes a
  recipe for the data one of its operations takes.
- **Works with your AI assistant** - `qadg mcp` lets Claude, Copilot, Codex and other assistant apps
  plan and make test data for you, only in the folders you open. It is off until you allow it.
- **Same seed, same data** - the same recipe and seed give the same rows and the same damage, byte
  for byte, on any machine. Commit a small recipe instead of large fixture files.
- **Answers your tests can read** - the manifest is JSON, and can also be written as a Gherkin
  Examples table, as CSV or as Markdown.
- **One value in a second** - `qadg quick vin` prints one valid VIN, and `--count 1000` prints a
  thousand.
- **Careful with your files** - a run writes nothing until it has succeeded, an existing file stops
  it unless you add `--overwrite`, and the file you give `qadg corrupt` is never written over.
- **Offline, free, no telemetry** - GPL-3.0, no account, no network connection. The data you
  generate is yours.

<p align="center">
  <img src=".github/media/qa-in-action.webp" width="860" alt="The QA Data Generator window in use. On Quick value the list of kinds is opened, ten test card numbers are made, made again, and one is copied. On Damage a file the kinds of damage are picked and more options are opened. On Recipe the example recipe is scrolled through.">
</p>

<p align="center">
  <img src=".github/media/qa-star.gif" width="860" alt="The Star button on the page of this repository, clicked, turning into Starred.">
</p>

---

## Two minutes with it

### One value

<!-- readme-check: run -->
```
qadg quick vin --count 3 --seed readme
```

<!-- readme-check: output -->
```
1BYT5FU9749011245
C2W0U46N5PEY89060
BFXUMNKG544D46596
```

Without `--seed` every run draws new values. With it, the same values come back every time.
`qadg help generators` lists everything this build can make, and `qadg help vin` says what one
of them writes, whether a value could belong to somebody, and which flags change it.

### A whole dataset

Save this as `shop.yaml`:

<!-- readme-check: file shop.yaml -->
```yaml
version: "0.1"
seed: "readme"
locale: en-US

entities:
  customer:
    count: 1000
    primary_key: ssn
    fields:
      first_name: { generator: first_name, required: true }
      last_name:  { generator: last_name, required: true, max_length: 30 }
      gender:     { generator: gender }
      birth_date: { generator: birth_date }
      ssn:        { generator: ssn, unique: true }
      city:       { generator: city }
      state:      { generator: region }
      zip:        { generator: postal_code }
      plan:       { values: [free, pro, team] }
    consistency:
      - first_name matches: [gender]

  payment:
    belongs_to: { customer: 0-5 }
    fields:
      card: { generator: card }

output:
  format: csv
  dir: ./data
```

Check it, then run it:

<!-- readme-check: run -->
```
qadg validate shop.yaml
qadg generate shop.yaml
```

<!-- readme-check: output 1 -->
```
       customer: state follows city, though no rule says so
       customer: zip follows city and state, though no rule says so
shop.yaml can be used. Understood 2 entities and 10 fields.
A run of it would write 3524 rows in 2 tables.
```

`data/customer.csv` starts like this:

<!-- readme-check: head data/customer.csv -->
```
first_name,last_name,gender,birth_date,ssn,city,state,zip,plan
Joel,Cook,male,1936-11-30,666-18-0253,Saginaw,MI,48601,team
Brady,Santos,male,1985-10-04,666-18-1470,Tryon,NC,28782,pro
Marco,Richardson,male,1966-05-07,666-30-3256,Porterville,MS,39352,free
```

and `data/payment.csv` like this, each payment carrying the key of its customer:

<!-- readme-check: head data/payment.csv -->
```
card,customer
6243030000000001,666-18-0253
378282246310005,666-18-0253
371449635398431,666-18-0253
```

- `belongs_to: { customer: 0-5 }` gives each customer zero to five payments.
- `matches` keeps first names in line with the gender column. City, state and ZIP code agree
  without a rule, and `validate` says so.
- `required` and `max_length` describe your columns. They also tell the damage below what to break.
- `seed` makes the run repeatable. Change it for different data of the same shape.

### Break it on purpose

Add three lines to the recipe:

<!-- readme-check: append shop.yaml -->
```yaml
policy:
  layers: [L2, L3, REV]
  rows: 5%
```

and run it again, asking for the manifest as a Markdown table too:

<!-- readme-check: run -->
```
qadg generate --overwrite --manifest markdown shop.yaml
```

The data comes out as before, with damage in 5% of the rows, and beside it is
`expectation-manifest.json`. A few of its entries:

<!-- readme-check: defects data/expectation-manifest.json -->
| Record | Column | Before | After | Your app should |
|---|---|---|---|---|
| payment 15 | card | `4111111111111111` | `4111111111111112` | reject |
| payment 264 | card | `5555555555554444` | `5555555555554440` | reject |
| customer 266 | birth_date | `1993-11-09` | `1993-11-31` | reject |
| customer 30 | last_name | `Terrell` | `Terrellllllllllllllllllllllllll` | reject |
| customer 177 | ssn | `666-51-4673` | `000-51-4673` | ~ reject |
| customer 189 | first_name | `Thomas` | empty | ~ reject |
| customer 494 | last_name | `Ochoa` | `D'Arcy` | accept |
| customer 334 | first_name | `Carrie` | `美咲` | accept |
| customer 59 | last_name | `Rivas` | `Null` | accept |
| payment 33 | card | `4242424242424242` | `4242 4242 4242 4242` | ~ accept |

`~` marks an answer that depends on the rules of your own application. `qadg verify` reports a
disagreement on one of those and does not fail on it.

### A file you already have

<!-- readme-check: fixture customers.csv -->
<!-- readme-check: run -->
```
qadg corrupt --layers L2,L3,UNI,REV --seed readme customers.csv
```

<!-- readme-check: output -->
```
customers: 1000 rows, 6 columns, nothing declared what any of them holds
       first_name taken for a column of string values, because no numbering scheme this build carries accepted 1000 values of this column, and its header is one this build reads as naming given names
       ...
       card taken for a column of card values, because every one of 1000 values of this column was accepted by the card validator, and by no other scheme carrying a check digit
...
customers.corrupted.csv and expectation-manifest.json written to .
50 defects ordered, 45 applied, manifest in expectation-manifest.json
...
25 of the 40 kinds of damage asked for were skipped, and the manifest names each one with the reason
...
```

Your file stays as it was. The damaged copy is `customers.corrupted.csv`. `--layers` is required, so
you always choose what to attack. `--rows` sets the share of rows to damage, 5% unless you say
otherwise. The rows are spent on damage your columns can carry. Damage that needs something the file
does not have, such as a column of dates, is skipped and listed in the manifest with the reason.

`--dry-run` shows what it worked out, how many rows it would damage and how, and writes nothing. On a
small file a small share can pick no row at all, and both a dry run and a real run say so.

### Check what your app did

Import `customers.corrupted.csv` into your application and write down what it did with each row,
one entry per row. A few lines at the end of your test can write it. Three of the entries:

<!-- readme-check: response response.json customers.corrupted.csv -->
```json
{
  "spec_version": "0.3",
  "rows": [
    { "row": 166, "verdict": "accepted" },
    { "row": 167, "verdict": "accepted" },
    { "row": 323, "verdict": "rejected", "code": "INVALID_NAME" }
  ]
}
```

<!-- readme-check: run exit=4 -->
```
qadg verify expectation-manifest.json response.json
```

<!-- readme-check: output -->
```
compared 45 entries against what the application did
...
error: row 167, card: accepted although it should have been rejected. The value was taken. ...
...
error: row 323, last_name: rejected although it should have been accepted. The application answered INVALID_NAME
...
```

It ends with exit code 4. Row 167 is a card number with two digits swapped that got in, and row 323
is O'Connor, who was turned away. A line starting with `error:` is what fails the run. One starting
with `warning:` does not: it is a disagreement on an answer that depends on your own rules, or
something the record was not enough to settle.

The record can also be a CSV file with the columns `row` and `status`, where `status` is the HTTP status
your API answered with. The whole format is in
[spec/application-response.md](spec/application-response.md).

### Send the data to your API

`--requests` also writes every record as a request for a tool you know: `postman`, `bruno`, `curl`,
`k6` or `jmeter`. `--url` says where the requests go:

<!-- readme-check: run -->
```
qadg generate --overwrite --requests curl --url http://localhost:8080/customers shop.yaml
```

<!-- readme-check: output -->
```
...
1000 requests for curl, to be sent with
  in data: curl --config requests.curl
the answers will be in results.csv, to be compared with qadg verify expectation-manifest.json results.csv
```

`qadg` sends nothing. The last lines are the two commands to run next. Each request is one customer
as JSON, with the customer's payments inside. In Postman, Bruno, k6 and JMeter every request also
checks its own answer, so a damaged customer your API took is a failed test there.

`qadg corrupt` takes the same flags for a CSV file of yours. Add `--types quantity=integer` for the
columns your API expects as numbers, because without it every value is sent as text.

No application at hand? [examples/api](examples/api/README.md) has a small one with four mistakes in
it, and walks through finding them.

### Start from your OpenAPI file

If your API is described in OpenAPI 3, `qadg recipe` writes the recipe for you. Say this is your
`openapi.yaml`:

<!-- readme-check: file openapi.yaml -->
```yaml
openapi: 3.0.3
info: { title: Shop, version: "1.0" }
servers:
  - url: http://localhost:8080
paths:
  /customers:
    post:
      operationId: createCustomer
      requestBody:
        content:
          application/json:
            schema:
              type: object
              required: [email, plan]
              properties:
                email: { type: string, format: email }
                plan: { type: string, enum: [free, pro] }
                first_name: { type: string, maxLength: 30 }
                invites: { type: integer, minimum: 0, maximum: 5 }
```

<!-- readme-check: run -->
```
qadg recipe openapi.yaml
```

<!-- readme-check: output -->
```
...
version: "0.1"
locale: en-US
entities:
  customers:
    count: 50
    fields:
      email: { generator: email, required: true }
      plan: { values: ["free", "pro"], required: true }
      first_name: { generator: first_name, max_length: 30 }
      invites: { type: integer, min_value: 0, max_value: 5 }
output:
  format: json
...
a recipe with 4 fields in 1 table. Save it to a file, look it over, and make the data and the requests with
  qadg generate recipe.yaml --out data --requests curl --url http://localhost:8080/customers
```

`qadg recipe openapi.yaml > recipe.yaml` saves it. Only the recipe goes to the file, and the advice
stays on the screen. Look it over first: a comment above a field says what the recipe could not
follow. When several operations take data, pick one with `--operation createCustomer`.

### In the window

`qadg-gui` puts the same engine in a window, with a screen for each kind of work:

- **Quick value** - pick what to generate and get ten values to copy.
- **Recipe** - write or paste a recipe. It is checked as you type, shows what it describes, and runs
  when you ask.
- **Damage a file** - open a CSV file, see what each column holds and why, pick what to damage, see
  what would happen, then run it.
- **Check values** - paste numbers and other values, and see whether each is correct and why not.
- **Check results** - open a manifest, go through every ordered defect, and compare it with what your
  application did.

Recipe and Damage a file can write the requests for your API too. Pick the tool in the list named
API requests for. Recipe also opens the OpenAPI file of your API and makes a recipe from it.

![The Recipe screen of qadg-gui checking the shop.yaml recipe from this page, with the files a run would write and the first rows of customers](web/assets/window/recipe-website.png)

### With an AI assistant

Claude, Copilot, Codex, Gemini CLI and other assistant apps on your computer can use `qadg` through
MCP, the way such apps use other programs. You say what your test needs, and the assistant plans the
data, makes the files and reads the right answers from the manifest.

It is off until you allow it. Open a folder you keep for test data, then add `qadg` to your app:

<!-- readme-check: fixture test-data -->
<!-- readme-check: run -->
```sh
qadg mcp allow act --folder ./test-data
qadg mcp config claude-code
```

The second command prints the text for the app and says where it goes. `qadg mcp --help` lists the
apps. With `allow read` in place of `allow act` an assistant can plan and read, and make no files. The
Settings screen of the window does all of this too.

An assistant works only in the folders you open. It never writes over a file or deletes one, and
`qadg mcp deny` takes everything back. `qadg` itself sends nothing, but what an assistant reads goes to
the company that runs it, so do not open a folder with real data in it.
[The guide](https://qadatagenerator.donislawdev.com/docs/ai-assistants/) says more.

---

## Download and run

Take the archive for your system from the
[latest release](https://github.com/donislawdev/qadatagenerator/releases/latest) and unpack it. The
programs run from the folder you unpack them to, with no installer and no administrator rights. On
Windows on x64 you can [install it](#install-it-on-windows) instead.

| Your system | The command line, `qadg` | The window, `qadg-gui`, with `qadg` beside it |
|---|---|---|
| Windows on x64 | `qadg_<version>_windows_amd64.zip` | `qadg-gui_<version>_windows_amd64.zip` |
| Windows on Arm | `qadg_<version>_windows_arm64.zip` | not built |
| Linux on x64 | `qadg_<version>_linux_amd64.tar.gz` | `qadg-gui_<version>_linux_amd64.tar.gz` |
| Linux on Arm | `qadg_<version>_linux_arm64.tar.gz` | not built |
| macOS on Apple silicon | `qadg_<version>_macos_arm64.tar.gz` | `qadg-gui_<version>_macos_arm64.tar.gz` |

There is no build for Macs with an Intel processor.

**On Windows** the programs and the installer are signed with a code signing certificate. The
window's archive also has an `opengl` folder, a software renderer the window draws with when the
graphics driver offers no OpenGL, such as in a virtual machine or over a remote desktop. Keep it
beside `qadg-gui.exe`.

**On macOS** each program is inside an application bundle, `qadg.app` or `qadg-gui.app`, signed with
an Apple Developer ID and notarised by Apple. Beside each bundle is a link for each program in it, so
you still type `./qadg`. Keep the bundle and its links together: a program copied out of the bundle
on its own is refused, because the signature covers the bundle.

**On Linux** the programs are not signed. The command line is one file that needs nothing else. The
window needs a desktop session with OpenGL.

### Install it on Windows

`qadg-setup_<version>_windows_amd64.msi` installs the window and the command line in
`C:\Program Files\QA Data Generator` for every account on the machine. It puts the window in the
Start menu and that folder on the system `PATH`, so a terminal opened afterwards finds `qadg`.
Installing asks for administrator rights, running the programs does not.

A newer version installs over an older one and closes nothing. If `qadg` or the window is running at
the time, Windows replaces the files and removes the old copy at the next restart. An older version
does not install over a newer one. To remove it, uninstall QA Data Generator in Settings, under Apps.

### Check what you downloaded

`verify-SHA256SUMS.txt` on the release page lists the SHA-256 of every archive and of the
installer. Download it next to what you downloaded, then:

```
sha256sum -c --ignore-missing verify-SHA256SUMS.txt        # Linux
shasum -a 256 -c --ignore-missing verify-SHA256SUMS.txt    # macOS
```

On Windows, `Get-FileHash <file>` in PowerShell prints the SHA-256 to compare with the line of that
file. The notes of every release also say how to check a file with `gh attestation verify`, against
statements GitHub signed about that release.

---

## Build it from source

You need [Go](https://go.dev/dl/) 1.27.5 or newer.

```
git clone https://github.com/donislawdev/qadatagenerator
cd qadatagenerator
go build ./cmd/qadg
go build ./cmd/qadg-gui
```

The first line builds `qadg`, the command line, and needs nothing but Go. The second builds
`qadg-gui`, the window, which also needs a C compiler and the OpenGL headers:

| System | What to install first |
|---|---|
| Windows | a MinGW-w64 `gcc` on your `PATH` |
| macOS | the Xcode command line tools, `xcode-select --install` |
| Debian or Ubuntu | `sudo apt-get install gcc libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev` |

---

## When the window cannot open on Windows

On a Windows computer that gives the window no OpenGL, such as a virtual machine without 3D
acceleration, a remote desktop session or a server, `qadg-gui` can draw with the processor instead
of the graphics card. For that it needs Mesa, a software renderer, in a folder named `opengl` beside
`qadg-gui.exe`. The window's archive for Windows and the installer carry that folder. When you build
the window yourself, run this in Git Bash from the root of the repository after
`go build ./cmd/qadg-gui`:

```
bash .github/scripts/fetch_software_renderer.sh .
```

It downloads the release of Mesa named in `.github/mesa-dist-win` from the releases of
pal1000/mesa-dist-win, about 70 MB, and refuses it unless its checksum is the one written there. Then it puts two files of it and
their licences in `opengl`. It unpacks with 7-Zip when that is installed, and otherwise with the
`tar` that comes with Windows 10 and later.

From then on, when the graphics driver refuses, the window opens drawn in software instead of
saying it cannot open, and its About screen says so. `qadg-gui -software-gl` draws in software on
any computer. Where the driver works, the folder is never used.

---

## What it generates

The generators stand in the same groups as on the Quick value screen of the window. Each group below names a few of
them. [Every generator](https://qadatagenerator.donislawdev.com/docs/generators/) on the website lists all of them,
with what each one produces.

<!-- readme-check: generators -->
| Group | For example | Makes |
|---|---|---|
| People | `first_name`, `last_name`, `gender`, `birth_date` | first and last names that can follow the gender column, and birth dates |
| Places | `city`, `region` | cities and regions from the word lists of the locale. In `en-US` a city and its state agree with the ZIP code in the same row |
| Accounts | `email`, `password`, `bcrypt` | email addresses made of the name in the same row at domains that take no mail, passwords in plain text, and bcrypt hashes of the password in the same row. Passwords come from the seed, so use them for tests only |
| Dates and times | `date`, `time`, `datetime` | dates, times of day and the two together, in the format you choose and from the days and hours you choose, and Unix timestamps |
| Commerce | `sku`, `card_cvc`, `card_expiry` | stock codes in a pattern you choose, card security codes as long as the card in the same row asks for, and card expiry dates from the years you choose |
| International | `isbn`, `ean`, `imei`, `vin`, `bic`, `card`, `uuid`, `currency`, `country_code` | numbers and codes from standards that belong to no one country. Bank codes are test addresses only, card numbers come only from the published test numbers, currency codes are the ISO 4217 codes of currencies in circulation, and country codes are the ones ISO 3166-1 gives to countries today |
| United States | `ssn`, `aba`, `postal_code` | social security numbers that belong to nobody, bank routing numbers and ZIP codes |
| Poland | `pesel`, `pl_id_card`, `nip`, `regon`, `krs`, `iban` | national ID numbers that agree with the birth date and gender, identity card, tax and business numbers, court register numbers no company has been given yet, and bank account numbers |

Every identifier that has a check digit comes with a correct one. Names, cities and regions come from word lists for
`en-US` and `pl-PL`, and `--locale` or `locale:` in a recipe picks one. `qadg help generators` prints
every generator from the program itself.

---

## What it breaks

Damage comes in groups. The window shows the name, `--layers` and `layers:` take the code.

<!-- readme-check: layers -->
| Group | Code | What it does | Your app should |
|---|---|---|---|
| File bytes | `L0` | in requests, sends a correct JSON body and calls it plain text in the `Content-Type` header | reject, marked `~` |
| File structure | `L1` | in JSON, leaves out a closing brace, repeats a key with another value, sends a request with an empty body | reject, or depends on your rules for a repeated key |
| Field format | `L2` | makes a value longer than its column allows, leaves one character out of an identifier, empties a required field, puts letters in a number, writes a date or a time that does not exist such as 30 February, month 13 or 25:00, writes a date in another format than the rest of its column | reject |
| Field format, in JSON | `L2` | leaves out a required key or makes it `null`, puts a number, `true` or `false` in quotes, puts a value in a list, adds a key you do not have, writes a number too large for JavaScript to keep exactly | reject, and keep the large number as it was sent |
| Value meaning | `L3` | moves a check digit by one, swaps two digits, turns the last digit of a card number into a zero the way a spreadsheet does, moves a card expiry date into the past, takes a number from a block that is never issued | reject |
| Rules between fields | `L4` | makes a Polish national ID number disagree with the birth date or gender beside it, gives a card security code a length the card beside it does not use | reject |
| Unicode characters | `UNI` | adds an emoji, a family emoji built from several characters, an invisible zero-width space, a Turkish dotless ı, or writes the same text in another Unicode form | depends on your rules, marked `~` |
| Valid but unusual values | `REV` | puts in a real name that careless validation refuses: O'Brien, José, 美咲, Null, or writes a card number in groups the way the card shows it | accept |

The manifest has the answer for every single value, so the last column is only the usual case.

---

## Recipes

A recipe is a YAML file you keep next to your tests. `qadg validate` reports every problem in it at
once, and the Recipe screen checks it as you type.

| Key | Where | What it does |
|---|---|---|
| `seed` | top | makes the run repeatable |
| `locale` | top | which word lists to draw names and places from |
| `count` | entity | how many rows |
| `belongs_to` | entity | the parent table and how many rows each parent gets, such as `{ customer: 0-5 }` |
| `primary_key` | entity | the column, or columns, that identify a row |
| `consistency` | entity | rules such as `first_name matches: [gender]` |
| `generator` | field | what fills the column |
| `values` | field | a list to draw from, such as `[free, pro, team]`. For numbers, and for `true` and `false`, add a type and keep the quotes, such as `{ type: integer, values: ["1", "2"] }` |
| `pattern` | field | for `generator: sku`, the shape of every value, such as `pattern: "PL-??-####"`. `#` is a digit, `?` a capital letter and `*` either, and every other character stays as written. A pattern the generator cannot draw from is refused with its line. Beside any other generator it is not read, and `qadg validate` lists it as not checked, with the reason |
| `cost` | field | for `generator: bcrypt`, how much work each hash takes, a whole number from 4 to 31 written without quotes, such as `cost: 10`. Each step up doubles the time. Without it the cost is 4. Beside any other generator it is not read, and `qadg validate` lists it as not checked, with the reason |
| `brand` | field | for `generator: card` and `generator: card_cvc`, the card brand to draw for: `any`, `visa`, `mastercard`, `amex`, `discover`, `jcb` or `unionpay`. Without it the brand is `any`. A security code beside a card column follows the card of its row, and its `brand` is used only where that card is empty. Beside any other generator `brand` is not read, and `qadg validate` lists it as not checked, with the reason |
| `grouping` | field | for `generator: card`, how the digits are written: `none`, `spaces` as in `3782 822463 10005`, or `hyphens`. Without it the digits stand together. Beside any other generator it is not read, and `qadg validate` lists it as not checked, with the reason |
| `first_year` and `last_year` | field | for `generator: card_expiry`, the years the dates are drawn from, both included, from 2000 to 2099 and written without quotes, such as `first_year: 2020` and `last_year: 2023` for cards that have expired. Without them the years are 2030 and 2039, whatever the date is today. A first year after the last one is refused with its line. Beside any other generator they are not read, and `qadg validate` lists them as not checked, with the reason |
| `year_digits` | field | for `generator: card_expiry`, how the year is written: `2` as in `03/31`, or `4` as in `03/2031`. Without it the year has two digits. Beside any other generator it is not read, and `qadg validate` lists it as not checked, with the reason |
| `code_format` | field | for `generator: country_code`, how the code is written: `alpha-2` as in `PL`, `alpha-3` as in `POL`, or `numeric` as in `616`. Without it the code has two letters. Beside any other generator it is not read, and `qadg validate` lists it as not checked, with the reason |
| `date_format`, `time_format` and `datetime_format` | field | for `generator: date`, `time` and `datetime`, how the value is written, such as `date_format: DD.MM.YYYY` for `31.12.2026` or `time_format: HH:mm` for `14:05`. `YYYY` is the year, `MM` the month, `MMMM` its name, `DD` the day, `dddd` the day of the week, `HH` the hour, `mm` the minutes, `ss` the seconds, `SSS` the milliseconds and `Z` the offset from UTC. `datetime_format` also takes `unix`, `unix_ms` and `http`. Put a format with a comma or a space in quotes. `qadg help date`, `qadg help time` and `qadg help datetime` list every letter. Without them a date is written as `2026-12-31`, a time as `14:05:00` and the two together with a space between them. Beside any other generator they are not read, and `qadg validate` lists them as not checked, with the reason |
| `first_date` and `last_date` | field | for `generator: date` and `datetime`, the days the values are drawn from, both included, such as `first_date: 2026-01-01`. Without them the days are 2020-01-01 and 2029-12-31, whatever the date is today. A first date after the last one is refused with its line. Beside any other generator they are not read, and `qadg validate` lists them as not checked, with the reason |
| `dates` | field | for `generator: date` and `datetime`, which of those days are drawn: `any`, or `edge` for the ones programs often get wrong, such as the first and the last day of a month and 29 February. Without it every day is as likely as any other. Beside any other generator it is not read, and `qadg validate` lists it as not checked, with the reason |
| `first_time` and `last_time` | field | for `generator: time` and `datetime`, the times of day the values are drawn from, both included, such as `first_time: 08:00` and `last_time: 16:00`. Without them it is the whole day. A range stays within one day, so 22:00 to 06:00 is refused with its line. Beside any other generator they are not read, and `qadg validate` lists them as not checked, with the reason |
| `utc_offset` | field | for `generator: datetime`, the offset written where `datetime_format` has `Z`, such as `utc_offset: +01:00`. The time stays as drawn. Without it `Z` is written as the letter Z, which means UTC. With a format that has no `Z` it is refused with its line. Beside any other generator it is not read, and `qadg validate` lists it as not checked, with the reason |
| `type: date`, `type: time` or `type: datetime` | field | a random date, time or both, the same as the generator of that name and with the same keys |
| `type: integer` or `type: decimal` | field | a random number: a whole number from 0 to 999999, or one with two decimal places from 0.00 to 999.99 |
| `type: boolean` | field | `true` or `false`, each as likely as the other |
| `type: uuid` | field | a random UUID, the same as `generator: uuid` |
| `min_value` and `max_value` | field | the smallest and the largest number a `type: integer` or `type: decimal` field draws, both included, such as `min_value: 1` and `max_value: 10`. Either can be left out, and either can be negative |
| `unique` | field | no value repeats |
| `required` | field | the column is never empty |
| `max_length` | field | the longest value allowed, counted in characters unless `counted_in` says `bytes` or `graphemes` |
| `empty` | field | the share of rows left empty, such as `15%`. In `sql` an empty cell is `NULL`, and in `json` and `jsonl` it is `null` |
| `policy` | top | what to damage: `layers`, the share of `rows`, `per_row` and `exclude_fields` |
| `output` | top | which files a run writes and where, with the keys below |
| `format` | output | `csv`, the default, `json`, `jsonl` for JSON with one record on each line, or `sql` for INSERT statements. In `json` and `jsonl` a column of numbers, or of `true` and `false`, holds them without quotes, and a dot in the name of a field opens an object, so `address.city` becomes `"address": {"city": "Rome"}` |
| `dialect` | output | for `sql`, the database the statements are written for: `postgresql`, `mysql` (MySQL and MariaDB), `sqlserver`, `sqlite` or `oracle`. `sql` needs one |
| `create_tables` | output | for `sql`: `true` starts each table with a `CREATE TABLE` typed from the recipe, with its keys and checks, and `false`, the default, fills tables that are already there |
| `dir` | output | the folder the files go to, relative to where you run `qadg`. `--out` takes its place, and the Recipe screen writes to the folder chosen at its top |
| `delimiter` | output | for `csv`, the one character between values: a comma when left out, or any other in quotes, such as a semicolon or a tab written `"\t"`. A double quote and a line break are refused |
| `file_per_entity` | output | for `json`, `jsonl` and `sql`: `true` writes a file per table, such as `customer.json`. `false`, the default, writes one `dataset.json` with each row's children inside it, one `dataset.sql` with the tables in order, or, for `jsonl`, a file for each table without a parent, with each row's children on its line. `csv` always writes a file per table |
| `encoding` | output | `utf-8`, the only encoding written today |

The [examples](examples/) folder holds ready-made recipes, from one table of people to a shop in three
related tables and data with damage to catch. Its [identifiers](examples/identifiers/) folder has one
for each kind of identifier, with some of the values broken, and its [guides](examples/guides/) folder
has values to refuse, names to accept, Unicode and three related tables. Each one runs as it is.

---

## The manifest

Every damaged value gets an entry: where it is, by table, row and column, which damage it was, the
value before and after, what your application should do, and how sure that answer is. Damage you asked
for that did not happen is there too, with the reason: once for a kind nothing in your data could
carry, and in its row when only that value did not suit it.

The canonical form is `expectation-manifest.json`. `--manifest gherkin`, `csv` or `markdown` writes the
same entries in a second form beside it:

- **Gherkin** - an `Examples` table with one row per applied defect, for a scenario to run.
- **CSV** - everything you asked for, with a column saying whether it was applied and why not.
- **Markdown** - the applied defects as a table, for a review or a pull request.

---

## Using it in CI

Data goes to standard output and the log to standard error. A run that fails writes nothing to
standard output, and `--json` gives a machine readable report for `validate`, `generate`, `verify`,
`--version` and `--license`. `qadg verify --junit report.xml` also writes the comparison as a JUnit
report, which GitLab, Jenkins and most other CI systems show as test results.

| Exit code | Meaning |
|---|---|
| `0` | the run succeeded |
| `1` | a failure of the tool that fits none of the codes below |
| `2` | wrong arguments or an unknown flag |
| `3` | a recipe, manifest or response record is not valid |
| `4` | your application did not do what the manifest says |
| `5` | the recipe is valid, but it cannot be satisfied |
| `6` | a read or a write failed |

`130` and `143` mean the run was stopped by you or by the system. `qadg --help` prints the same table.

---

## Good to know

- **Social security numbers start with 666.** That area is never issued, so a generated SSN cannot be
  anybody's. An application that checks the area will refuse them, valid rows included.
- **Some answers depend on you.** Whether an emoji belongs in a city name is your call. The manifest
  marks those answers `~`, and `qadg verify` reports a disagreement on them without failing.
- **`qadg quick` is the only command whose runs differ.** Without `--seed` it draws a new seed every
  time and names it on the log channel, so a value you liked can be had again.

---

## Questions

### Is it free? Can I use it at work?

Yes. The code is GPL-3.0. Data, files and manifests you generate are yours: they are not covered by
the licence, and you can use them in closed source products and commercial test suites.

### Does it need the internet?

No. It opens no network connection: no account, no telemetry, no update check.

### Will I get the same data on another machine?

Yes. The same recipe and seed give the same bytes on Windows, macOS and Linux, including which rows
were damaged and how.

### Need test files rather than test records?

[Testing Files Generator](https://github.com/donislawdev/TestingFilesGenerator) makes real files in
dozens of formats at any exact size, with a manifest of its own.

---

## Every value is made up

Names, addresses, identifiers, card and account numbers: none of them describe a real person, company
or institution, and no register of real people was used to build them. Where a value looks real,
that is arithmetic, because a test that only ever sees obviously fake data proves nothing about the
day real data arrives. If you recognise one, it is a coincidence.

A generated dataset is safe in a test environment and is not safe to present as a record of anybody.
Mark it as synthetic wherever it travels. `--license` prints the same notice, because a README does
not travel with a file of data. [SECURITY.md](SECURITY.md) lists which numbering schemes have a block
that is never issued and which have none.

---

## Open formats

The damage catalog, the manifest and the record of what your application did are written down, so
that other tools can read and write them too.

| Specification | Version |
|---|---|
| [Corruption catalog](spec/corruption-catalog.md), with its entries in [YAML](spec/corruption-catalog.yaml) | 0.1, draft |
| [Expectation manifest](spec/expectation-manifest.md) | 0.2, draft |
| [Application response record](spec/application-response.md) | 0.3, draft |

---

## Reporting a security problem

[SECURITY.md](SECURITY.md) says how to report a vulnerability privately.

## Licence

| What | Licence |
|---|---|
| The code | GNU GPL v3.0, full text in [LICENSE](LICENSE) |
| `spec/`, the catalog entries included | CC BY 4.0, full text in [LICENSE-spec](LICENSE-spec) |

`qadg --license` prints both, with every third-party component, its version and its licence. The
window shows the same on its About screen.

The command line also contains work by other people: the Go runtime and standard library, two Go
modules, and lists of names and places. Their licence texts and copyright notices are in
[THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md), and `qadg --license` prints the same text at the
end of its report. A check in the source keeps that file equal to what each build of `qadg` links.

The window contains much more: the Fyne toolkit and the modules it brings, the GLFW library in C,
the IBM Plex typefaces, the Lucide icons and the same lists. Their notices are in
[THIRD-PARTY-NOTICES-GUI.md](THIRD-PARTY-NOTICES-GUI.md), and the button Save the third-party
licenses on the About screen writes the same text to a file. The same check keeps that file equal to
what each build of the window links. The file also covers the code the C compiler adds to the window
of its own, and every build of the window checks that this code is still the code the file was
written for.

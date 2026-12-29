# Changelog

Everything a user would notice is recorded here.

The format follows Keep a Changelog and the versions follow Semantic
Versioning. A change that breaks a public contract gets a BREAKING section
first, because this tool has an unusual number of them: mutator identifiers,
manifest fields, recipe keys and exit codes all live in somebody else's
repository once they are released.

## [Unreleased]

### BREAKING

- A column described only as `type: date`, `type: time` or `type: datetime` is
  now filled with random values. It used to stay empty, and `qadg validate` said
  so. If a test of yours relies on the empty column, write `empty: 100%` beside
  the type.
- The same is true of `type: boolean`, which now holds `true` and `false`. A list
  under `values` beside it takes no other words.
- The share of rows to damage is spent only on damage that is possible in your
  data. Before, rows were also given to kinds of damage your data could not
  carry or this version does not build yet, and those rows stayed clean: 10% of
  a file of 200 rows could leave 3 damaged rows. Now almost every chosen row is
  damaged. This is true of `qadg generate` with a `policy`, `qadg corrupt` and
  the window.
  - The same recipe or file and seed damage other values than 0.4.0 did. The
    data itself is the same. If a test of yours counts the damaged values or
    names rows, read the new manifest and update that test.
  - The manifest is now version 0.3. A kind of damage that nothing in your data
    could carry is listed once, with the reason, in a new list called `skipped`
    under `run`. It used to be an entry under `defects` for each row it was
    given. `failure_kind` can now also be `excluded_by_policy`. `qadg verify` and
    the window still read manifests written by earlier versions.
  - The CSV form of the manifest lists skipped damage with an empty row and
    column. It also has a new last column, `only_in`.
- `qadg verify` ends with exit code 4 in two cases where it used to end with 0:
  - Your application rejected every row, also those with no damage in them. That
    is what an expired token looks like, and it proves nothing about validation.
  - A row got no answer: it is missing from the response file, or its verdict is
    the new `error`.
- `format: json` writes values with their types. If your test compares the files
  or reads every value as text, update it:
  - A column of numbers holds `42` and not `"42"`. That is a column of
    `type: integer`, `type: decimal` or of Unix timestamps. Digits that name
    something, such as a ZIP code or a card number, are still text.
  - A cell left empty by `empty` is `null` and not `""`.
  - A dot in the name of a field opens an object, so `address.city` is written
    as `"address": {"city": ...}`. Two fields that would need the same place are
    refused.
- `--json` with `qadg corrupt`, `quick`, `inspect` or `help` is refused with exit
  code 2. They have no JSON output, and used to ignore the flag and leave
  standard output empty.
- For programs that read the published damage catalog:
  - `L2.date.impossible` now applies to times of day as well, and
    `L2.date.wrong_format` requires `schema.calendar-date` in place of
    `date.arithmetic`. `schema.calendar-date` now also means knowing the format a
    column writes its dates in, because `03/04/2026` is a day in March or a day
    in April and nothing in the value says which.
  - `L4.coherence.national_id_vs_birthdate` requires `schema.encoded-birth-date`
    and `L4.coherence.national_id_vs_gender` requires `schema.encoded-gender`, in
    place of `schema.field-relations`. Both are about the identifier of the
    column the damage lands on.

### Added

- Requests to your API. `qadg generate` and `qadg corrupt` take
  `--requests postman`, `bruno`, `curl`, `k6` or `jmeter`, and write every record
  as a request beside the data. `qadg` sends nothing, and says which command
  does.
  - `--url` is where the requests go. Repeat it as `entity=address` when several
    tables are sent. Records that belong to another, such as the lines of an
    order, go inside it.
  - `--method` is `POST`, `PUT` or `PATCH`. `--auth bearer` sends a token the tool
    reads from `QADG_API_TOKEN` when it runs, so no file holds the token.
  - `--accept` and `--reject` say which HTTP statuses mean that your application
    took or refused a record. In Postman, Bruno, k6 and JMeter every request
    checks its own answer by them.
  - `--send-original` sends a damaged record once more without the damage. When
    your application refuses that one as well, the damage was not the reason, and
    `qadg verify` says so.
  - curl and k6 write the answers to `results.csv` and JMeter to `results.jtl`, and
    `qadg verify` reads both.
- `qadg corrupt --types quantity=integer,active=boolean` says what columns of your
  file hold, so requests carry numbers, `true` and `false` instead of text.
- `qadg verify` takes `--accept` and `--reject` too, for an application that
  answers with other statuses than usual.
- The window has all of this. Recipe has a list named API requests for under
  Write the dataset, and Damage a file has the same list under More options, with
  a field named Column types. On Check results the button HTTP statuses sets which
  statuses mean accepted and rejected.
- `examples/api` is a small API with four mistakes in it and a recipe that finds
  them, to try the requests on.
- A recipe from the description of your API. `qadg recipe openapi.yaml` reads
  OpenAPI 3, as YAML or JSON, and writes a recipe for the data one operation
  takes.
  - `--operation` picks the operation, by its `operationId` or as
    `"POST /customers"`. It can be left out when only one takes data. `--locale`
    says where names and towns come from.
  - Generators are chosen by the names and formats in the description, and their
    values are tried against its lengths, patterns and lists. What the recipe
    could not follow is written in a comment above the field.
  - `qadg` warns when the API would refuse every record, because it requires
    something a recipe cannot describe yet, such as a list of plain values.
  - On the Recipe screen use Open an OpenAPI file, or drop the file on the window.
    The address, the method and the token of the requests are filled in from it.
- An AI assistant on your computer can plan and make test data with `qadg mcp`, a
  local MCP server for Claude, Copilot, Codex, Gemini CLI and other assistant
  apps. You say what your test needs, and it plans the data, shows you the first
  rows, makes the files and reads the right answers from the manifest. It can also
  check values, write a recipe from your OpenAPI file and compare a manifest with
  what your application did.
  - It is off until you allow it. `qadg mcp allow read --folder ./test-data` lets
    assistants plan and read in that folder, and `allow act` lets them make new
    files there as well. `qadg mcp status` says what is allowed, and
    `qadg mcp deny` takes it back at once.
  - `qadg mcp config claude-code` prints the text that adds it to an app, with
    the place it goes.
  - An assistant never writes over a file, never deletes one and never leaves the
    folders you opened. `qadg` sends nothing itself, but what an assistant reads
    goes to the company that runs it, so open a folder made for test data.
- A new screen in the window, Settings, with the same permission, the same folders
  and the same text for your app.
- `qadg generate -` and `qadg validate -` read the recipe from standard input, so a
  script can pass one without saving it to a file.
- `format: jsonl` writes one JSON object to a line, which is what bulk imports
  and tools that read a stream take.
- `type: boolean` fills a column with `true` and `false`. In JSON they have no
  quotes, and in SQL they are written the way the chosen database reads them.
  With `create_tables: true` the column is `boolean`, or `bit` in SQL Server and
  text in Oracle.
- `qadg verify --json` prints the comparison as one JSON document, and
  `qadg verify --junit report.xml` writes it as a JUnit report, with one test for
  each damaged value. GitLab, Jenkins and most other CI systems show such a file
  as test results. A file that is already there is left alone unless you add
  `--overwrite`.
- Save the result on the Check results screen writes the same JSON or JUnit file.
- What your application did can be written down as a CSV file of row numbers and
  HTTP statuses, `row,status`. A status from 200 to 299 is read as accepted, 400,
  413, 415 and 422 as rejected, and any other as `error`.
- The response file has a third verdict, `error`, for an application that neither
  accepted nor rejected the row, as when the test was not signed in. `code` can
  be a number, and the values under `stored` can be numbers, `true`, `false` or
  `null`. This is version 0.3 of the response format, and files written to
  earlier versions are still read.
- `qadg verify` names the rows without damage that your application rejected. On
  their own they do not fail the run.
- `qadg generate --dry-run` and the Recipe screen say how many rows would be
  damaged and in how many places, as `qadg corrupt --dry-run` already did.
- The Check results screen lists the kinds of damage a run skipped, each with the
  reason, under About this run.
- Dates and times: the generators `date`, `time` and `datetime` in a recipe,
  with `qadg quick` and on the Quick value screen.
  - Choose how they are written with `date_format`, `time_format` and
    `datetime_format`, such as `DD.MM.YYYY`, `hh:mm A` or
    `YYYY-MM-DDTHH:mm:ssZ`. Names of months and days follow the locale, so
    `D MMMM YYYY` gives `19 July 2023` in `en-US` and `19 lipca 2023` in
    `pl-PL`. `datetime_format` also takes `unix`, `unix_ms` and `http`, the date
    of an HTTP header.
  - Choose the days and hours with `first_date`, `last_date`, `first_time` and
    `last_time`. Without them the days run from 2020-01-01 to 2029-12-31 and
    never depend on today, so the same seed gives the same dates next year.
  - `dates: edge` draws only the days programs often get wrong: the first and
    the last day of a month, 28 and 29 February, 19 and 20 January 2038, and
    both ends of the range.
  - `utc_offset: +01:00` writes that offset where the format has `Z`. Without it
    `Z` is the letter Z, which means UTC.
  - A format that cannot be read is refused with what to write instead. For
    `YYYY-mm-DD` the answer is that `mm` is minutes and the month is `MM`.
- On the Quick value screen the Format list shows every ready format with an
  example, in the language of the chosen locale. Its last choice, own format,
  opens a field that starts with the format picked before it.
- `type: date`, `type: time` and `type: datetime` take the same keys as the
  generators of those names.
- `format: sql` with `create_tables: true` gives a column of times, or of dates
  with times, a type of the chosen database, such as `time`, `timestamp` or
  `datetime2(0)`, when the format is one that database reads. In any other
  format the column is text. A Unix timestamp is a whole number.
- A new kind of damage, `L2.date.wrong_format`: a date in another format than the
  rest of its column, such as `03/04/2025` among dates like `2025-03-04`. An
  application should refuse it. A value that would also be a real date in the
  format of the column is left alone, and the manifest says so.
- `L2.date.impossible` also damages times of day, such as `25:00`, and keeps the
  format of the column, so `28.02.2025` becomes `30.02.2025`.
- New kinds of damage for data written as JSON. A CSV or SQL file cannot show
  them, so there they are skipped with that reason.
  - `L2.json.missing_key` leaves out the key of a required field, and
    `L2.json.null_value` writes `null` in place of its value.
  - `L2.json.number_as_text` and `L2.json.boolean_as_text` put the value in
    quotes, so `42` becomes `"42"`.
  - `L2.json.list_for_value` puts the value in a list, so `"Smith"` becomes
    `["Smith"]`.
  - `L2.json.unknown_key` adds a key your data does not have.
  - `L2.json.number_beyond_precision` writes `9007199254740993`, a correct number
    that JavaScript and many JSON readers turn into `9007199254740992`. Your
    application should give it back as it was sent.
  - `L1.json.duplicate_key` repeats a key with another value.
  - `L1.json.unclosed_brace` leaves the closing brace off one record of a
    `format: jsonl` file or off one request.
  - Two kinds are possible only in requests: `L1.json.empty_body` sends a request
    with nothing in it, and `L0.http.wrong_content_type` sends correct JSON and
    calls it plain text.
- An entry of the manifest about such damage has `json_after`, the exact JSON
  that was written, because `42` and `"42"` are the same text.

### Changed

- In a list with a search field, Enter picks the entry named exactly what you
  typed, then one that begins with it. It used to pick the first entry with the
  typed text anywhere in it, so `date` picked `birth_date`.
- On Windows, the software renderer the window uses when the graphics driver gives
  it no OpenGL is Mesa 26.3.3, a release of fixes.

### Fixed

- `qadg corrupt` and the Damage a file screen changed a value written on two lines
  in a file from Windows. The line end inside the value became a different one,
  with nothing about it in the manifest. The value now stays as it was.
- A run that failed or was stopped could leave behind an empty output folder it had
  made. It now takes back every folder it made.
- `qadg verify` no longer reports your application for a correct answer when one
  row carries two damages, one to reject and one to accept. Rejecting such a row
  settles the first, and the second is listed as not settled.
- An identifier that disagrees with the birth date or the gender beside it is now
  made only in a column whose identifier really follows that date or gender. A
  second identifier in the same table, such as a badge number, could be changed
  instead.

## [0.4.0] - 2026-12-23

### BREAKING

- For programs that read the published damage catalog: `L3.checksum.off_by_one`
  and `L3.checksum.transposed_digits` no longer list the identifiers they
  apply to. They say `providers: [any]` and require `identifier.check-digit`.
  The `identifier` capabilities and `reference.postal-to-place` now describe
  the identifier of the column the damage lands on, not only the run, so a
  program has to check them against that column. One that does not would damage
  US social security numbers, which have no check digit. `qadg` damages the
  same identifiers as before. When it refuses the damage on a column without a
  check digit, the manifest now says that instead of listing the identifiers
  that have one.
- For programs that read the published damage catalog: `L3.range.unassigned`
  no longer lists the identifiers it applies to either. It says
  `providers: [any]` and applies to text columns as well as identifiers, so a
  program has to check `identifier.unassigned-target` against the scheme of
  the column, the same way as for the check digit entries. Before, it named
  US social security numbers and ABA routing numbers.
- The same recipe and seed damage other values than 0.3.0 did, because there
  are six more kinds of damage to choose from. This is true of `qadg generate`
  with a `policy`, `qadg corrupt` and the window. The data itself is the same,
  and so are the rows chosen for damage. If a test of yours names a damaged row
  and what happened to it, read the new manifest and update that test.
- For programs that read the published damage catalog: `L2.date.impossible`
  now applies to text columns as well as dates, and requires
  `schema.calendar-date`. A program has to check that the column holds dates
  before it damages one, because a column of text can hold anything.
- `qadg corrupt` and the Damage a file screen refuse a CSV file that is not in
  UTF-8 and name the first line that shows it. In Excel, save such a file as
  "CSV UTF-8 (Comma delimited)". Before, a file in another encoding, such as
  Windows-1250 with Polish letters in it, was accepted and those letters came
  back broken in the damaged copy. A manifest and a response record that are not
  in UTF-8 are refused as well. A file without such letters works as before.
- `qadg verify` starts a disagreement that fails the run with `error:`. One that
  depends on the rules of your application still starts with `warning:`. If a
  script of yours looks for `warning:` in that output, change it. The exit codes
  are the same.

### Added

- Damage for payment cards, which the manifest explains like any other:
  - a number one character short, such as `411111111111111`. This one also
    works on other identifiers, such as a PESEL or an IBAN.
  - a number a spreadsheet has spoiled, with every digit after the fifteenth
    turned into 0, as Excel does: `4242424242424240`.
  - a correct number written in groups, `4111 1111 1111 1111`, which a form
    should accept because people type it the way the card shows it.
  - a security code of the wrong length for the card in its row, such as three
    digits beside an American Express number.
  - an expiry date that has passed, `03/20`. The year is always 2020, so the
    same seed gives the same file next year.
  - an expiry date in month 13 or month 00, such as `13/31`.

  In the catalog they are `L2.identifier.too_short`,
  `L3.checksum.lost_precision`, `REV.identifier.grouped`,
  `L4.coherence.security_code_vs_card`, `L3.date.expired` and
  `L2.date.impossible`. Whatever they do to a card number, the result is either
  one of the published test numbers in groups or a number that fails its check
  digit, never a number that could be somebody's card.
- `qadg corrupt` and the Damage a file screen recognise the security codes and
  expiry dates of cards by their header, such as `cvc`, `cvv`, `expiry_date` or
  `valid_thru`, in a file with exactly one column of card numbers. The reason
  shown for the column says so. Under another header, or without a column of
  card numbers, they are treated as text.
- A new screen in the window, Check values, under Verify. Paste values into
  the field, one to a line, and a table beside it answers each one as you
  type: the kind it was read as, whether it is valid, and why not. Lines whose
  value fails are marked in the field's margin, and the line numbers in the
  table are the field's own, so a wrong value is easy to find. Pick a row, or
  paste a single value, to see it broken into its parts below the table. Read
  every value as picks one kind for the whole list, like `--kind`. The line at
  the foot is the same check for a terminal, with a Copy command button. It
  names up to ten values, and past ten it reads them from standard input.
- `qadg inspect` says whether values are correct and why not, such as
  `qadg inspect 44051401459`, which answers that the check digit is 9 and
  should be 8. Each value gets a line with the value, the kind it was read as,
  the answer and the reason, apart by tabs. One value is also broken into its
  parts: for a PESEL the date of birth, gender digit and check digit, for an
  IBAN the country, check digits, bank number and account number. For a value
  that is correct it says whether it could belong to somebody. `qadg inspect -`
  reads a list from standard input, one value to a line, and leaves out list
  markers such as `1.` or `-`, so a list pasted from a chat works as it is.
  `--kind pesel` reads every value as that kind. Without it each value says
  what it is, and a value that fits no kind on its own is read as the kind most
  of the list is. It checks how a value is written and whether its check
  digits agree. It never asks a register whether the number was issued.
- A new exit code, 7 `INVALID`, which only `qadg inspect` returns: at least one
  value is wrong, unrecognised, or reads as two kinds that disagree. A value
  whose kind this build does not check, such as an IBAN from outside Poland,
  ends with 0 and is counted apart.
- `qadg help <generator>` describes one generator, such as `qadg help pesel`:
  what it produces, how a value is written and how long it is, whether a wrong
  character is caught by a check digit, whether a value could belong to
  somebody, the flags of `qadg quick` that change it with their limits and
  defaults, the locales it works in, and a command with the value it prints.
  The sentences about the values are the ones the Quick value screen shows.
- On the website, the page of generators shows a card for each generator with
  the same facts, under the same groups as before. A link can point at one
  card, such as `/docs/generators/#pesel`.
- Damage for currency codes. `L3.range.unassigned` now also turns a currency
  code into one no currency is ever given, such as `AAN` from `PLN`, and the
  manifest marks the answer as one that depends on your application. It
  applies when `qadg generate` makes the column. `qadg corrupt` does not tell a
  column of currency codes from other text, so there the manifest records this
  damage as not applied, with the reason.
- A new generator, `country_code`, makes the codes of countries from
  ISO 3166-1, 249 of them and each equally likely. They have two letters, as in
  `PL`. `code_format: alpha-3` writes three letters, as in `POL`, and
  `code_format: numeric` three digits, as in `616`. It is a key in a recipe,
  `--code-format` for `qadg quick` and the Code format list on the Quick value
  screen, and the same seed gives the same countries in every form. The damage
  that writes a code nobody is ever given, `L3.range.unassigned`, works on them
  too and turns `PL` into `AA`, `POL` into `AAL` and `616` into `916`.
- A new generator, `krs`, makes numbers of the Polish National Court Register,
  ten digits such as `0009669577`. They come from the part of the numbering the
  register has not reached, so none of them is the number of a company today.
  The number has no check digit.
- `qadg inspect` and the Check values screen recognise both. A number such as
  `0001286592` is read as a court register number and never as a tax number,
  because the code of a tax office does not begin with 0.
- On the Quick value screen, currency codes now say that they have no check
  digit, and "Public codes": every value is a real code from a public standard
  and names no person, company or account.

- A `bcrypt` generator for password hashes, 60 characters starting with
  `$2a$`. In a recipe it hashes the password of its own row when the table has
  a column with `generator: password`, so a test can sign in with that
  password and the hash checks out. Without such a column it hashes a password
  of its own. The salt comes from the seed, so the same seed gives the same
  hashes. How much work each hash takes is `cost` in a recipe, `--cost` for
  `qadg quick` and the Cost field on the Quick value screen, from 4 to 31 and 4
  when it is not given. Each step up doubles the time. On the Quick value
  screen a hash longer than the list has room for ends in an ellipsis, and
  copying it still copies all of it.

- `card` can draw the test card numbers of one brand and write them in groups.
  `brand` is `any` when it is not given, or one of `visa`, `mastercard`,
  `amex`, `discover`, `jcb` and `unionpay`. `grouping` is `none` when it is not
  given, or `spaces` or `hyphens`, which split the number the way a card is
  printed: groups of four, and 4, 6 and 5 for American Express, such as
  `3782 822463 10005`. Both are keys in a recipe, `--brand` and `--grouping` for
  `qadg quick` and the Brand and Grouping lists on the Quick value screen. A
  grouped number is no longer a plain card number to the rest of the tool.
  Damage to its check digit is not applied, and the manifest says why for each
  such defect. `qadg corrupt` reads a column of grouped numbers as plain text.

- SQL files for Oracle Database. `dialect: oracle` in a recipe,
  `qadg generate --dialect oracle` and the Recipe screen write a file you load
  with `sqlplus user@//localhost:1521/FREEPDB1 @dataset.sql`. With
  `create_tables: true` the file creates the tables too. We loaded such files
  into Oracle 21c and Oracle 26ai and read every value back. Two things work
  differently than in the other databases:
  - Oracle keeps an empty text as `NULL`.
  - A name written in small letters goes into the file in capitals, because
    that is how Oracle names a table created without quotes. So `customer` in a
    recipe fills the table you created as `customer`.

- A new generator, `card_cvc`, makes the security code a payment form asks for
  beside the card number, also called CVV or CID. In a table with a `card`
  column each code fits the card in its row, with no rule to write: four digits
  beside an American Express number and three beside any other. Without a card
  column the length follows `brand`, a key in a recipe, `--brand` for
  `qadg quick` and the Brand list on the Quick value screen. If a recipe gives
  `brand` to a code that already follows a card, `qadg validate` and the Recipe
  screen say that it is used only in rows where the card is empty. The codes are
  random, so a payment provider that expects one fixed code with its test cards,
  as Adyen does, can refuse them.

- A new generator, `card_expiry`, makes the expiry date of a payment card, such
  as `03/31`. The years run from 2030 to 2039 and never depend on today, so a
  dataset stays the same next year. `first_year` and `last_year` move the range,
  both years included, so `first_year: 2020` with `last_year: 2023` gives cards
  that have expired. `year_digits: 4` writes the whole year, as in `03/2031`.
  These are keys in a recipe, `--first-year`, `--last-year` and `--year-digits`
  for `qadg quick`, and two fields and a list on the Quick value screen. A first
  year after the last one is refused before anything is written, and `qadg
  validate` names the line.

### Changed

- `qadg help quick` lists `--pattern`, `--cost` and the new flags for one
  generator in one line each, with the generators that take them, and sends you
  to `qadg help <generator>` for what each may be.
- `currency` moved from the Commerce group to the International group, in the
  window and on the website, because it now follows a standard of its own.
  `qadg help generators` shows it as producing `string (currency)`. The codes
  it draws for a given seed are the same as before.
- The Quick value screen works out values without freezing the window. When
  they take longer than a quarter of a second, it says how many are ready so
  far and Generate turns into Stop. Stop keeps the values that were on screen
  before. The values stay on screen until the new ones are ready.
- The manifest no longer counts on your application taking an unusual value in a
  column of genders or regions, such as the word for a gender written in another
  Unicode form. An application compares those with a list of its own, so refusing
  one is not reported as a fault any more. Such an entry has the confidence
  `soft`, and its rationale says why.

### Fixed

- `qadg corrupt` and the Damage a file screen now refuse a CSV file saved as
  UTF-16 and say so. Windows PowerShell saves output as UTF-16 when you send it
  to a file with `>`. Before, such a file was called a picture or an archive,
  and one with a single column was accepted and came back as garbage.
- `qadg verify` and the Check results screen now read a manifest or a response
  file that starts with a byte order mark, which Windows PowerShell adds when it
  saves UTF-8. A file in UTF-16 is refused with the name of its encoding and how
  to save it again. Before, both were refused over an invalid character that no
  editor shows. `qadg inspect -` names the encoding too.
- On Linux, the Open button of the window that picks a file can be read again.
  Its label was white on an almost white button.
- Opening the About screen no longer makes the window wider when the folder it
  names is long.
- Damage to birth dates in data made from a recipe now includes dates that do
  not exist, such as 31 November. Until now the manifest listed
  `L2.date.impossible` as damage this version could not carry out. In a file of
  your own `qadg corrupt` still reads a column of birth dates as text, so there
  the damage reaches only the expiry dates of cards.
- When a column is too short for any currency code or test card number, the
  message no longer names the locale, because these lists are the same in
  every locale.
- A generator setting written as a list or as a section with keys under it,
  such as `pattern: [A, "##"]`, is now refused on its line, because a setting
  takes one value. Before, `qadg validate` accepted it and the brackets ended
  up in the generated values.
- With `per_row: any` or `--per-row any`, one value is now damaged once at most.
  Before, two kinds of damage could land on the same value. The manifest then
  named a value the file did not hold, and `qadg verify` could report a change
  your application never made. Runs with `any` now damage other values than
  before.
- An empty seed is now the same as no seed, so the run uses the default one.
  Before, `--seed ""` or an emptied Seed field ended the run with an error at
  the very end. A script does this when the variable with the seed is not set. A
  seed made of spaces works too.
- A recipe with two entities whose names differ only in capital letters, such
  as `client` and `Client`, is now refused when each entity gets a file of its
  own. Windows and macOS keep two such names as one file, so with `--overwrite`
  the second table replaced the first and the tool still reported both.
- `qadg quick bic` with a locale that names no country, such as `--locale pl`
  instead of `pl-PL`, is now refused with exit code 2 and the locales to choose
  from. Before, it ended with exit code 1 and a message about an internal
  defect.
- `CONIN$`, `CONOUT$` and `COM` or `LPT` followed by a superscript digit are now
  refused as names of entities, as `CON` already was. On Windows they are
  devices, not files.

### Security

- The tool is now built with Go 1.27.5, which fixes security issues in the
  Go standard library, among them `encoding/json` and `net/http`. Building it
  from source now needs Go 1.27.5 or newer.
- The window is now built on version 2.8.5 of the Fyne toolkit. It fixes a
  flaw on Windows where the text of a notification could run PowerShell
  commands. The window never shows notifications, so the flaw could not be
  reached through this tool, but the fixed code is the code that now ships.

## [0.3.0] - 2026-12-09

### BREAKING

- A share of rows is now that share of the rows. `empty: 90%` over 10 rows leaves 9 of them empty,
  and `rows: 50%` in a policy, `--rows 50%` or 50% on the Damage a file screen damages 5 of 10 rows.
  Each row used to get that chance on its own, so 90% of 10 rows left all 10 empty about one time in
  three, and 50% of 10 damaged exactly 5 only one time in four. A share that is not a whole number of
  rows, such as 15% of 10, gives one of the two nearest counts, 1 or 2, as the seed decides. The
  chosen rows are spread over the whole table. Because of this, the same recipe and seed leave other
  cells empty and damage other rows than 0.2.0 did. A larger `count` still adds rows at the end and
  leaves the first ones, with their empty cells and their damage, as they were.
- `qadg corrupt` refuses a `--locale` this build has no data for. It ends with exit code 2 and
  names the locales it has, `en-US` and `pl-PL`. It used to accept any value and write it into the
  manifest as the locale of the data.

### Added

- Polish identity card numbers: `generator: pl_id_card` in a recipe, `qadg quick pl_id_card` and the
  Quick value screen. A number is three letters and six digits with a correct check digit, and damage
  aimed at check digits breaks it. `qadg corrupt` recognises a column of them, written with or
  without the space the card prints after the letters. No series is set aside for testing, so a
  generated number can match a real card.
- Currency codes: `generator: currency` in a recipe, `qadg quick currency` and the Quick value
  screen, where they stand under a new heading, Commerce. A code is one of the 155 currencies in
  circulation in ISO 4217, such as `PLN` or `USD`, and every one is equally likely in every locale.
  Funds, precious metals and the codes `XTS` and `XXX` are never drawn. A unique column holds at
  most 155 rows, and the run says so before writing anything.
- Bank codes (BIC, also called SWIFT codes): `generator: bic` in a recipe, `qadg quick bic` and the
  Quick value screen. A code is 8 or 11 characters for a bank in the country of the locale, so a
  `pl-PL` dataset gets Polish banks. Every code is a test address with a 0 in the eighth place,
  which SWIFT uses only for its test and training service, so it is never a live code. An
  application that accepts only live codes will refuse them. A BIC has no check digit, so `qadg
  corrupt` does not recognise a column of them, and no damage of this version applies to them yet.
- Stock codes (SKU): `generator: sku` in a recipe, `qadg quick sku` and the Quick value screen.
  With no pattern a code is three capital letters, a dash and five digits, such as `KXR-40213`.
  `pattern: "PL-??-####"` in a recipe, `--pattern "PL-??-####"` with `qadg quick` or the Pattern
  field on the Quick value screen sets your own: `#` is a digit, `?` a capital letter, `*` either,
  and every other character stays as written. A pattern with nothing to draw, a backslash or a
  character outside plain ASCII is refused with the reason, and so is one that begins with
  `=` `+` `-` or `@`, which a spreadsheet would read as a formula. A unique column holds as many
  rows as the pattern has values, and the run says so before writing anything.
- `qadg validate` and the Recipe screen check a setting of a generator, such as `pattern`, and
  report a bad one on its line. A setting the generator does not take is still listed as not
  checked, now with the reason, such as `first_name takes no settings`.
- The Quick value screen says "Test values only" beside bank codes and card numbers, because every
  value of these kinds is one set aside for testing. For card numbers it used to tell you to treat
  them as real data. The screen also says what the mark does not mean: a test value is not
  promised to be one nobody else has.
- Before a run, the Damage a file screen and `qadg corrupt --dry-run` say how many records of the
  file the run would damage and how many defects it would order. The run then reports the same
  number of defects ordered.
- When the share picks no record, which a small share of a small file can do, the screen and the
  dry run say that the damaged copy would be the same as the file, and what to change.
- A run that damaged nothing says why, in the window and on the command line, for `corrupt` and for
  `generate` with a policy.
- Before a run, the Recipe and Damage a file screens, `qadg generate --dry-run` and
  `qadg corrupt --dry-run` say which of the files the run would write are already in the folder, and
  whether the run would stop or replace them.
- `qadg generate --dry-run` names the files a real run would write and the folder they go to, as
  `qadg corrupt --dry-run` already did.
- `qadg verify` names the records your application never answered for, such as `row 50` or
  `rows 61-90`, rather than only counting them. A long list names its first five runs and counts
  the rest.
- `qadg verify --help` says what the response file has to hold, with an example and the address of
  the whole format.
- On the Check results screen, Rows never answered in the heading of the card under the table names
  the rows the response file has no entry for, such as `Rows 5-6`. The button carries how many
  there are, and it is there only when there are some.
- Beside Open application response..., the Check results screen says what a response file is, and
  Response file format shows a record of two rows and what else the file can hold.
- On the Check results screen, Show over the table chooses which entries it lists: all of them,
  all of them with those that need attention first, the entries your application disagreed with or
  never answered for, the ones the comparison could not settle, or the damage the run could not
  apply. Each choice says how many entries it lists.
- On the Check results screen, the card about an entry marks the part of the value that damage
  changed, in bold and underlined, in both the value before and the value after.
- In the recipe editor Ctrl+Home and Ctrl+End go to the start and the end of the recipe, and on
  macOS Cmd+Up and Cmd+Down do. They used to do nothing.
- While a run goes on, the Recipe and Damage a file screens say how many records have been written
  so far, out of how many the run writes.
- The Recipe screen with nothing in the editor offers every recipe of the examples folder, each
  with a sentence saying what it makes. Pressing one puts it in the editor. The screen used to offer
  one recipe of its own.

### Changed

- The Format line on the Quick value screen writes `A` for a letter, `0` for a digit and `X` for a
  letter or a digit. A Polish identity card number reads `AAA000000`, 3 letters and 6 digits. The
  formats of a VIN and a UUID now show `X` where they showed `A`, and still mean a letter or a digit.
- The Damage a file screen shows the share of records as 5% in its field. The field used to be
  empty, and empty meant 5%.
- The Damage a file screen picks the data locale from a list, as the Quick value screen does.
- The heading over the per kind counts in the preview of a run reads "Defects this build can make,
  of those described", so that "3 of 9" no longer reads as a number of damaged values.
- The window is built on version 2.8.4 of the Fyne toolkit. The scroll bar beside a list can now be
  dragged anywhere along its track, not only by the bar itself.
- On Windows, the software renderer the window uses when the graphics driver gives it no OpenGL is
  Mesa 26.3.1. Its `opengl` folder now also carries the licence of zlib, which part of it is built
  from.
- In the window, a run refused because a file is already there now ends with the name of the box
  that allows replacing it, Replace files already there. On the command line the same refusal names
  `--out` and `--overwrite`.
- On the Check results screen, the count of entries that disagree counts each damaged value of a
  record your application never answered for. A record with two damaged values used to count once.
- On Linux, files and folders are chosen in the file chooser of your desktop, the one other programs
  open, with its places, its recent files and its own question before a file is replaced. It speaks
  the language of your desktop. While it is open, the window says so and offers Stop choosing,
  because on some desktops the chooser opens behind the window. A desktop without that chooser gets
  the window's own, as before.
- On Windows, files and folders are chosen in the file chooser of File Explorer, the one other
  programs open, in the language of Windows. It shows the kinds of file the screen asks for with
  their patterns, every file after them, and asks before a file is replaced. A name typed without
  an extension gets the one of the kind shown. Windows Server without its desktop has no such
  chooser and gets the window's own, as before.
- On macOS, files and folders are chosen in the open and save panels of macOS, the ones other
  programs open, in the language of macOS. A list under the files offers the kinds of file the
  screen asks for and All files, and files of other kinds are greyed out until All files is picked.
  The panel asks before a file is replaced, and a name typed without an extension gets the one
  macOS gives that kind, which for a recipe is `.yml`. The window waits until the panel closes.
- The About screen says that the file chooser of your system may keep a list of recent files of its
  own and may still open in the last folder, neither of which Forget changes.
- The Damage a file screen says under Choose a file that it takes a CSV file with a header row.
- A file that is not text, such as a picture or an archive, is refused by `qadg corrupt` and the
  Damage a file screen as not comma separated text, with what to give instead. It used to be
  refused with the words of the parser about a quotation mark on some line. A CSV file with broken
  quoting or a row of the wrong length is refused in plain words, with the line and the column.
- On the Recipe screen the recipe editor takes the whole left column. Write the dataset, with the
  folder, the two settings and the button, moved to the top of the right column, above What it
  describes. The editor shows about twice as many lines as before.
- On the Recipe screen a folder typed without its whole path, such as `out`, goes inside your home
  folder. The card names the whole path the files will be written to, and so do the result of the
  run and the line for a terminal. It used to go inside whatever folder the program was started
  in, which the window did not show.
- A seed drawn by `qadg quick` and the Quick value screen, when you give none, is 16 characters
  instead of 32, so the screen shows it whole in the Seed field. The values a seed gives are as
  random as before, and a seed you give, of any length, gives the same values as before.
- On the Quick value screen, Locale, Gender and Born stand after Generate. Seed and Generate stay in
  place whatever kind you pick. They used to move right when a kind with a locale was picked.
- On the Quick value screen, the line under How many says the whole range, 1 to 100000.
- On the Quick value screen, a request the screen refuses leaves the values you had on screen, and
  says they are from before, as long as the kind, the locale and the gender are the same. The
  values used to disappear at every refusal. Generate with an empty How many marks the field.
- On the Quick value screen, Generate pressed with nothing changed says that the same seed gives
  the same values and that Again draws new ones. It used to look as if it did nothing.
- A recipe that is not valid YAML is refused with the number of the line, a sentence saying what is
  wrong there and what to do, and then the words of the YAML reader. In the window the line is
  marked in the editor. Both used to show only the words of the YAML reader.
- A folder a run cannot write to is refused with the reason in plain words: the account may not
  write there, or a part of the path is a file, which the message names. The words of the system
  follow.
- The command at the foot of every screen is shown whole. A command longer than the window moves
  sideways with the mouse wheel or the scroll bar under it. It used to be cut off, so the end of the
  line, often the path of the file, could not be seen.
- Words for somebody who sees a screen for the first time. The Quick value screen says that values
  may repeat. The Check results screen says in a sentence whether what an entry expects holds for
  every application or depends on the rules of yours. On the Damage a file screen a column of text
  reads "read as plain text", the things the values cannot tell are a list under a heading that
  opens, and a refusal names the kinds of damage the way the tick boxes do.
- The recipe editor no longer lights up when the mouse pointer passes over it. Over the editor the
  pointer still turns into a text cursor, and a ring still shows when the keyboard is in it.

### Fixed

- On the Quick value screen, a number pasted into How many with something other than digits in it,
  such as 10.5 or 1e3, is left out whole, and the screen says why. The field used to keep the digits
  and drop the rest, so 10.5 became 105. The same goes for Born and for a seed longer than 128
  characters. Spaces around a pasted value are taken off.
- On the Quick value screen, after a refused request the line for a terminal no longer offers the
  request the command line refuses too. It shows the line for the values on screen, or none.
  A count over the screen's limit still gets its line, because the command line takes any count.
- On the Damage a file screen, several kinds of damage or a long folder to write to no longer make
  the window taller than the size it opens at. The card with the preview or the result scrolls
  instead, and the panel about the file keeps its title in view under it.
- On the Damage a file screen, a file that cannot be read no longer has the panel about the file
  drawn over the end of the message saying why.
- A click meant for Stop this run that arrives just after the run has ended no longer starts a new
  run. When one of the two buttons takes the place of the other, it waits one second before it
  takes a press, and it looks unavailable while it waits. A double click on Generate this dataset
  or Damage this file starts one run.
- After a run that could not make its folder, the window no longer offers Open folder for a folder
  that is not there.
- On the Check results screen, a file that cannot be read says why beside its name, and in full in
  the card under the table under the heading Why the file could not be read. The reason used to
  stand under Chosen entry and stayed there through every click on an entry. A response file whose
  rows do not fit the manifest is no longer said to be unreadable as a manifest.
- Save as on the Recipe screen and Save the license report as JSON on the About screen no longer
  empty a file you chose to replace before anything is written. The new file is written beside it
  and takes its place in one step, so a save that fails leaves the file you had as it was.
- On the Check results screen, a response file the file chooser could not hand over is said at the
  step of the response rather than at the step of the manifest.
- A panel scrolled down whose content then grows shorter now moves up with it. Content that still
  does not fit is shown down to its end, and content that fits is shown from its top. The panel
  used to keep its old place and show empty space, with the start of the new content above its
  top edge until the wheel moved it. On the Recipe screen, a problem in a recipe pasted while What
  it describes was scrolled down a long preview could not be seen.
- On Windows, the window asks Windows for a dark title bar also when apps are set to light in
  Settings, Personalization, Colors. It used to ask for a light one then, which put a white bar
  over the dark window.
- One press of the space bar on a button, a check box or a list acts once. A check box such as
  Replace files already there used to stay as it was, because the press ticked it and then
  unticked it. A button that moves the keyboard elsewhere used to pass the press on: the space bar
  on an example typed a space in front of the recipe, and on Open with an unsaved recipe it
  answered Save to the question before it could be read.
- On the Recipe screen, a folder or a file that cannot be opened, dropped onto the window, only
  gets a message saying why, and the recipe on the screen stays. The window used to ask first
  whether to save the recipe, and only then say that the dropped item could not be opened.
- On the Damage a file screen, a folder or a file that cannot be read, dropped onto the window
  while another file is open, leaves that file and the result of its last run on the screen. A
  message names the file that stays open and says why the dropped one was not opened. The screen
  used to close the open file and show only that the dropped one could not be read.
- On the Recipe screen, What it describes folds the long lines of a file it shows as it would be
  written, such as SQL. A long line used to make the window wider than it opens, so the editor and
  the card no longer shared it as before.
- The scroll bar of a panel moves with the mouse wheel, as in What it describes on the Recipe
  screen. It used to stay where it was while the wheel moved the text, and jump to its place a
  moment later.
- In the recipe editor, quick clicks in different places each move the cursor. Two of them used to
  select a word, and a third one the whole line. A double click on one word still selects it.

## [0.2.0] - 2026-11-28

First public release.

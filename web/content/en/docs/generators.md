---
title: Generators
seoTitle: "Generators: names, places, cards, ISBN, VIN, SSN"
description: "What QA Data Generator fills a column with: names, places, emails, passwords, dates in any format, UUIDs, test cards, country codes, VIN, SSN and Polish IDs."
lead: "A generator fills a column. A recipe names one with `generator:`, and `qadg quick` prints values of one without a recipe."
---

## Every generator

The generators stand in the same groups as on the Quick value screen of the window. Each card says what `qadg help <generator>` prints for it: what it writes, whether a value could belong to somebody, how a value is written, the flags of `qadg quick` that change it, and a command with the value it prints.

{{< generators >}}

`qadg help generators` prints the same generators from the program itself, in one table, and `qadg help pesel` prints the card of one of them.

## Values that agree with each other

- **People.** First and last names can follow the gender column with `first_name matches: [gender]`.
- **Places.** In `en-US` a city, its state and its ZIP code belong together. In `pl-PL` a town and a voivodeship are drawn apart, and there are no postal codes yet.
- **Polish national ID numbers.** A PESEL carries the same birth date and gender as the columns beside it.
- **Email addresses.** An address is made of the first and last name of its row, with no rule needed: a row for Adam Małyszek gets an address such as `amalyszek@example.org`. A row without those columns gets a name drawn for the address.
- **Card security codes.** A code is as long as the card in its row asks for, with no rule needed: four digits beside an American Express number and three beside any other.

## Check digits and test numbers

Every identifier that has a check digit comes with a correct one. Card numbers are only the test numbers payment providers publish, never a number made up to pass the check digit. Social security numbers start with 666, an area that is never issued, so a generated SSN cannot be anybody's. An application that checks the area will refuse them, valid rows included. [Identifiers](/identifiers/) explains every check digit, and which numbers can match real ones.

## Polish court register numbers

Numbers of the Polish National Court Register (`krs`) have ten digits with the noughts in front, such as `0009669577`. Import the column as text, because read as a number it loses them. The number has no check digit, so an application can check only its length and whether it is all digits, and has to ask the register for the rest. The register gives its numbers in order and had reached `0001286592` on 18 December 2026. The program draws from `0005000000` to `0009999999`, so a generated number does not belong to a company today, and a search in the register finds nothing under it.

## Dates and times

Dates (`date`) are written as `2026-12-31`, times of day (`time`) as `14:05:00`, and the two together (`datetime`) with a space between them. To write them another way, give `date_format:`, `time_format:` or `datetime_format:` in a recipe, or the flag of the same name with `qadg quick`, such as `--date-format`. On the Quick value screen the Format list shows each ready format with an example, and its last choice, own format, opens a field for one of your own.

A format is made of these letters:

| Letters | What they write | Example |
|---|---|---|
| `YYYY`, `YY` | the year | `2026`, `26` |
| `MM`, `M` | the month as a number | `07`, `7` |
| `MMMM`, `MMM` | the name of the month, in the language of the locale | `July`, `Jul` |
| `DD`, `D` | the day of the month | `05`, `5` |
| `dddd`, `ddd` | the day of the week, in the language of the locale | `Sunday`, `Sun` |
| `HH`, `H` | the hour from 0 to 23 | `08`, `8` |
| `hh`, `h` with `A` | the hour from 1 to 12, and AM or PM | `09 PM`, `9 PM` |
| `mm` | the minutes | `05` |
| `ss` | the seconds | `09` |
| `SSS` | the milliseconds | `987` |
| `Z` | the offset from UTC | `Z`, `+01:00` |

Capital letters matter: `MM` is the month and `mm` the minutes, so `YYYY-mm-DD` is refused. `yyyy` and `dd` work as `YYYY` and `DD` do. Words stand between single quotes, as in `D MMMM YYYY 'at' HH:mm`. `datetime_format` also takes three names: `unix` counts the seconds since 1970, `unix_ms` the milliseconds, and `http` writes the date of an HTTP header, such as `Mon, 23 Aug 2021 19:14:20 GMT`. In `pl-PL` the format `D MMMM YYYY` gives `19 lipca 2023`.

The days run from 2020-01-01 to 2029-12-31, and `first_date:` and `last_date:` move that range, both days included. The dates never depend on today, so the same recipe and seed give the same ones next year. `first_time:` and `last_time:` do the same for the hours, such as `08:00` to `16:00`. A range of hours stays within one day.

To draw only the days that programs often get wrong, give `dates: edge`. These are the first and the last day of each month, 28 and 29 February, both ends of your range, and 19 and 20 January 2038, when a time kept as a 32-bit number of seconds runs out. The year 2038 comes only with a `last_date:` that reaches it.

`Z` in a format is written as the letter Z, which means UTC. With `utc_offset: +01:00` it is written as `+01:00`. The time stays as drawn: 08:00 stays 08:00, and only the offset after it changes.

To test what your application does with bad dates, add `policy:` to the recipe with `L2` among its `layers`. The program can write a date or a time that does not exist, such as 30 February or 25:00, and a date in another format than the rest of its column. [What it breaks](/docs/damage/) lists every kind.

## Payment cards

Card numbers (`card`) have 16 digits, or 15 for American Express. To draw the numbers of one brand, give `brand:` in a recipe or `--brand` with `qadg quick`: `visa`, `mastercard`, `amex`, `discover`, `jcb` or `unionpay`. To write the digits in groups, the way a card is printed, give `grouping: spaces`, as in `3782 822463 10005`, or `grouping: hyphens`. On the Quick value screen both are lists beside the chosen generator.

Security codes (`card_cvc`), also called CVV or CID, have four digits for American Express and three for every other brand. In a table with a `card` column each code follows the card in its row. Without one it follows `brand:`, and has three digits when there is no brand either. A code can begin with 0, so import the column as text: read as a number, `072` turns into `72`. The codes are random. Stripe and Checkout.com say any code of the right length works with their test cards, but Adyen gives one fixed code with its own, so a form connected to Adyen can refuse these.

Expiry dates (`card_expiry`) are a month and a year, such as `03/31`. The years run from 2030 to 2039, and `first_year:` and `last_year:` move that range, both years included. The dates never depend on today, so the same recipe and seed give the same ones next year. For cards that have expired, give years that are over, such as `first_year: 2020` and `last_year: 2023`. To write the whole year, as in `03/2031`, give `year_digits: 4`. With `qadg quick` the same settings are `--first-year`, `--last-year` and `--year-digits`. Import this column as text too, because Excel changes a value such as `12/2` to `2-Dec`. Stripe and Checkout.com say any future date works with their test cards, but Adyen gives `03/2030` with its own, so a form connected to Adyen can refuse other dates.

To test what your form does with bad card details, add `policy:` to the recipe. The program can make a number one digit short, a security code of the wrong length for its card, a date in month 13 or a card that has expired. [What it breaks](/docs/damage/) lists them all.

## Email addresses, passwords and UUIDs

Email addresses end in `example.com`, `example.net` or `example.org`. These domains are set aside for documentation and take no mail, so a message your test sends to one reaches nobody. Accents are taken off the letters, so a Polish name gives a plain address. `max_length` shortens an address to no fewer than 13 characters, and a shorter limit is refused before anything is written.

Passwords are written in plain text, 12 to 16 characters long, each with a lowercase letter, an uppercase letter, a digit and one of `! # $ % & * + - = ? @ ^ _`, which is what common password rules ask for. None begins with `=`, `+`, `-` or `@`, which a spreadsheet would read as a formula. In Bash, zsh or PowerShell, put a password in single quotes. `max_length` shortens them to no fewer than 4 characters. Passwords come from the seed, so anybody with your recipe and seed gets the same ones: use them for test accounts, never for a real one.

A bcrypt hash (`bcrypt`) is 60 characters long and begins with `$2a$`, the form most bcrypt libraries read. Put it in a table beside a column with `generator: password` and each hash is the hash of the password in its row, so a test can sign in with that password against the stored hash. Without such a column it hashes a password of its own that is not shown anywhere. The cost is 4, the lowest bcrypt has, unless you give `cost:` in a recipe, written as a number such as `cost: 10`, or `--cost` with `qadg quick`, from 4 to 31. Each step up doubles the time one hash takes, so a high cost over many rows makes a slow run, and Ctrl+C or Stop ends it in the middle of a hash. The salt comes from the seed, so the same recipe and seed give the same hashes. A password longer than the 72 bytes bcrypt reads, which only a `values:` list can hold, is refused rather than cut short, and a `max_length` below 60 is refused before anything is written.

UUIDs are version 4 of RFC 9562, random and in lowercase, and `type: uuid` gives the same values as `generator: uuid`. Nobody issues UUIDs, so there is no issued one a generated value could match. A UUID has no check digit, so damage aimed at check digits leaves it alone. A `max_length` below 36 is refused before anything is written.

## Bank, currency, country and stock codes

Bank codes (`bic`), also called SWIFT codes, belong to a bank in the country of the locale, such as `KJGBPLT0`. Every one has a 0 in the eighth place, which marks a test address and is never given to a live bank, so an application that accepts only live codes will refuse them.

Currency codes (`currency`) are the three letters of ISO 4217, such as `PLN`, `USD` or `JPY`. Every currency in circulation is equally likely in every locale, so a `pl-PL` dataset does not get `PLN` more often than any other. Funds, precious metals and the codes `XTS` and `XXX` are never drawn. Damage aimed at codes nobody is given turns a code into one that begins with `AA`, such as `AAN` from `PLN`. No currency is ever given a code that begins with those letters, so an application that checks codes against the ISO 4217 list should refuse it. One that checks only for three capital letters will take it, and that is why the manifest marks this answer as one that depends on your application. This damage reaches a column made from a recipe. `qadg corrupt` cannot tell a column of currency codes from other text in a file, so there the manifest records it as not applied, with the reason.

Country codes (`country_code`) are the codes ISO 3166-1 gives to 249 countries and territories. They have two letters, as in `PL`, unless you give `code_format:` in a recipe or `--code-format` with `qadg quick`: `alpha-3` writes three letters, as in `POL`, and `numeric` three digits, as in `616`. On the Quick value screen it is the Code format list. The same seed gives the same countries in every form. Every country is equally likely in every locale, so the code does not follow the city or the region in the same row. The list was read on 22 December 2026. Damage aimed at codes nobody is given turns `PL` into `AA`, `POL` into `AAL` and `616` into `916`, and the manifest marks the answer as one that depends on your application, as with currency codes.

Three country codes catch software out. `NA` is Namibia, and pandas reads it as a missing value. `NO` is Norway, and a YAML parser that follows version 1.1 reads it as false when it stands without quotes. `004` is Afghanistan in digits, and a spreadsheet that takes the column for numbers writes it as `4`, so import such a column as text.

Stock codes (`sku`) are three capital letters, a dash and five digits, such as `KXR-40213`, unless you give a pattern. In a pattern `#` is a digit, `?` a capital letter and `*` either, and every other character stays as written, so `PL-??-####` gives values such as `PL-SV-5753`. Give it as `pattern:` beside `generator: sku` in a recipe or as `--pattern` with `qadg quick`, in quotes both times, because a shell reads `#`, `?` and `*`, and in YAML a `#` after a space starts a comment. A pattern is not a regular expression. On the Quick value screen the Pattern field takes it.

## Word lists

Names, cities and regions come from word lists for `en-US` and `pl-PL`. `--locale` or `locale:` in a recipe picks one.

## One value without a recipe

{{< readme marker="run" kind="run" output="output" >}}

`--count` sets how many, and `--seed` makes the values repeatable. Without a seed every run draws a new one and names it on the log channel, so a value you liked can be had again.

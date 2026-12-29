---
title: QA Data Generator
seoTitle: "Test data generator: good data, bad data, expected results"
description: "Generate realistic test data from a YAML recipe, then break it on purpose. Each damaged value comes with what your app should do. Free, offline, CLI and GUI."
hero:
  eyebrow: Test data generator for QA
  title: Good data. Bad data.
  turn: And the right answer.
  lead: "**QA Data Generator** turns a short YAML recipe into whole datasets that pass validation, in CSV, JSON or SQL. Then it breaks them on purpose, and writes beside the data what your application should do with every value it damaged."
  facts:
    - Free and open source, GPL-3.0
    - Offline, no account, no telemetry
    - Windows, macOS and Linux
  good: good data
  should: your app should
  bad: bad and tricky data
  file: expectation-manifest.json
  note: From real runs of qadg quick and qadg corrupt.
recipes:
  eyebrow: Recipes
  title: A whole dataset from one short file
  text: "Describe your tables, how many rows each one has and how they relate. A customer can have zero to five payments, every payment points at its customer, and one command writes all of them."
  points:
    - "`belongs_to: { customer: 0-5 }` gives each customer zero to five payments, each carrying the key of its customer."
    - "`matches` keeps first names in line with the gender column. City, state and ZIP code agree without a rule."
    - "`required` and `max_length` describe your columns, and tell the damage below what to break."
    - "`seed` makes the run repeatable. Change it for different data of the same shape."
  link:
    text: Every key of a recipe
    page: /docs/recipes
damage:
  eyebrow: Damage on purpose
  title: Bad data, and the answer your test needs
  text: "Add three lines to the recipe and the same run damages a share of the rows. Beside the data it writes `expectation-manifest.json`, with an entry for every value it changed: where it is, the value before and after, and what your application should do with it. Your test reads the answer from that file instead of you writing it by hand."
  added: added to shop.yaml
  note: "`~` marks an answer that depends on the rules of your own application. `qadg verify` reports a disagreement on one of those and does not fail on it."
  link:
    text: How the manifest works
    page: /docs/manifest
good:
  eyebrow: Good data
  title: Values that pass validation, and agree with each other
  text: "Every identifier that has a check digit carries a correct one, and card numbers are only the published test numbers. Names, cities and regions come from word lists for the United States and Poland."
  cards:
    - shelf: people
      text: First and last names that can follow the gender column, genders and birth dates.
      examples: [first_name, last_name, gender, birth_date]
    - shelf: places
      text: Cities and regions from the word lists of each locale. In en-US a city and its state agree with the ZIP code in the same row.
      examples: [city, region]
    - shelf: accounts
      text: Email addresses at domains that take no mail, passwords that common password rules accept, and bcrypt hashes of the password in the same row.
      examples: [email, password, bcrypt]
    - shelf: dates
      text: Dates, times of day and Unix timestamps, in the format you choose and from the days and hours you choose.
      examples: [date, time, datetime]
    - shelf: commerce
      text: Stock codes in a pattern you choose.
      examples: [sku]
    - shelf: international
      text: Numbers and codes from standards that belong to no one country, such as book numbers, barcodes, vehicle identities, and currency and country codes. Bank codes are test addresses only, and card numbers come only from the published test numbers.
      examples: [isbn, ean, imei, vin, bic, card, uuid, currency, country_code]
    - shelf: US
      text: Social security numbers that belong to nobody, bank routing numbers, and ZIP codes that agree with the city and state in the same row.
      examples: [ssn, aba, postal_code]
    - shelf: PL
      text: National ID numbers that agree with the birth date and gender, identity card numbers, tax, business and court register numbers, and bank account numbers.
      examples: [pesel, pl_id_card, nip, regon, krs, iban]
  quick: one value in a second
  link:
    text: Every generator
    page: /docs/generators
groups:
  eyebrow: Bad data
  title: Choose what to break
  text: "Damage comes in groups. Pick them in the window or with `--layers`. The manifest holds the answer for every single value, and the badge shows the usual one."
  cards:
    - code: L0
      text: Sends a request whose body is correct JSON and whose header calls it plain text.
      answer: reject
    - code: L1
      text: Leaves the closing brace off a JSON record, repeats a key with another value, or sends a request with an empty body.
      answer: reject
    - code: L2
      text: Makes a value longer than its column allows, writes a date that does not exist, leaves out a required key or puts a number in quotes.
      answer: reject
    - code: L3
      text: Moves a check digit by one, swaps two digits, spoils a card number the way a spreadsheet does, lets a card expire.
      answer: reject
    - code: L4
      text: Makes a Polish national ID number disagree with the birth date beside it, or a card security code with the card.
      answer: reject
    - code: UNI
      text: Adds an emoji, an invisible zero-width space, a Turkish dotless ı, or writes the same text in another Unicode form.
      answer: "~ your rules"
    - code: REV
      text: "Puts in a real name that careless validation refuses: O'Brien, José, 美咲, Null. Writes a card number in groups."
      answer: accept
  link:
    text: Every kind of damage
    page: /docs/damage
yours:
  eyebrow: Your own data
  title: Damage a file you already have
  text:
    - "Point `qadg corrupt` at a CSV file. It works out what each column holds by looking at the values, says why it decided so, and lists what it could not work out rather than guessing."
    - "Your file stays as it was. The damaged copy and its manifest are written beside it."
  links:
    - text: Damage a file you already have
      page: /docs/damage-a-file
pipeline:
  eyebrow: In your pipeline
  title: Check what your application did
  text: "Import the damaged file, write down what your application did with each row, and `qadg verify` lists every row where it disagrees with the manifest. It ends with exit code 4, so your pipeline can fail on it."
  links:
    - text: Check what your app did
      page: /docs/verify
    - text: Using it in CI
      page: /docs/ci
window:
  eyebrow: Desktop window
  title: The same engine, in a window
  text: "`qadg-gui` does the same work without a terminal. Each of these screens does what a command does."
  cards:
    - title: Quick value
      text: Pick what to generate and get ten values to copy.
      command: "`qadg quick`"
      shot: quick-website
      alt: The Quick value screen with ten vehicle identification numbers drawn from the seed readme
    - title: Recipe
      text: Write or paste a recipe. It is checked as you type, shows what it describes, and runs when you ask.
      command: "`qadg validate` and `qadg generate`"
      shot: recipe-website
      alt: The Recipe screen checking the shop.yaml recipe, with the files a run would write and the first rows of customers
    - title: Damage a file
      text: Open a CSV file, see what each column holds and why, pick what to damage, see what would happen, then run it.
      command: "`qadg corrupt`"
      shot: take-website
      alt: The Damage a file screen with customers.csv read column by column and four kinds of damage chosen
    - title: Check results
      text: Open a manifest, go through every ordered defect, and compare it with what your application did.
      command: "`qadg verify`"
      shot: browser-website
      alt: The Check results screen comparing a manifest with what an application did, with row 167 read out in full
  link:
    text: The window
    page: /docs/window
promises:
  eyebrow: Careful by design
  title: Safe to run next to real data
  items:
    - title: Offline
      text: No network connection, no account, no telemetry and no update check.
    - title: Same seed, same data
      text: The same recipe and seed give the same rows and the same damage, byte for byte, on Windows, macOS and Linux.
    - title: Your files stay as they were
      text: "A run writes nothing until it has succeeded. An existing file stops it unless you add `--overwrite`, and the file you give `qadg corrupt` is never written over."
    - title: Every value is made up
      text: No register of real people was used. Social security numbers start with 666, an area that is never issued.
    - title: The data is yours
      text: The code is GPL-3.0. Data, files and manifests you generate are not covered by it, and you can use them in commercial test suites.
    - title: Open formats
      text: The damage catalog, the manifest and the record of what your application did are written down, for other tools to read and write.
  link:
    text: Every value is made up
    page: /security
cta:
  title: Your first dataset in two minutes
  text: Free and open source. Download it, write a recipe, and see what your application does with bad data.
---

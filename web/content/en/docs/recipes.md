---
title: Recipes
seoTitle: "Test data recipes in YAML, every key explained"
description: "Describe tables, row counts, relations and column rules in one YAML file. Every key a recipe takes, what it does, and how validate reports a problem."
lead: "A recipe is a YAML file you keep next to your tests. It says which tables to make, how many rows each one has, how they relate and what fills each column."
---

## A recipe from start to end

{{< readme marker="file shop.yaml" caption="shop.yaml" >}}

This one makes a thousand customers and zero to five payments for each. The customers are in `en-US`, so a region is a state and a postal code is a ZIP code. `seed` makes every run give the same rows.

## Every key

{{< readme-table heading="Recipes" >}}

## Check a recipe before you run it

`qadg validate` reads a recipe and reports every problem in it at once, rather than stopping at the first. A recipe that passes says what a run would write:

{{< readme marker="run" nth="2" kind="run" output="output 1" >}}

The Recipe screen of the window checks the recipe the same way as you type.

## Numbers

`type: integer` fills a column with random whole numbers from 0 to 999999, and `type: decimal` with random numbers with two decimal places from 0.00 to 999.99. `min_value` and `max_value` set the smallest and the largest number, and both are included:

```yaml
fields:
  quantity: { type: integer, min_value: 1, max_value: 10 }
  price:    { type: decimal, min_value: 0.5, max_value: 99.99 }
  change:   { type: integer, min_value: -50, max_value: 50 }
```

Leave one of the two out and that end stays where it was, so `max_value: 10` on its own gives numbers from 0 to 10. A bound of a decimal has at most two decimal places, and a bound of an integer has none. With `max_length` beside them, both ends have to fit in it. `validate` says which bound is wrong and why.

## True and false

`type: boolean` fills a column with `true` and `false`, each as likely as the other. For a column that always holds one of the two, list it: `{ type: boolean, values: ["true"] }`. A `unique` column has room for two rows, so `validate` refuses a longer one.

## Dates and times

`type: date`, `type: time` and `type: datetime` fill a column with random days, times of day, or both together. `date_format`, `time_format` and `datetime_format` say how they are written, `first_date` and `last_date` which days they are drawn from, and `first_time` and `last_time` which hours:

```yaml
fields:
  invoice_date: { type: date, date_format: DD.MM.YYYY, first_date: 2026-01-01, last_date: 2026-12-31 }
  delivery:     { type: time, time_format: HH:mm, first_time: 08:00, last_time: 16:00 }
  created_at:   { type: datetime, datetime_format: "YYYY-MM-DDTHH:mm:ssZ", utc_offset: +01:00 }
  renewal:      { type: date, dates: edge }
```

[Generators](/docs/generators/#dates-and-times) explains every letter of a format and the days `dates: edge` draws.

## Where the files go

`output` says which files a run writes and where. Every key in it can be left out:

```yaml
output:
  format: csv
  dir: ./data
  delimiter: "\t"
```

- `format` is `csv`, the default, `json` or `jsonl`, described under [JSON files](#json-files), or `sql`, which writes an INSERT statement for each row.
- `dialect` names the database a `sql` file is for: `postgresql`, `mysql`, `sqlserver`, `sqlite` or `oracle`. `mysql` also covers MariaDB. `sql` needs it, and `validate` says so when it is missing. `qadg generate --dialect` takes its place.
- `create_tables: true` makes a `sql` file start each table with a `CREATE TABLE` typed from the recipe, described under [Tables from the recipe](#tables-from-the-recipe). `false`, the default, writes only the rows. The other forms create no tables, and `validate` warns about `true` there.
- `dir` is the folder the files go to, relative to where you run `qadg`, and that folder itself when left out. `qadg generate --out` takes its place, and the Recipe screen writes to the folder chosen at its top.
- `delimiter` is the character between values in a `csv` file, a comma when left out. Any other single character works in quotes, such as a semicolon for a spreadsheet set to use one, or `"\t"` for a tab. A double quote and a line break are refused, because they already mean something in the file. The other forms have no delimiter, and `validate` warns about one.
- `file_per_entity` matters to `json`, `jsonl` and `sql`. For `json`, `true` writes a file per table, such as `customer.json` and `payment.json`, each a list of rows with a child row naming its parent in a field, and `false`, the default, writes one `dataset.json` with each row's children inside it. For `jsonl`, `true` writes `customer.jsonl` and `payment.jsonl`, and `false` writes a file only for a table without a parent, here `customer.jsonl`, with each row's children on its line. For `sql`, `true` writes `customer.sql` and `payment.sql`, and `false` writes one `dataset.sql` with the parent tables first. `csv` always writes a file per table, so `validate` warns that `false` changes nothing there.
- `encoding` can only be `utf-8`, which is also what a run writes without it.

## JSON files

`format: json` writes the rows as objects, and `format: jsonl` writes the same objects one to a line, which is what bulk imports and tools that read a stream take:

```yaml
version: "0.1"
seed: "7"
locale: en-US
entities:
  customer:
    count: 2
    fields:
      age:            { type: integer, min_value: 18, max_value: 90 }
      zip:            { generator: postal_code }
      "address.city": { generator: city }
      coupon:         { values: [WELCOME], empty: 50% }
output:
  format: jsonl
```

```json
{"age":58,"zip":"03766","address":{"city":"Lebanon"},"coupon":null}
{"age":29,"zip":"17982","address":{"city":"Tuscarora"},"coupon":"WELCOME"}
```

- A column of numbers holds numbers, without quotes. Those are `type: integer`, `type: decimal` and Unix timestamps. A list under `values` is text unless the field also names a type, as in `{ type: integer, values: ["1", "2"] }`.
- `true` and `false` in a column of `type: boolean` have no quotes either.
- Digits that name something, such as a ZIP code, a PESEL or a card number, are text, so a zero at the front stays.
- In a column of numbers, a damaged value that is no longer a number, such as `abc` or `007`, is written as text in quotes, so your application meets the wrong type as well.
- A cell left empty by `empty` is `null`. A value that is an empty text, which damage can write, is `""`.
- A dot in the name of a field opens an object: `address.city` and `address.zip` are written as `city` and `zip` inside `address`. In CSV and SQL the column keeps the whole name, and so does the manifest.
- Two fields that would need one place, such as `address` beside `address.city`, are refused by `validate`, and so is a field named like a table whose rows are written inside the same object.

## SQL files

`format: sql` writes every row as an INSERT statement for the database named under `dialect`:

```yaml
output:
  format: sql
  dialect: postgresql
```

```sql
SET client_encoding = 'UTF8';
INSERT INTO "customer" ("customer_id", "last_name", "coupon") VALUES ('746861', 'Michael', 'WELCOME');
INSERT INTO "customer" ("customer_id", "last_name", "coupon") VALUES ('516920', 'Lara', NULL);

INSERT INTO "order" ("total", "customer") VALUES ('230.73', '746861');
INSERT INTO "order" ("total", "customer") VALUES ('85.20', '516920');
```

Without `create_tables`, the file creates no tables: load it into a database whose tables already have these names and columns. [Tables from the recipe](#tables-from-the-recipe) below shows how to have the file create them.

- Every value is written as text in quotes, and the database converts it to the type of its column, as it does when it imports a CSV file. A value the column cannot take, such as text in a number column, is refused by the database, which is often what a test of broken data wants to see.
- A column of `type: boolean` is the one exception. MySQL, MariaDB and SQLite do not read `'true'` as true, so for them it is written as `TRUE` and `FALSE` without quotes. Oracle gets the words `true` and `false` as text, so a column of your own there has to hold text.
- A cell left empty by `empty` is `NULL`. A value that is an empty text, which damage can write, stays `''`. Oracle keeps `''` as `NULL`, so there the two look the same once loaded.
- A child row names its parent by the parent's primary key. With `sql`, every table that has child rows needs a `primary_key` of one field, and `validate` refuses the recipe otherwise, because a database has no row numbers for a child to point at.
- Names of tables and columns are always quoted, so `order` or `first name` work as they are. A name the database refuses, such as one longer than 64 bytes in MySQL, 128 characters in SQL Server or 128 bytes in Oracle, is refused before anything is written. MySQL also limits the name of a table by the name of its file on disk, which `validate` does not check.
- In a file for Oracle, a name written in small letters goes in capitals, `customer` as `"CUSTOMER"`, because that is the name Oracle gives a table created as `customer`. A name with a capital letter, a space or a hyphen in it stays as the recipe has it, and Oracle then finds only a table created with that exact name in quotes.
- Each file starts with the settings its database needs to read it as written: the client encoding for PostgreSQL, and for MySQL `SET NAMES utf8mb4` and a line that keeps backslash escapes on for this session, with the rest of its `sql_mode` left as your server has it. A SQL Server file starts with `SET NOCOUNT ON` and `SET QUOTED_IDENTIFIER ON`, without which sqlcmd cannot insert a row into a table that has a filtered index, and every statement in it is followed by `GO`. An Oracle file sets how the session reads dates and numbers, because otherwise a client set to German or Polish refuses `230.73`, and ends with `COMMIT`, because Oracle keeps new rows only after one.

Each row is its own statement, so a row the database refuses stops only that row:

| Database | Load the file | When a row is refused |
|---|---|---|
| PostgreSQL | `psql -d testdb -f dataset.sql` | psql reports it and goes on |
| MySQL, MariaDB | `mysql --force testdb < dataset.sql` | without `--force`, the client stops at the first one |
| SQL Server | `sqlcmd -d testdb -f 65001 -i dataset.sql` | sqlcmd reports it and goes on |
| SQLite | `sqlite3 test.db < dataset.sql` | sqlite3 reports it and goes on |
| Oracle | `sqlplus user@//localhost:1521/FREEPDB1 @dataset.sql` | SQL*Plus reports it and goes on |

`-f 65001` makes sqlcmd read the file as UTF-8. Without it, sqlcmd reads the file in the current code page, which on Windows is usually not UTF-8, so letters outside English can change.

SQL*Plus stays open after it loads the file, and `exit` closes it. It ends with exit code 0 even when rows were refused, so check its output for `ORA-`. Values keep letters outside English under any setting of the client, because the file writes `Michał` as `UNISTR('Micha\0142')`. If the name of a table or a column has such letters, set the environment variable `NLS_LANG` to `.AL32UTF8` before you start SQL*Plus.

A statement for each row loads slowly when the file is large: one to several milliseconds a row in our measurements. Inside one transaction the same file loads many times faster, but then one refused row means that nothing is loaded:

```bash
psql -d testdb --single-transaction -f dataset.sql
sqlite3 test.db "BEGIN" ".read dataset.sql" "COMMIT"
```

psql ends with exit code 0 even when it rolled the transaction back, so check its output for `ERROR`. An Oracle file needs no such option: Oracle does not commit each row on its own, and a refused row still stops only itself.

### Tables from the recipe

With `create_tables: true` under `output`, each table starts with a `CREATE TABLE` statement, a parent before its children. For the recipe above:

```sql
CREATE TABLE "customer" (
  "customer_id" integer NOT NULL,
  "last_name" text,
  "coupon" text,
  PRIMARY KEY ("customer_id"),
  CHECK ("coupon" IN ('SPRING10', 'WELCOME'))
);

CREATE TABLE "order" (
  "total" numeric(5,2),
  "customer" integer NOT NULL,
  FOREIGN KEY ("customer") REFERENCES "customer" ("customer_id")
);
```

The type of each column comes from the recipe:

| In the recipe | PostgreSQL | MySQL, MariaDB | SQL Server | SQLite | Oracle |
|---|---|---|---|---|---|
| text with `max_length: 40` | `varchar(40)` | `varchar(40)` | `nvarchar(40)` | `varchar(40)` | `varchar2(40 char)`, `clob` past 4000 characters |
| text without `max_length` | `text` | `longtext` | `nvarchar(max)` | `text` | `varchar2(4000 char)` |
| `type: integer` | `integer`, `bigint` past nine digits | `int`, `bigint` past nine digits | `int`, `bigint` past nine digits | `integer` | `number(10)`, `number(19)` past nine digits |
| `type: decimal` | `numeric(5,2)` | `decimal(5,2)` | `decimal(5,2)` | `decimal(5,2)` | `number(5,2)` |
| `type: boolean` | `boolean` | `boolean` | `bit` | `boolean` | `varchar2(5 char)` |
| a date | `date` | `date` | `date` | `date` | `date` |
| a time of day | `time` | `time(0)` | `time(0)` | `time` | text |
| a date with a time | `timestamp` | `datetime(0)` | `datetime2(0)` | `datetime` | `timestamp(0)` |
| a date with a time and its offset from UTC | `timestamptz` | text | `datetimeoffset(0)` | `datetime` | text |
| a Unix timestamp | `bigint` | `bigint` | `bigint` | `integer` | `number(19)` |
| a UUID | `uuid` | `varchar(36)` | `uniqueidentifier` | `varchar(36)` | `varchar2(36 char)` |

Dates and times get these types only in the formats a database reads the same way whatever its settings are: `YYYY-MM-DD`, `HH:mm`, `HH:mm:ss`, `YYYY-MM-DD HH:mm:ss` with a space or a `T` in the middle, and `YYYY-MM-DDTHH:mm:ssZ`. In any other format, such as `DD.MM.YYYY`, the column is text. With `.SSS` after the seconds the number in brackets is 3, so that the milliseconds are kept. In Oracle a date with a time is a `timestamp` only when it is written with a space, and text when it is written with a `T`.

A decimal column is as wide as the widest number the field can hold, `999.99` without `min_value` or `max_value`, and keeps two places, or as many as the longest number under `values`.

- `required: true` and the fields of `primary_key` are `NOT NULL`. `primary_key` is the `PRIMARY KEY`, `unique: true` is `UNIQUE`, and the column naming the parent has a `FOREIGN KEY` to the key of the parent.
- `min_value` and `max_value` become a `CHECK` on the range, and a list under `values` becomes a `CHECK` that the value is on the list. An empty cell passes both.
- In MySQL and SQL Server a text column in a key compares text exactly (`utf8mb4_bin`, `Latin1_General_100_BIN2`), because their default comparison takes `Zak` and `zak` for one value and would refuse a row the recipe calls correct. A text field in a key without `max_length` is `varchar(255)` or `nvarchar(255)` there, because neither indexes longer text. In Oracle it is `varchar2(255 char)`, so that a key of several columns fits.
- In Oracle an empty text on a list under `values` is left out of the `CHECK`, because Oracle reads it as `NULL`, and a list with `NULL` on it lets every value through.
- In SQL Server a unique column that can be empty gets a filtered index instead of `UNIQUE`, because SQL Server lets only one row leave a `UNIQUE` column empty.
- A MySQL table says `DEFAULT CHARSET=utf8mb4`, so that a database created with another character set still takes Polish letters and emoji.
- The file never drops a table. A table that is already there makes `CREATE TABLE` fail, and the rows go into the existing table.

What happens in the database, measured with PostgreSQL 18, MySQL, MariaDB 12, SQL Server 2025, SQLite 3.53, Oracle 21c and Oracle 26ai:

- Every row of a recipe without damage loads, apart from the three cases below. A damaged row is taken or refused by the type, key or check it breaks, and the rows of a refused parent are refused by their foreign key.
- SQL Server counts a character such as an emoji as two in `nvarchar(n)`, so a value of n characters with emoji in it can be refused.
- SQLite keeps a decimal as a floating point number, so `12.30` reads back as `12.3`. It does not check the length of `varchar(n)`, and it checks foreign keys only after `PRAGMA foreign_keys = ON`.
- Oracle holds at most 4000 bytes in a `varchar2` column, however many characters that is, so a value of nearly 4000 characters with letters outside English in it can be refused.
- Oracle takes some damaged values another database would refuse: `1.6` in a column of whole numbers is rounded to `2`, `2020/01/02` is read as a date, and `20-01-02` as a day in the year 20. An empty text in a `NOT NULL` column is refused, because Oracle reads it as `NULL`.
- MySQL and SQL Server compare text outside a key without regard to case, so `FREE` passes a check for `free`.
- `validate` refuses tables the database would not create: in MySQL a key longer than 3072 bytes, a row longer than 65,535 bytes (4 bytes for each character of a text column) or a table whose constraints MySQL would name with more than 64 bytes, in SQL Server text longer than 4000 characters in a key, and in Oracle text that long in a key or a primary key longer than 6398 bytes, the most Oracle 21c takes.

## Related tables

`belongs_to` names the parent table and how many rows each parent gets. `{ customer: 0-5 }` gives every customer between zero and five payments, and each payment carries the key of its customer in a column named after the parent. `primary_key` names the column, or columns, that identify a row, and that is the value a child row carries.

## Rules between columns

`consistency` holds rules such as `first_name matches: [gender]`, which keeps first names in line with the gender column. A city, its region and its postal code agree without a rule, and `validate` says so.

## Damage from a recipe

`policy` says what to damage when the recipe runs: which kinds of damage in `layers`, the share of `rows`, how many values in one row with `per_row`, and columns to leave alone with `exclude_fields`. [What it breaks](/docs/damage/) lists every kind.

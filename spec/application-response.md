# Application response record

Version 0.3, draft. Licensed CC BY 4.0, like the rest of `spec/`.

This is the one format in this project that the tool only ever **reads**. The expectation manifest says what should happen to each record of a dataset. This says what actually happened, and `qadg verify` compares the two.

You produce this file. Nothing here requires a particular framework, database or transport: it is a plain record of what your system did with the rows it was given. It has two shapes, a JSON record that can say everything below and [a table](#the-table) for a script that knows a row number and an HTTP status.

---

## Why a file, and why the tool does not fetch it

The tool makes no outgoing connections at all, so it cannot ask your application anything. A mode that called an endpoint would have to be switched on deliberately and is not part of this format.

That has a consequence worth stating plainly: **something has to write this file, and that something is yours.** A wrapper around your import, a few lines after your test run, a query against the table afterwards. The format is small on purpose so that writing it is not a project.

For an API reached over HTTP there is a shorter way. `qadg generate --requests curl` and `qadg corrupt --requests curl` write the records as requests, and sending those with curl or k6 writes [the table](#the-table) below. JMeter writes [a table of its own](#the-table-jmeter-writes), which is read too.

## The shape

```json
{
  "spec_version": "0.3",
  "dataset": { "rows_total": 60 },
  "rows": [
    { "row": 1, "verdict": "rejected", "code": "ERR_CHECKSUM",
      "message": "national identifier failed its check digit" },
    { "row": 2, "verdict": "accepted",
      "stored": { "pesel": "02070803628", "amount": "0" },
      "warnings": ["amount was not a number and was stored as zero"] },
    { "row": 3, "verdict": "accepted" }
  ]
}
```

| Field | Required | Meaning |
|---|---|---|
| `spec_version` | yes | the version of this format the file is written to |
| `dataset` | no | what the producer believes it sent, for a cross check |
| `dataset.rows_total` | no | how many rows were sent |
| `rows` | yes | one entry per row that was sent and came back with anything, and an empty list when none did |
| `rows[].entity` | no, from 0.2 | the entity the row belongs to, named as the manifest names it. May be left out when the dataset has one entity |
| `rows[].row` | yes | the row number within its entity, counting the first record after the header as one |
| `rows[].verdict` | yes | `accepted`, `rejected` or, from 0.3, `error` for an answer that is neither |
| `rows[].code` | no | your application's own code for what happened, as text or, from 0.3, as a number |
| `rows[].message` | no | your application's own words |
| `rows[].stored` | no | what the application actually holds now, by column. Each value is text or, from 0.3, a number, `true`, `false` or `null` |
| `rows[].warnings` | no | anything the application said without refusing the row |
| `rows[].request` | no, from 0.3 | the request the row was sent in, by any number or name of your own. See [below](#rows-sent-in-one-request) |
| `rows[].sent` | no, from 0.3 | `original` on the answer to a damaged record sent once more without its damage. See [below](#a-damaged-record-sent-again-without-the-damage) |

## 🔴 Three verdicts, because a refused request is not a refused record

`rejected` means your application looked at the data and turned it down. An expired token, a wrong address or a crash also comes back as something other than success, and none of them looked at the data. Writing those down as `rejected` makes every damaged record look caught, and a test run that never got past the sign in page reads as perfect validation.

So an answer that judged nothing has a verdict of its own.

| Verdict | What it says |
|---|---|
| `accepted` | the application took the record |
| `rejected` | the application looked at the record and refused it |
| `error` | the application gave an answer that says nothing about the record, or the request got no answer at all |

For an application reached over HTTP the verdict follows from the status:

| Status | Verdict |
|---|---|
| 200 to 299 | `accepted` |
| 400, 413, 415 and 422 | `rejected` |
| anything else, 401, 403, 404, 409, 429 and every 5xx among them | `error` |
| no answer: a timeout, a refused connection | `error`, with the code `000` |

409 is in the last group on purpose. It usually says the record is already there, which is what the second run of the same dataset gets, and that is a fact about the previous run rather than about the data.

If your application uses a status differently, write the verdict yourself or tell the reader what the statuses mean. `qadg verify --accept 2xx --reject 4xx` reads every 4xx as a rejection, and the Check results screen has the same two settings. A status named in neither is an `error`.

A row with the verdict `error` fails the comparison whatever the manifest expected of it, because that row did not get its answer.

## The table

A table has a header and one line per row. The shortest one a comparison can use has two columns:

```csv
row,status
1,422
2,201
3,201
```

| Column | Required | Meaning |
|---|---|---|
| `row` | yes | as `rows[].row` |
| `status` | this or `verdict` | the HTTP status, read by the table above. Empty or `0` means no answer came |
| `verdict` | this or `status` | as `rows[].verdict`. It wins over the status when a line has both |
| `entity` | no | as `rows[].entity` |
| `code` | no | as `rows[].code`. Without it the status is the code |
| `message` | no | as `rows[].message` |
| `request` | no | as `rows[].request` |
| `sent` | no | as `rows[].sent`, so either `original` or empty |

- Columns stand in any order, and the case of their names does not matter.
- The separator is a comma, a semicolon or a tab, whichever one the header is written with. Values are quoted the way CSV quotes them.
- Spaces around a value are not part of it, except in `message`, which is kept as written.
- The file is UTF-8, with or without a byte order mark.
- A column with another name is not read, and the report names it, so that nobody believes it was compared.
- A header with no lines under it is an empty `rows`.
- A table cannot say what was stored or what was marked, and cannot give the number of rows that were sent. The JSON record can.
- A table names no version. Its columns are the ones listed here.

A reader tells the two shapes apart by the content rather than by the file name: a record opens with a brace, and the first line of a table names a column called `row`.

### The table JMeter writes

JMeter keeps the results of a run in a CSV table with columns of its own, such as `label` and `responseCode`. It is read as it is, for the requests made with `--requests jmeter`. The name of each of those says which rows it carried, so a table with any other request in it is refused.

## One entry per row, not per defect

A row can carry more than one defect. Your application does not react to a defect, it reacts to a **record**, and asking which of three defects caused a rejection is a question nobody can answer, including the application. So the unit here is the row, and the tool maps rows onto manifest entries itself using the row number every entry carries.

## A dataset of several entities

A dataset made from a recipe can hold several tables, and each of them has a row 1. A row says which one it belongs to through `entity`, written exactly as the manifest lists it under `run.entities`.

```json
{
  "spec_version": "0.3",
  "rows": [
    { "entity": "customer", "row": 1, "verdict": "rejected", "code": "ERR_CHECKSUM" },
    { "entity": "order", "row": 1, "verdict": "accepted" }
  ]
}
```

- **One entity:** `entity` may be left out, and a row that leaves it out is a row of that entity. A row naming it is the same row, so naming it once and leaving it out once for the same number answers that row twice.
- **Several entities:** every row names its entity. A row that does not is refused, because comparing it would mean guessing which table it is in.
- **An entity the manifest does not list** is refused, and so is a row numbered past the end of its entity. Past the end is usually every row shifted by one because the header was counted as a record, and a comparison of shifted rows is a verdict about the wrong records.

A record refused for any of these is refused whole, with every reason at once, and nothing is compared.

## Rows sent in one request

An order sent with its lines inside is one request, and your application answers it once. When one line is damaged, the answer stands beside the order and beside every line, and read row by row it would say that good records were refused.

`request` says which rows shared an answer. Give all of them the same number or name. A rejection of the request then counts for the damaged row, and nothing is concluded about the others in it. Rows of one request with different verdicts are refused, because an application gives one answer to one request.

Damage the manifest marks with `only_in: requests` needs `request` on its row. The data file holds that record whole, so without it the reader cannot tell whether your application ever met the damage, and lists the entry as unsettled.

## A damaged record sent again without the damage

A rejected record does not show that the damage was noticed. The application may refuse that record for a reason of its own, such as a required field nobody told the recipe about. Sending the same record once more without its damage tells the two apart.

Write the second answer as an entry of its own with the same row number and `"sent": "original"`. It is not an answer to the row, so it is not counted among the rows. When it is a rejection or an `error` as well, the entry it belongs to is listed as unsettled with that reason.

```csv
row,status,request,sent
7,422,7,
7,201,8,original
```

## Absence means the application never reacted

A row of the manifest with no entry in `rows` is reported as **the dataset arrived incomplete**: the row was neither accepted nor rejected, it disappeared on the way. A receiver with a hard row limit that silently drops everything past it produces exactly this, and no per-row check finds it.

What is missing is counted for each entity on its own, from the rows of that entity the record answers for. A row of one entity never makes up for a row of another.

This is why omitting rows you did see is a misreport rather than a shortcut. If your application reacted to a row, say so. A request that was sent and got no answer is an `error`, not a missing row: you know about it, and the report can say what to check.

An empty `rows` says the application reacted to none of the rows it was sent, so every row of the dataset is reported as never reacted to. For a dataset of no rows it is the only true answer, and it agrees with the manifest. A record that leaves `rows` out, or writes it as `null`, is refused. It does not say what happened, and reading it as every row going missing would blame the application for a producer that wrote nothing.

## 🔴 `verdict: accepted` is not the same as the value surviving

An application that stores something other than what it was sent did not accept the value, it accepted a **different** value. This is measured rather than imagined: a widely deployed database configuration takes a row, turns `not a number` into `0`, cuts an overlong string down to the column width, and reports no error at all. Warnings only.

That is why `stored` exists. When it is present the tool can tell a value that survived from one that was quietly changed, which is a defect class that no status code reveals.

Write each value the way your application gives it back:

- **Text** is compared character by character.
- **A number** is compared by its value, because an application that holds a number has no trailing zeros to give back: `10.5` is the `10.50` it was sent. `7` is not the `007` it was sent, since those zeros were lost.
- **`true` and `false`** are compared with the texts `true` and `false`.
- **`null`** means nothing is held, and is compared with the empty text.
- **A column with a dot in its name** is named whole, as in `"address.city": "Rome"`. A value never holds other values.

**`stored` is optional, and its absence is not free.** Without it a run cannot tell those two apart, so the report says which entries it could not settle and why. A tool that stayed silent about that would be reporting a clean result it has no grounds for.

The same applies to `warnings`. A manifest entry expecting the application to accept a value **and mark it** cannot be settled by a file that never says whether anything was marked.

## What the tool reports

Four kinds of mismatch, kept apart because they mean different things.

- **Accepted although it should have been rejected.** A hole in validation.
- **Rejected although it should have been accepted.** Overzealous validation blocking legitimate users.
- **Expected a mark, got silence.** The application took the value and said nothing, where the manifest expected it to complain.
- **The dataset arrived incomplete.** Rows the application never reacted to.

And three findings about the response as a whole, which say whether the four above mean anything.

- **Rows were answered without being accepted or rejected.** Every row with the verdict `error`, grouped by the code it got. The run fails.
- **Every undamaged row was rejected.** The rows the manifest lists no damage in are the control group: an application that refuses all of them refuses everything, so its rejections of damaged rows prove nothing. The run fails.
- **Some undamaged rows were rejected.** The application took others, so it is working, and these are worth a look. The manifest promised nothing about them, so on their own they do not fail the run.

When every row was damaged and every one of them was rejected, there is no control group, and the report says that it could not tell a working validation from an application that refuses everything.

**Two expectations on one row.** A row can carry one defect that should be rejected and another that should be accepted. Your application gives one answer for the whole row, so a rejection settles the first entry and says nothing about the second, which is listed as unsettled rather than counted as a mismatch.

Mismatches on entries whose expectation is **soft** are reported and do not, on their own, make the run fail. A soft expectation means the correct reaction depends on your application's own rules, so a failing exit status on one would be this tool asserting something it was never entitled to assert.

## Producing the file

The shortest honest version is one entry per row with a verdict, which every import loop already knows, or a table of row numbers and statuses, which every loop over HTTP requests already has. Send the undamaged rows as well as the damaged ones, because they are what shows that your application takes a good record at all. In the JSON record, add `stored` when you can read back what landed, and `warnings` when your application has them. Each field you add widens what the comparison can tell you, and the report always says which questions it could not answer with what it was given.

## Versioning and compatibility

`spec_version` is required in the JSON record, and a reader is expected to act on what it says rather than only on whether it is there.

- The format evolves by **adding** fields. The meaning of an existing field never changes.
- **A reader ignores fields it does not know in a record written to a newer minor version**, so that a record from a newer producer stays readable.
- **A reader may refuse a field it does not know in a record written to a version it speaks, or to an earlier one.** There every field has a name the reader knows, so an unknown one is a misspelling, and skipping it would mean comparing against evidence the producer believes they supplied. The reference implementation refuses it.
- **An unknown MINOR version is read, and the reader says it did.** Whatever the newer version added is invisible to an older reader, and a comparison that did not mention this would be reporting on evidence it only partly understands.
- **Version 0.2 added `rows[].entity`.** A record written to 0.1 names no entity, which a dataset of one entity allows, so it is read by the same rules.
- **Version 0.3 added the verdict `error`, the table, `rows[].request`, `rows[].sent`, and values that are not text in `stored` and `code`.** A record written to 0.1 or 0.2 is read as before.
- 🔴 **An unknown MAJOR version is refused.** A major version is the one where the meaning of an existing field changes. Reading this file is how a tool decides whether an application behaved correctly, so a verdict drawn from a record the reader cannot claim to understand is worse than no verdict.
- A reader that refuses a version says which one it speaks, because otherwise the producer cannot act on the refusal.

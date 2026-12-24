---
title: Check what your app did
seoTitle: "Compare what your app did with the manifest"
description: "Record what your application did with each row, and qadg verify lists every row where it disagrees with the manifest, with an exit code to fail a build on."
lead: "The manifest says what your application should do with every damaged value. `qadg verify` compares that with what it really did."
---

## Write down what your application did

Import the damaged file into your application and write down what it did with each row, one entry per row. A few lines at the end of your test can write it. Three entries of such a record:

{{< readme marker="response response.json customers.corrupted.csv" caption="response.json" >}}

`verdict` is `accepted`, `rejected` or `error`, the last for an application that did neither, as when the test was not signed in or the server failed. An `error` fails the comparison, because that row got no answer. `code` is optional: your application's own code for what happened, which `verify` repeats in its report. When you can read back what was stored, add `stored`, and `verify` can tell a value that survived from one your application quietly changed. Every field you add widens what the comparison can tell you, and the report says which questions it could not answer.

If your application has an API, you may not have to write anything. [Requests made by `qadg`](/docs/api-requests/) for curl, k6 or JMeter leave a file of answers that `verify` reads. A test of your own that sends each row to an API can write such a file too, a CSV of row numbers and HTTP statuses:

```csv
row,status
166,201
167,201
323,422
```

A status from 200 to 299 is read as `accepted`, 400, 413, 415 and 422 as `rejected`, and any other as `error`. If your API answers in another way, say so with `--accept` and `--reject`:

```bash
qadg verify --accept 201 --reject 422,409 expectation-manifest.json results.csv
```

Send the undamaged rows as well as the damaged ones. An application that refuses every row it gets would otherwise look like one whose validation works, and `verify` can tell the two apart only by rows that should pass.

## Compare

{{< readme marker="run exit=4" kind="run" output="output" outputNth="3" exit="4" >}}

It ends with exit code 4. Row 167 is a card number with two digits swapped that got in, and row 323 is O'Connor, who was turned away. Your pipeline can fail on that code. [Using it in CI](/docs/ci/) has every exit code.

An answer marked `~` in the manifest depends on the rules of your own application, so `verify` reports a disagreement on it and does not fail on it. The first word of a line tells the two apart: `error:` fails the run, `warning:` does not.

## Keep the result

`--json` prints the comparison as one JSON document, for a script. `--junit verify.xml` writes it as a JUnit report beside the usual output, with one test for each damaged value, and GitLab, Jenkins and most other CI systems show such a file as test results:

```bash
qadg verify --junit verify.xml expectation-manifest.json response.json
```

A file that is already there is left alone unless you add `--overwrite`.

## In the window

The Check results screen opens a manifest and a record of what your application did, goes through every ordered defect, and shows where the two disagree. The button HTTP statuses says which statuses mean accepted and rejected. Save the result writes the same JSON or JUnit file.

## The format

The record of what your application did is written down as an open specification: [application response record](https://github.com/donislawdev/qadatagenerator/blob/main/spec/application-response.md).

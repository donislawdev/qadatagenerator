---
title: Send the data to your API
seoTitle: "API test requests for Postman, Bruno, curl, k6, JMeter"
description: "Write every record as a request for Postman, Bruno, curl, k6 or JMeter, with the answer your API should give, and see which bad records it let in."
lead: "`--requests` writes every record of a run as a request to your API, for a tool you already know. Each request knows whether your API should take its record or refuse it."
---

## Write the requests

Add `--requests` and `--url` to `qadg generate` or `qadg corrupt`:

{{< readme marker="run" nth="5" kind="run" output="output" outputNth="4" >}}

`qadg` sends nothing itself. The requests are files beside the data, and the last lines are the commands to run next.

Every record is sent, the good ones too. An API that refuses everything would otherwise look like one whose validation works.

## Send them

The run prints the command for the tool you chose, and the folder to run it in.

| Tool | Sent with | Where you see the result |
|---|---|---|
| `postman` | `newman`, or Postman after you import the file | every request is a test that passes or fails |
| `bruno` | `bru`, or Bruno after you open the folder | every request is a test that passes or fails |
| `curl` | `curl` 8.3 or newer | `results.csv` |
| `k6` | `k6` | checks in the summary of k6, and `results.csv` |
| `jmeter` | `jmeter` | failed samples in JMeter, and `results.jtl` |

Give the file of results to `qadg verify`. It names every record your API handled the wrong way, and what was wrong with that record:

```bash
qadg verify expectation-manifest.json results.csv
```

If your API stores what it takes, start each run with empty tables or make new data with another `--seed`. A second run of the same data often gets 409, because the records are already there, and `verify` reports that as an error rather than a refusal.

## What is in a request

A request is one record as a JSON object. A column of numbers is sent as numbers, `true` and `false` have no quotes, and an empty value of such a column is `null`.

Records that belong to another one go inside it. In the run above each customer is one request with a list of payments in it. To send the payments one by one instead, give them an address of their own:

```bash
qadg generate shop.yaml --requests curl --url customer=http://localhost:8080/customers --url payment=http://localhost:8080/payments
```

A payment sent on its own carries the key of its customer. A table that has no address and is not inside another one is not sent, and the run says so.

Some damage is possible only here, because a data file cannot show it: a request with an empty body, and correct JSON sent as plain text. The manifest marks it `only_in: requests`.

## Tell it what your statuses mean

A status from 200 to 299 means your API took the record. 400, 413, 415 and 422 mean it refused the data. Anything else, such as 401, 404 or 500, is an error, because it says nothing about the data. If your API answers in another way, say so:

```bash
qadg generate shop.yaml --requests postman --url http://localhost:8080/customers --accept 201 --reject 422,409
```

When you compare with `qadg verify`, give it the same `--accept` and `--reject`.

## When your API needs a token

Add `--auth bearer`. The requests read the token from the environment variable `QADG_API_TOKEN` when they are sent. With `newman` you write it in the command instead, and the run shows where. No file holds the token.

## Make sure it was the damage

A refused record does not prove that your API noticed the damage. It may refuse that record for another reason, such as a field your recipe does not have. With `--send-original` every record your API should refuse is sent once more without the damage. If that one is refused too, `qadg verify` says that the damage was not shown to be the reason.

## From a CSV file you already have

`qadg corrupt` takes the same flags. A CSV file cannot say which columns are numbers, so without `--types` every value is sent as text:

```bash
qadg corrupt --layers L2,L3 --types quantity=integer,active=boolean --requests bruno --url http://localhost:8080/orders orders.csv
```

The requests hold the records of your file. If those are real people, send them only where that data may go.

## From the description of your API

If you have an OpenAPI file, [`qadg recipe`](/docs/openapi/) writes the recipe from it, and prints the command with the address, the method and the token already filled in.

## Try it on a small API

The folder [examples/api](https://github.com/donislawdev/qadatagenerator/tree/main/examples/api) has a small API with four mistakes in it, a recipe for it and the steps to follow. You see `verify` find all four, and then find nothing once they are repaired.

## In the window

On the Recipe screen, pick the tool in the list named API requests for. On Damage a file the list is under More options, beside a field for the types of columns. After a run the window shows the command that sends the requests, with a button to copy it. On Check results the button HTTP statuses says which statuses mean accepted and rejected.

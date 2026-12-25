# Try the requests on a small API

This folder has a small API with four mistakes in it and a recipe for it. In a few minutes you
see the whole loop: `qadg` makes customers and breaks some of them, a tool you know sends them to
the API, and `qadg verify` names every customer the API handled the wrong way.

You need `qadg`, Python 3.9 or newer for the API, and curl 8.3 or newer (`curl --version` says
which one you have). Open two terminals in this folder. On macOS and Linux, Python is usually
started with `python3` in place of `python`.

## 1. Start the API

```
python server.py
```

It takes customers at `http://localhost:8080/customers`. Only this computer can reach it, and it
stores nothing.

## 2. Write the requests

```
qadg generate customers.yaml --requests curl --url http://localhost:8080/customers --out out
```

`out` now holds 60 customers as requests for curl, `dataset.json` with the same customers, and
`expectation-manifest.json`, which says what the API should do with every broken one.

## 3. Send them

```
cd out
curl --config requests.curl
```

The API's answers are printed, and the status of each goes into `results.csv`.

## 4. See what the API got wrong

```
qadg verify expectation-manifest.json results.csv
```

It ends with exit code 4. Four of the lines, one for each mistake:

```
error: answered without taking or rejecting the record. Rows 19 and 21 got 500. ...
error: row 7, card: accepted although it should have been rejected. ...
error: row 13, last_name: rejected although it should have been accepted. The application answered 422
error: row 37, first_name: accepted although it should have been rejected. ...
```

- Customer 19 came without a birth date and customer 21 with `null` in its place. The server
  failed, where it should have said what is missing.
- Customer 7 has a card number with one digit left out, and the API took it.
- Customer 13 has a surname that is a real one, and the API turned them away because it is not
  written with letters from A to Z only.
- Customer 37 has a first name longer than the 30 characters the recipe allows, and the API took it.

A line that starts with `warning:` is about a rule every application decides for itself. It does
not fail the run.

## 5. Repair the API

Stop it with Ctrl+C and start it again without the mistakes:

```
python server.py --fixed
```

Send the same requests again. `qadg verify` now ends with exit code 0.

## Start from the description of the API

The recipe above was written by hand. `openapi.yaml` describes the same API the way most tools do,
and `qadg` writes a recipe from it:

```
qadg recipe openapi.yaml > from-openapi.yaml
```

Use `from-openapi.yaml` in place of `customers.yaml` in step 2. It makes good customers only. To add
broken ones, open the file and take the `#` off its last four lines.

## With another tool

`--requests` also takes `postman`, `bruno`, `k6` and `jmeter`. `qadg` prints the command that sends
the requests, and the window shows it with a button to copy it. Add `--overwrite` to write into the
same folder again.

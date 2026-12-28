---
title: Make a recipe from your OpenAPI file
seoTitle: "Test data from an OpenAPI file, valid and broken"
description: "Turn an OpenAPI 3 file into a test data recipe: realistic values that keep the lengths, patterns and lists of your API, ready to send and to break."
lead: "`qadg recipe` reads the description of your API and writes a recipe for the data one of its operations takes. You look it over, and run it like any other recipe."
---

## Write the recipe

Say your API is described like this, in `openapi.yaml`:

{{< readme marker="file openapi.yaml" caption="openapi.yaml" >}}

One command writes the recipe:

{{< readme marker="run" nth="6" kind="run" output="output" outputNth="5" >}}

To keep it, send it to a file. Only the recipe goes there, and the advice stays on the screen:

```bash
qadg recipe openapi.yaml > recipe.yaml
```

Windows PowerShell 5.1 saves such a file as UTF-16, which `qadg` does not read. Use PowerShell 7, or save the recipe with `| Set-Content -Encoding utf8 recipe.yaml`.

The file can be OpenAPI 3.0, 3.1 or 3.2, as YAML or JSON. `qadg` makes no connections, so when your description has an address on the web, save it to a file first. A description in the older Swagger 2.0 has to be converted first.

## Pick the operation

A recipe is for the body of one request. When several operations take data, name the one you want, by its `operationId` or by its method and path:

```bash
qadg recipe openapi.yaml --operation createCustomer > recipe.yaml
qadg recipe openapi.yaml --operation "PUT /customers/{id}" > recipe.yaml
```

Leave `--operation` out and `qadg` lists the names to choose from. Only operations that take JSON can be used.

`--locale pl-PL` makes the names, towns and postal codes Polish. Without it they are American.

## What it chooses

- A property called `email`, `last_name`, `postalCode` or `iban` gets the generator that makes such values. The name can be written in any of the usual ways.
- A format such as `date`, `date-time`, `uuid` or `uri` gets values written that way.
- A list under `enum` becomes the list of values.
- `minimum`, `maximum` and `multipleOf` become the range of numbers.
- An object inside the body becomes fields such as `address.city`, and a list of objects becomes a table of its own whose records go inside.

Before a generator is chosen, its values are tried against `minLength`, `maxLength`, `pattern` and `enum`. One whose values your API would refuse is left out, and the next is tried.

## What to look over

It is a first version. A comment above a field says what the recipe could not follow, and these are the usual ones:

- **A list of plain values**, such as `tags: ["new", "sale"]`. A recipe cannot describe one yet, so it is left out. If your API requires it, `qadg` warns that every record would be refused until you add it to the data yourself.
- **A body that is only a list of objects**, such as `{"users": [...]}`. A recipe needs a field beside the list, so `qadg` makes none for such an operation and says why.
- **A rule the description leaves out.** `qadg` knows only what the file says. When your code checks more than the description mentions, your API refuses a value the recipe had no way of knowing about. The answer of the API usually names the field.
- **A choice between shapes**, `oneOf` or `anyOf`. The recipe describes the first of them.
- **A pattern no generator fits.** The field gets characters that fit the pattern and mean nothing, and you may know better values.
- **The number of records.** It is 50 until you change `count`.

## Send the data, then break it

`qadg` prints the next command, with the address, the method and the token your description names. [Send the data to your API](/docs/api-requests/) explains what it does.

First send the data as it is. Every record should be accepted. If some are refused, the recipe or the description is wrong, and it is easier to see that before anything is broken on purpose.

Then take the `#` off the last four lines of the recipe. One record in five is now damaged, and the manifest says what your API should do with it. Lengths and required fields come from your description, so a value that is too long is too long by your own rules.

## In the window

On the Recipe screen press Open an OpenAPI file, or drop the file on the window. Choose the operation and the locale, and the recipe is written into the field, where you can change it. The address, the method and the token are filled in as well, and you see them once you pick a tool under API requests for.

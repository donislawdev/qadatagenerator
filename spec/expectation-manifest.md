# Expectation Manifest Specification

**Version 0.3, draft.**

An expectation manifest accompanies a deliberately corrupted dataset. For every defect it records where it is, what produced it, and **what the application under test is expected to do about it**.

Without that last part corrupted data is useless in an automated test, because the test has no way to know what to expect. This is why lists of hostile strings never made it into anybody's pipeline. They supply the input and leave out the answer.

---

## Status

**Draft. One tool emits this, and one implementation is not two.** The reference implementation has written this document since 2026-08-11, so the sentence that used to stand here, saying nothing emitted it yet, is no longer true. What has not changed is the part that matters: a format that one tool emits is that tool's format until somebody else adopts it. It is a documented, versioned format open to implementation, and it is not a standard.

### This format is still changing, and every change is named

**While its version is below 1.0, a new version may change what an existing field means.** Each such change is listed under Versioning at the end of this document, and as a breaking change in the changelog of the reference implementation.

That sentence is here because a format somebody already depends on breaks something with every change, whether or not anybody announced it. So the change is announced each time, and nobody has to find it by comparing two files.

If you implement this now, pin the version you implemented and expect to move.

---

## Structure

A manifest has three top level members: `spec_version`, an **envelope** under `run`, and a list of **defects**.

```
{ "spec_version": ..., "run": { ... }, "defects": [ ... ] }
```

### Envelope, under `run`

| Field | Required | Meaning |
|---|---|---|
| `generated_at` | yes | timestamp of the run |
| `seed` | yes | the seed that produced this run |
| `locale` | yes | data locale, for example `pl-PL` |
| `catalog_version` | yes | version of the corruption catalog used |
| `recipe` | no | reference to the recipe, with its version |
| `policy` | no | reference to the corruption policy |
| `tag` | no | run tag, used later to clean up exactly what this run inserted |
| `source` | no | the file this run read and damaged, absent when the data was produced rather than read |
| `schema_inference` | no | what the run worked out about a dataset nobody described, and what it worked it out from |
| `rows_total` | yes | rows in the dataset |
| `entities` | yes, from 0.2 | every entity of the dataset with the rows it had, in the order the run made them |
| `entities[].entity` | yes | the entity, named the way every `location.entity` names it |
| `entities[].rows_total` | yes | rows of that entity |
| `rows_mutated` | yes | rows carrying at least one defect |
| `defects_requested` | yes | how many defects were ordered in the rows, which is the number of entries under `defects` |
| `defects_applied` | yes | how many were actually applied |
| `skipped` | yes, from 0.3 | every kind of damage the policy asked for that no row of the dataset could carry, an empty list when there is none |
| `skipped[].mutator` | yes | identifier from the corruption catalog |
| `skipped[].layer` | yes | copied from the catalog entry |
| `skipped[].failure_kind` | yes | why, as one of the values under [`failure_kind`](#failure_kind) |
| `skipped[].failure_reason` | yes | why, as a sentence a person reads |

**`entities` lists every table, including the ones no defect reached, and its rows add up to `rows_total`.** A dataset of two tables has a row 1 in each, and a response record about what an application did is held to each table on its own. `rows_total` alone is the sum, so a reader holding a record to it would count rows of one table against the other. A name appears once, every `location.entity` of every defect is on the list, and a dataset of several entities has no defect standing in a row without naming its entity.

**`defects_requested` and `defects_applied` are always both present.** A dataset where twenty seven of forty requested defects were applied looks exactly like a complete one, and it will be trusted as a complete one. Neither number counts what stands under `skipped`, because damage named there was ordered in no row.

**`locale` is required even though it may look redundant.** Without it nobody can reconstruct why certain mutators are absent, because availability at layers `L3` and `L4` depends on the provider. See the [corruption catalog](corruption-catalog.md).

### `schema_inference`, when the tool had to work the shape out

A run that damages a file it did not produce has nothing declaring what the columns hold. It works that out by looking at the values, and this member carries both the conclusion and the evidence for it. The one thing no value can prove is that a column holds people's names, so that is read from the header of a column of text when the header is one of a few common words for a given name, a surname or a full name, and the basis of such a column says so. It is absent from a run driven by a recipe, where nothing was guessed.

```
"schema_inference": {
  "method": "values-validated",
  "columns": [
    { "field": "pesel", "type": "identifier", "numbering_scheme": "PL.pesel",
      "basis": "every one of 40 values of this column was accepted by the PL.pesel validator, and by no other scheme carrying a check digit" },
    { "field": "note", "type": "string",
      "basis": "no numbering scheme this build carries accepted 40 values of this column" }
  ],
  "relations": [
    { "field": "pesel", "with": "sex", "kind": "gender",
      "basis": "every one of 60 records holding both columns has the gender encoded in pesel standing for the same value of sex, and the values could have been dealt out more than a hundred million ways" }
  ],
  "not_inferred": [
    "maximum length, because the longest value in a file is not a declared limit"
  ],
  "columns_total": 2
}
```

| Field | Required | Meaning |
|---|---|---|
| `method` | yes | how the shape was worked out, so that one way of looking is telling apart from another |
| `columns` | yes | one entry per column of the dataset, in column order, up to the number of columns the producer accounts for |
| `columns[].field` | yes | the column |
| `columns[].type` | yes | what it was taken to hold |
| `columns[].numbering_scheme` | no | the scheme it was taken to follow, absent when none was confirmed |
| `columns[].basis` | yes | the evidence, as a sentence a person reads |
| `relations` | no | agreements proved between two columns, absent when none was |
| `relations[].field` | yes | the column carrying the numbering scheme |
| `relations[].with` | yes | the column it agrees with |
| `relations[].kind` | yes | what agrees, such as the date or the gender the scheme encodes |
| `relations[].basis` | yes | the evidence, as a sentence a person reads |
| `not_inferred` | yes | the properties this way of looking never reads out of a file |
| `columns_total` | yes | how many columns the dataset has, which is not always how many `columns` describes |

**Every column of the dataset gets an entry, up to the width a producer accounts for.** A column with no entry would leave a reader unable to tell one that was examined from one that was overlooked, and the columns nothing was recognised in are exactly the ones where ordered damage had nothing to work with. That is why the entries go all the way down an ordinary file, and why a producer that stops has to say where.

**A producer may stop the account at a width, and one that stops says so through `columns_total`.** An entry runs a couple of hundred bytes, so a file wide enough turns this member alone into a document larger than a consumer will read back. A producer that bounds the account writes every column up to its own limit and records the width of the file rather than the length of the list. `columns_total` greater than the number of entries therefore means the account covers the first `columns` of the dataset and nothing is claimed about the rest.

🔴 **`columns_total` is required whether or not anything was left out, and a producer that omits it is not writing this format.** Written only when the account stopped, it would be missing from exactly the documents where a reader most needs it and present nowhere else, and at the boundary the two cases are indistinguishable: an account of ten thousand columns is either a complete account of a file that wide or the first part of an account of a wider one. This is the same argument `not_inferred` rests on, applied to how much of the file was covered rather than to what kind of thing was read out of it.

*What this build does, as an example rather than as a rule:* it describes the first 10 000 columns, which costs about 2 MB, and records the true width beside them. The number is a property of a producer and not of the format.

**`basis` is a sentence rather than a pair of counts.** Its reader is a person deciding whether the tool guessed right about their data. A reader handed `{"tested": 40, "passed": 40}` has to already know how much forty is worth.

🔴 **A relation is the one thing a file can be made to prove about how two columns go together, and it is proved by counting rather than by recognising.** What a gender column looks like in somebody else's file cannot be known, since its values may be M and F, or K and M, or two words in any language. So a relation is not found by reading the values but by asking whether they stand one for one against what the numbering scheme encodes, on every record that carries both columns.

The bar is the same one a numbering scheme answers to, and it is counted in the ways the values could have been dealt out across the records rather than in the number of records. That distinction decides the member: a column agreeing with a gender split of seven to one has eight ways of lining up and agrees by accident one time in four, while the same eight records split evenly have seventy. A producer stating relations on a count of records is stating them on the thinnest evidence in the file.

🔴 **`not_inferred` is required, and a producer that omits it is not writing this format.** A report listing what it recognised and stopping reads as a complete account of the file. The whole point of this member is that a guess about somebody else's data must be arguable by the person whose data it is, and they cannot argue with a limit nobody stated.

### Defect entry

| Field | Required | Meaning |
|---|---|---|
| `id` | yes | stable within the manifest, so a test can refer to one case |
| `location` | yes | where the defect is, see below |
| `mutator` | yes | identifier from the corruption catalog |
| `layer` | yes | copied from the catalog entry, so the manifest is readable on its own |
| `applied` | yes | whether the mutator actually ran |
| `value_before` | no | present when the mutator is reversible and `applied` is true |
| `value_after` | no | present when `applied` is true and the place still holds a value |
| `json_after` | no | from 0.3, the exact JSON now written at that place, when the text of the value does not say it. See below |
| `only_in` | no | from 0.3, `requests` when the damage is in the requests of the run and the data file holds the record whole. Absent when the data file carries the damage too |
| `expectation` | yes | `rejection`, `acceptance` or `warning` |
| `confidence` | yes | `hard` or `soft` |
| `rationale` | yes | one sentence in plain language, written to be pasted into a test report |
| `failure_reason` | no | required when `applied` is false. Prose, written for a person, and free to be reworded |
| `failure_kind` | no | required when `applied` is false. One of the values below, and stable |
| `profile` | no | expected reaction of one specific application, see below |

🔴 **One value carries at most one applied entry**, however many a record carries. `value_after` is what the dataset holds at that location. With a second damage on top of the first, the first entry would describe a value that is nowhere in the dataset, and an application that kept every value as it was sent would be reported as having changed one. A damage ordered for a value that already carries one goes to another field it covers, or is recorded as not applied with the kind `declined_by_mutator`.

🔴 **Damage to a whole record stands alone in it.** An object with no closing brace is refused before any of its fields is read, so an entry about one of those fields would promise a reaction that nothing could cause.

#### `json_after`

`value_before` and `value_after` are the text of a value, and some damage changes only how that text is written in JSON. The number `42` and the text `"42"` have the same text, so an entry carrying the pair alone would say that nothing changed. `json_after` holds what is written there now, as a string with a piece of JSON in it.

| Damage | `value_before` | `value_after` | `json_after` |
|---|---|---|---|
| a number put in quotes | `42` | `42` | `"42"` |
| a value replaced with null | `42` | absent | `null` |
| a value put in a list | `42` | absent | `[42]` |
| a key added to the object | absent | absent | the value of the added key |
| a key left out | `42` | absent | absent |

An entry with neither `value_after` nor `json_after` is about something that is no longer there, or about the record as a whole. The mutator says which.

A consumer that ignores `json_after` still knows where the damage is and what the application should do about it.

### `failure_kind`

Ordered damage that did not happen carries both a sentence and a kind, and
neither replaces the other. The sentence names the column, the capability or the
value, and it is written to be read. The kind is a closed vocabulary, so that a
pipeline deciding what to do about a run never has to match on English prose.

| Value | Meaning |
|---|---|
| `undescribed` | no catalog entry carries the identifier that was ordered. This one means a fault in the tool that wrote the manifest, because whatever ordered it should have been refused earlier |
| `unimplemented` | the catalog describes this damage and the build carries no implementation of it. The ordinary state of a catalog that grows faster than an engine |
| `run_lacks_capability` | the entry requires something this run cannot do. Usually the kind a person can act on, because what a run can do follows from what the recipe declares |
| `field_type_not_covered` | the dataset has no column of a kind this damage applies to |
| `scheme_not_covered` | the column follows a numbering scheme this damage is not meaningful for. Being an identifier is not enough, because the schemes disagree about what they carry |
| `excluded_by_policy` | from 0.3, the only columns this damage could land on are ones the policy says to leave alone |
| `declined_by_mutator` | the damage itself refused, for a reason only it could know. Often the correct outcome rather than a shortfall |

A reader may collapse these into fewer categories of its own. It may not assume
the list is complete: this format grows by adding, so treat an unknown kind as
one you do not handle rather than as an error.

---

## Location

Location differs by layer, because the layers damage different things.

| Member | Type | Used at |
|---|---|---|
| `entity` | string | `L2` to `L5`, when the dataset has named entities |
| `row` | integer, 1 based | `L1` to `L5` |
| `field` | string | `L2` to `L5` |
| `path` | string | nested structures, when `field` is not enough, and a key that is not a column of the dataset |
| `byte_offset` | integer | `L0` |
| `related` | array of locations | `L5` |

Requirements per layer:

- **`L0`** carries `byte_offset`, or nothing at all when the whole file is affected. Damage to the request of one record carries its `entity` and `row`.
- **`L1`** carries `row` or `path`.
- **`L2` to `L4`** carry `entity`, `row` and `field`, or `path`.
- **`L5`** carries a primary location plus `related`, because set integrity defects span more than one record. A duplicate primary key involves two rows and naming only one of them is useless to whoever has to look at it.

A `path` is written the way a column of a nested object is named, with a dot between the levels, so an added key `unexpected_key` at the top of the object has exactly that as its path. An entry with a `path` and no `field` is still about one record, and its `row` says which.

---

## Damage that did not happen is still named

**Silence is forbidden.** Everything the policy asked for is in the manifest, whether or not it happened. There are two ways for it not to happen, and each has its own place.

**No row of the dataset could carry it.** The dataset has no column of dates. The format does not know that layer. No column holds an identifier with a check digit. The tool describes the damage and does not carry it out yet. The answer is the same for every row, so it is said once, under `skipped` in the envelope, and takes no row.

**One row could not take it.** The damage was ordered in a row and the value there did not suit it, such as a surname with no letter to swap. Then it is an entry under `defects` like any other. It carries `applied: false`, the intended location, a `failure_kind` and a `failure_reason`, and the envelope counters make the total visible at a glance.

🔴 **A share of rows is spent only on damage that is possible.** A tool that orders impossible damage in rows leaves those rows clean, and a policy asking for a tenth of the rows damages a few in a hundred. So a kind of damage is either under `skipped` or in the entries, never in both, and a kind named under `skipped` is named once.

---

## Confidence, and why it is mandatory

- **`hard`** means a specification, an algorithm or a type is violated. The application must react. No reaction is a defect in the application.
- **`soft`** means the correct reaction depends on the business rules of the system under test. No reaction is not necessarily a defect.

Almost all of `L0` to `L2` is hard. Most of `L3` is hard, except the parts that depend on reference data rather than an algorithm, such as whether a postal code exists at all. Most of `L4` is soft, because business rules belong to the application. `REV` sits on both sides: a plus addressed email is hard because it conforms to the addressing specification, while a very long surname is soft because the upper limit is a product decision.

The level comes from the catalog entry, with one exception. An entry that expects acceptance is written as `soft` when its column holds a choice from a short list, such as a gender or a region, even where the catalog says `hard`. A form offers such a value rather than letting somebody type it, so an application that takes only what is on its list may refuse anything else. The rationale of the entry says when this happened. The exception never works the other way: a tool must not write `hard` where the catalog says `soft`.

In practice a team runs hard expectations first and enables soft ones once it has filled in an application profile.

---

## Application profile

The manifest core describes two levels: the fact of the defect, and the expected class of reaction. A third level is optional and **does not come from the tool**.

An application profile is a file owned by the team. It maps mutators to what one specific system is expected to do: an error code, an HTTP status, which field the message should point at. When a profile is supplied, entries carry a `profile` object with those values.

The reason for the split is that layers `L0` to `L3` are objective while `L4` is not. A discount over one hundred percent is a validation error in one application and a legitimate correction in another. Keeping that knowledge in a team owned file leaves the core universal and puts the specifics where they belong.

A side effect worth having: **the profile becomes a readable record of how the system reacts to bad data**, which is documentation nobody usually writes.

---

## Example

The identifiers below are synthetic and describe nobody. Several of them
satisfy the arithmetic of their scheme, because an entry about a pair being
wrong has to show two values that are each right on their own, and a national
identifier has no block that is never issued, so a value that satisfies the
arithmetic cannot be shown not to belong to somebody. Where one resembles a
real person that is a coincidence of arithmetic rather than a record of
anything. The values are computed rather than invented, and a test recomputes
them, so an implementation reading this example gets a pair that behaves the
way the entry says it does.

```json
{
  "spec_version": "0.3",
  "run": {
    "generated_at": "2026-08-01T10:14:22Z",
    "seed": 20260801,
    "locale": "pl-PL",
    "catalog_version": "0.1",
    "recipe": "shop-basic@1",
    "tag": "run-1042",
    "rows_total": 13,
    "entities": [
      { "entity": "customer", "rows_total": 5 },
      { "entity": "order", "rows_total": 8 }
    ],
    "rows_mutated": 5,
    "defects_requested": 6,
    "defects_applied": 5,
    "skipped": [
      {
        "mutator": "L3.range.unassigned",
        "layer": "L3",
        "failure_kind": "run_lacks_capability",
        "failure_reason": "No column of this dataset holds an identifier with a range that is never issued."
      }
    ]
  },
  "defects": [
    {
      "id": "d1",
      "location": { "entity": "customer", "row": 1, "field": "national_id" },
      "mutator": "L3.checksum.off_by_one",
      "layer": "L3",
      "applied": true,
      "value_before": "85011412345",
      "value_after": "85011412346",
      "expectation": "rejection",
      "confidence": "hard",
      "rationale": "The format is still valid and the check digit no longer matches.",
      "profile": { "code": "ERR_NATIONAL_ID_INVALID", "http_status": 422, "field": "national_id" }
    },
    {
      "id": "d3",
      "location": { "entity": "customer", "row": 3, "field": "national_id" },
      "mutator": "L4.coherence.national_id_vs_birthdate",
      "layer": "L4",
      "applied": true,
      "value_before": "08280298771",
      "value_after": "85011467895",
      "expectation": "rejection",
      "confidence": "soft",
      "rationale": "The identifier is valid on its own but encodes 1985 while the birth date says 2008."
    },
    {
      "id": "d4",
      "location": { "entity": "customer", "row": 4, "field": "email" },
      "mutator": "REV.email.plus_addressing",
      "layer": "REV",
      "applied": true,
      "value_before": "maria.w@example.test",
      "value_after": "maria+shop@example.test",
      "expectation": "acceptance",
      "confidence": "hard",
      "rationale": "The address conforms to the addressing specification. Rejecting it blocks a legitimate user."
    },
    {
      "id": "d6",
      "location": { "entity": "customer", "row": 2, "field": "last_name" },
      "mutator": "UNI.case.turkish_dotless_i",
      "layer": "UNI",
      "applied": false,
      "expectation": "acceptance",
      "confidence": "soft",
      "rationale": "A surname with a Turkish i is still a surname.",
      "failure_kind": "declined_by_mutator",
      "failure_reason": "The value has no letter i, so there is nothing to swap."
    }
  ]
}
```

Entry `d6` and the one line under `skipped` are the two ways of [not happening](#damage-that-did-not-happen-is-still-named). The first was ordered in row 2 and the surname there had nothing to swap. The second no row could carry, so it was ordered in none.

The `order` entity carries no defect at all and is still listed under `entities`. Without the list a reader would know only the entities some defect stands in, and a response record about those orders would name a table the manifest seemed never to have heard of.

---

## Exports

The canonical form is JSON. Other forms are derived from it and carry no information the JSON does not.

| Form | Purpose |
|---|---|
| JSON | canonical, for machines |
| CSV | for a spreadsheet and for review by a manual tester |
| Markdown | a readable table for a bug report |
| Gherkin `Examples` | pasted straight into an existing scenario |
| parameterised cases | for pytest, JUnit, NUnit |

### Gherkin mapping

| Column | Source |
|---|---|
| `row` | `location.row` |
| `field` | `location.field`, or `location.path` when there is no field |
| `mutator` | `mutator` |
| `expectation` | `expectation` |

Entries with `applied: false` are excluded from this export. There is nothing in the dataset for a test to send.

Entries whose expectation is `warning` are excluded as well, and for a different reason: what counts as a complaint is knowledge about one application rather than about the data, so a scenario has nothing to assert against such a row and would go green by not looking.

Entries with `only_in` are excluded too. A scenario takes its row out of the dataset, where that record is whole, so it would expect a healthy record to be refused.

All three exclusions are counted in the file, and so are the kinds of damage under `skipped`, so that an omission is a statement rather than a gap.

The Gherkin and parameterised forms are what decide whether this format is useful at all. They close the gap between having corrupted data and still having to write the assertions by hand.

### What each form carries, and why they differ

The forms are not three arrangements of one table. They differ by who opens them, and that decides which entries belong in each.

| Form | Entries | What closes it |
|---|---|---|
| Gherkin | applied only | a line counting what was left out |
| Markdown | applied only | a sentence counting what was left out |
| CSV | every ordered entry, then every kind of damage under `skipped` | nothing, because nothing is left out |

A row in the Gherkin form is an instruction to a test, so an entry that was not applied has nothing for a test to send. The Markdown form is pasted into a report about damage that happened, where fifty rows saying nothing happened bury the seven that did. The CSV form is a review of the whole run, and a table showing only what succeeded reads as the whole account of it. In every case the entries left out of a form are counted in it, so that an omission is a statement rather than a gap.

### CSV mapping

| Column | Source |
|---|---|
| `row` | `location.row` |
| `field` | `location.field`, or `location.path` when there is no field |
| `mutator` | `mutator` |
| `layer` | `layer` |
| `expectation` | `expectation` |
| `confidence` | `confidence` |
| `applied` | `applied`, as `yes` or `no` |
| `failure_kind` | `failure_kind`, empty when the damage was applied |
| `failure_reason` | `failure_reason`, empty when the damage was applied |
| `only_in` | `only_in`, empty when the data file carries the damage too |

A row for damage under `skipped` has `applied` set to `no`, and its `row`, `field`, `expectation` and `confidence` are empty. It was put in no row, so there is nothing for an application to do about it.

`value_before`, `value_after` and `json_after` are deliberately absent. They are in the JSON. They are also the one part of an entry that can be an attack payload rather than a description of one, and this form exists to be opened in a spreadsheet.

A value opening with `=`, `+`, `-`, `@`, a tab or a carriage return is written with a leading apostrophe, because a spreadsheet would otherwise run it as a formula rather than show it. The value can be a column name out of the file being damaged, so it is whatever its author wrote. This protects the first pass only: a leading apostrophe is commonly dropped when a spreadsheet saves the file and it is opened again. Read the JSON when the exact bytes matter.

### Markdown mapping

The columns are those of the Gherkin form. The table carries a rule row under its heading, without which the lines render as a paragraph rather than as a table. Entries with `only_in` stay in it, and a sentence under the table counts them.

---

## Verification

A tool reading a manifest compares each entry against what the application actually did. What the application did is written in the shape given by [the application response record](application-response.md). Four kinds of mismatch must be reported separately, because they mean different things.

- **Accepted although it should have been rejected.** A hole in validation.
- **Rejected although it should have been accepted.** Overzealous validation blocking legitimate users. This is what the `REV` module exists to find, and almost nobody tests for it.
- **Expected a mark, got silence.** The application took the value and said nothing where the entry expected it to complain. This is what an expectation of `warning` fails as.
- **The dataset arrived incomplete.** The rows of an entity the application answered for fall short of that entity's `rows_total` under `entities`. The row was neither accepted nor rejected, it disappeared on the way.

The first three assume the application reacted to the row somehow. The fourth is the case where it did not react at all, because it never saw the row. A receiver with a hard row limit that silently drops everything past it produces exactly this, and no per-row check finds it.

Which kind it was belongs in the report rather than in the exit status, because continuous integration needs one bit and a human needs the detail.

🔴 **A mismatch on an entry whose confidence is `soft` is reported and does not, on its own, make the run fail.** Soft means the correct reaction depends on rules belonging to the application rather than to the data, so a failing status on one would be the tool asserting something it was never entitled to assert. The first run at any site would be red for a reason nobody can act on, and a red nobody can act on teaches people to ignore the result.

🔴 **The records a manifest does not mention are the control group of the dataset.** A rejection shows that damage was caught only when a sound record would have been accepted. A tool that compares entries alone reports full agreement for an application behind an expired token, because it refuses the damaged records together with everything else. So the comparison also reads the answers for the records no entry names, and an application that refused every one of them fails the run. What else it says about a response as a whole is in [the application response record](application-response.md#what-the-tool-reports).

When a record carries several defects and their expectations disagree, one answer cannot settle all of them. A rejection settles the entries that expected one and says nothing about an entry that expected acceptance, so that entry is unsettled.

A question the response record does not carry the evidence to answer is neither a pass nor a failure. An entry expecting a mark cannot be settled by a record that never says whether anything was marked, and a report that counted it either way would be inventing the answer. Those entries are listed as unsettled, with what is missing.

---

## Versioning and compatibility

- The format evolves by **adding** fields. From version 1.0 the meaning of an existing field changes only with a new major version.
- 🔴 **Two versions below 1.0 changed what an existing field promises, and both are recorded here.** Version 0.3 did it to `defects` and `defects_requested`, as the entry about it below says. Before that, `schema_inference.columns` used to be one entry per column of the dataset with no exception, and it is now that up to a width the producer accounts for, with `columns_total` carrying the real one. Neither is left for somebody to find, because a versioning rule with a silent exception in its own history is worse than one that names it.
- **Mutator identifiers are permanent.** Manifests live for years inside other people's test repositories.
- **Consumers must ignore unknown fields** rather than failing on them, so that a manifest from a newer producer stays readable.
- A consumer that meets an unknown mutator identifier reports it as unknown instead of guessing.
- A tool must be able to read an older manifest and say what is missing from it.
- **Version 0.2 added `entities`.** A manifest written to 0.1 does not carry it, so a reader knows its entities only from the locations of its defects and the rows of each only when there is one. A comparison against such a manifest says that it held the rows to the dataset as a whole.
- 🔴 **Version 0.3 added `skipped`, and damage no row could carry moved there from `defects`.** Until then it was an entry like any other, with a row the policy had chosen, and `defects_requested` counted it. A reader that looked for it among the entries has to look under `skipped`, and the kind `excluded_by_policy` is new with it. A manifest written to 0.1 or 0.2 has no such list and names that damage among its entries.
- **Version 0.3 also added `json_after` and `only_in` to an entry**, and a last column `only_in` to the CSV form. Both are absent unless they apply, so an entry of a run that damages plain values looks as it did. From 0.3 an applied entry can also have no `value_after`, because some damage leaves no value behind.
- **An unknown MINOR version is read, and the reader says it did.** The rule above is about growth by adding, and a minor version is what adding produces. What the newer version added is invisible to an older reader by definition, so reading such a manifest in silence would report on evidence only partly understood.
- 🔴 **An unknown MAJOR version is refused.** A major version is the one where the meaning of an existing field changes, so a reader meeting one cannot know what it is holding. This matters most where a manifest is read to judge an application: a verdict drawn from a document the reader cannot claim to understand is worse than no verdict, because it will be believed.

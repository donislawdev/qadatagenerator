---
title: The window
seoTitle: "The window, screen by screen"
description: "Quick value, Recipe, Damage a file, Check values and Check results: what each screen of the window does, and which command does the same."
lead: "`qadg-gui` puts the same engine in a window. Each screen for the work does what a command does, and shows that command ready to copy."
---

## Quick value

Pick what to generate and get ten values to copy. It does what `qadg quick` does.

{{< window name="quick-website" alt="The Quick value screen with ten vehicle identification numbers drawn from the seed readme" >}}
Ten VINs from the seed `readme`. The first three are the ones the example in [Getting started](/docs/getting-started/) prints, because the window and `qadg quick` draw the same values from the same seed.
{{< /window >}}

## Recipe

Write or paste a recipe. It is checked as you type, shows what it describes, and runs when you ask. It does what `qadg validate` and `qadg generate` do.

Open an OpenAPI file, on the empty screen, makes a recipe from the description of your API. You can also drop the file on the window. [Make a recipe from your OpenAPI file](/docs/openapi/) says what it chooses and what to look over.

Every line of the recipe is numbered, the same way `qadg validate` counts lines in its messages. A line with a problem has a red mark beside its number, and a click on the problem on the right takes you to that line. Enter starts the next line indented like the one above, one step deeper after a line ending in a colon.

As you type, a list at the cursor shows what can be written there: the keys that fit that place in the recipe, and after a key such as `generator` or `type`, the values it takes, each with what it means. Typing narrows the list. The arrow keys choose, Enter or Tab writes the choice, and Esc closes the list. Ctrl+Space opens it at any time.

{{< window name="recipe-website" alt="The Recipe screen checking the shop.yaml recipe, with the files a run would write and the first rows of customers" >}}
The recipe from [Getting started](/docs/getting-started/), pasted in. The window checks it as you type, lists the files a run would write, says how many rows it would damage and how many kinds of damage are possible in this data, and shows the first rows before anything is written.
{{< /window >}}

The list named API requests for also writes every record as a request to your API, for Postman, Bruno, curl, k6 or JMeter. After the run the window shows the command that sends them. [Send the data to your API](/docs/api-requests/) has the whole way.

## Damage a file

Open a CSV file, see what each column holds and why, pick what to damage, see what would happen, then run it. It does what `qadg corrupt` does. More options has the same requests to your API.

{{< window name="take-website" alt="The Damage a file screen with customers.csv read column by column and four kinds of damage chosen" >}}
`customers.csv`, the file [Damage a file](/docs/damage-a-file/) runs `qadg corrupt` on, read column by column, with the four kinds of damage that command orders. The panel on the right says what a run would do before anything is written.
{{< /window >}}

## Check values

Paste values, one to a line, and see whether each one is correct and why not: a wrong check digit, a wrong length, a date inside a number that does not exist. It does what `qadg inspect` does, as you type. A correct number is not proof that it was ever issued, because no register is asked.

## Check results

Open a manifest, go through every ordered defect, and compare it with what your application did. It does what `qadg verify` does.

{{< window name="browser-website" alt="The Check results screen comparing a manifest with what an application did, with row 167 read out in full" >}}
The manifest of that run beside what an application did with every row. Row 167 is a card number with two digits swapped that the application took, though it should have been rejected. An entry marked `the damage declined` is one whose value did not suit the damage, and the card under the table says why.
{{< /window >}}

## Settings

Says what an AI assistant app on your computer may do with the program: read files, make new ones, and in which folders. Everything is off until you turn it on, and every change is saved at once. The screen also gives the text that adds the program to your assistant app. It does what `qadg mcp` does, and both change the same permission. [Let an AI assistant make the data](/docs/ai-assistants/) has the whole way.

## About

The version of the program and its licence, as `qadg --version` and `qadg --license` print them. Save the third-party licenses writes to a file the licences of the code, fonts and icons by other people inside the window, the part `qadg --license` prints for the command line.

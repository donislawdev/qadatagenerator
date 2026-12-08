---
title: Polish ID card number
seoTitle: "Polish ID card numbers for testing, check digit explained"
description: "How the check digit of a Polish identity card number (dowód osobisty) is calculated, and how to generate valid numbers and broken ones for your tests."
lead: "The number of a Polish identity card, the dowód osobisty, is three letters and six digits. The first of the digits is a check digit."
sources:
  - "Specimen of the Polish identity card on gov.pl, the pages about the e-dowód, read on 8 December 2026."
  - "PRADO, the register of identity documents of the Council of the European Union, entries POL-BO-03001 and POL-BO-04001, read on 8 December 2026."
---

## What the number is

Three capital letters, called the series, then six digits. The card prints a space between them, as in `ZZC 108201`. The program writes the nine characters without the space and reads both forms. The number says nothing about the person who holds the card.

## The check digit

The first of the six digits is the check digit. Count each letter as a number: A is 10, B is 11 and so on up to Z, which is 35. Multiply the three letters by 7, 3, 1 and the five digits after the check digit by 7, 3, 1, 7, 3. Add up the products and divide by 10. The remainder is the check digit.

On the specimen card `ZZC 108201` that is 7×35 + 3×35 + 1×12 + 7×0 + 3×8 + 1×2 + 7×0 + 3×1 = 391, so the check digit is 1.

The law on identity cards does not describe how the number is built. This rule is the one the numbers on the specimen cards published by the state follow.

## Valid numbers for your tests

{{< run "qadg quick pl_id_card --count 5 --seed example" >}}

The series is drawn from all 26 letters. No series is set aside for testing, so a generated number can match a real card: keep it in test systems.

## What your application should do with a broken one

Refuse a number whose check digit does not match, and one that is not three capital letters followed by six digits. A changed digit always shows. Two mistakes do not:

- A letter replaced by one 10 or 20 places away in the alphabet, such as A, K and U.
- Two neighbouring digits swapped when they differ by 5.

The program does not count such a swap as damage and says so in the manifest.

# Changelog

Everything a user would notice is recorded here.

The format follows Keep a Changelog and the versions follow Semantic
Versioning. A change that breaks a public contract gets a BREAKING section
first, because this tool has an unusual number of them: mutator identifiers,
manifest fields, recipe keys and exit codes all live in somebody else's
repository once they are released.

## [Unreleased]

### BREAKING

- `qadg corrupt` refuses a `--locale` this build has no data for. It ends with exit code 2 and
  names the locales it has, `en-US` and `pl-PL`. It used to accept any value and write it into the
  manifest as the locale of the data.

### Added

- Before a run, the Damage a file screen and `qadg corrupt --dry-run` say how many records of the
  file the run would damage and how many defects it would order. The run then reports the same
  number of defects ordered.
- When the share picks no record, which a small share of a small file can do, the screen and the
  dry run say that the damaged copy would be the same as the file, and what to change.
- A run that damaged nothing says why, in the window and on the command line, for `corrupt` and for
  `generate` with a policy.

### Changed

- The Damage a file screen shows the share of records as 5% in its field. The field used to be
  empty, and empty meant 5%.
- The Damage a file screen picks the data locale from a list, as the Quick value screen does.
- The heading over the per kind counts in the preview of a run reads "Defects this build can make,
  of those described", so that "3 of 9" no longer reads as a number of damaged values.

## [0.2.0] - 2026-11-28

First public release.

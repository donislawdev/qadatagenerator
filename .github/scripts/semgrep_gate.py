#!/usr/bin/env python3
"""Decide a run of semgrep.yml from the report the scanner wrote.

    python3 .github/scripts/semgrep_gate.py semgrep.json
    python3 .github/scripts/semgrep_gate.py --self-test

The report is the answer and the exit code of the scanner is not. Measured on
2026-08-27 in a neighbouring project of the same owner: a scan whose engine
failed printed four errors, exited with nought and wrote a file that was not
JSON. The option of the scanner that fails a run by severity is not used
either, because it knows INFO, WARNING and ERROR, and rules of the registry
also carry HIGH and CRITICAL.

What stops the run:

- a finding of severity ERROR, HIGH or CRITICAL
- a rule that could not run, which is not a rule that found nothing
- a report that is missing, is not JSON or says no file was read (exit 2)

Anything milder is printed and passes. So is a file read only in part, which is
what the scanner says about a shell script inside a workflow and about the
templates of the website.

Nothing is excused in this file. A finding somebody has read and settled carries
a nosemgrep comment beside the line with the reason, and a rule that says
nothing about this project is left out in semgrep.yml with the reason there.

Exit codes: 0 nothing to stop for, 1 something to read, 2 the report cannot be
trusted.

Adapted on 2026-12-22 from the same script in Testing Files Generator, a project
of the same owner under the same licence.
"""

import json
import sys

BLOCKING = ("ERROR", "HIGH", "CRITICAL")


def one_line(text, most):
    """The text on one line, and no more of it than fits a log."""
    return " ".join(str(text).split())[:most]


def severity(result):
    return str((result.get("extra") or {}).get("severity", "")).upper()


def describe(result):
    line = (result.get("start") or {}).get("line", "?")
    return "  %s:%s  [%s] %s\n      %s" % (
        result.get("path", "?"), line, severity(result) or "?", result.get("check_id", "?"),
        one_line((result.get("extra") or {}).get("message", ""), 300))


def judge(text):
    """The exit code for a report and the lines to print about it."""
    try:
        report = json.loads(text)
    except ValueError as exc:
        return 2, ["semgrep gate: the report is not JSON (%s), so the scan did not finish." % exc]
    if not isinstance(report, dict):
        return 2, ["semgrep gate: the report is a %s and not an object." % type(report).__name__]
    scanned = (report.get("paths") or {}).get("scanned") or []
    if not scanned:
        return 2, ["semgrep gate: the report says no file was read, so nothing was checked. "
                   "The scan ran in another folder or was given nothing."]

    results = report.get("results") or []
    blocking = [r for r in results if severity(r) in BLOCKING]
    milder = [r for r in results if severity(r) not in BLOCKING]
    problems = report.get("errors") or []
    failed = [e for e in problems if str(e.get("level", "")).lower() == "error"]

    lines = []
    if failed:
        lines.append("Rules that could not run:")
        lines += ["  %s" % one_line(e.get("message", "?"), 300) for e in failed]
    if blocking:
        lines.append("Findings that stop the run (%s):" % ", ".join(BLOCKING))
        lines += [describe(r) for r in blocking]
        lines.append("Fix it, or put a nosemgrep comment that names the rule and says why beside the line.")
    if milder:
        lines.append("Findings that do not stop the run:")
        lines += [describe(r) for r in milder]
    lines.append("semgrep: %d file(s) read, %d finding(s) that stop the run, %d milder, "
                 "%d rule(s) that could not run, %d warning(s) of the scanner"
                 % (len(scanned), len(blocking), len(milder), len(failed), len(problems) - len(failed)))
    return (1 if blocking or failed else 0), lines


def self_test():
    """Every verdict on a report made for it. Returns what came out wrong."""
    def report(**changed):
        whole = {"paths": {"scanned": ["a.go"]}, "results": [], "errors": []}
        whole.update(changed)
        return json.dumps(whole)

    def found(level):
        return [{"path": "a.go", "start": {"line": 3}, "check_id": "a.rule",
                 "extra": {"severity": level, "message": "said"}}]

    cases = [
        ("a clean report", report(), 0),
        ("an ERROR", report(results=found("ERROR")), 1),
        ("a HIGH, which the scanner's own option does not know", report(results=found("HIGH")), 1),
        ("a critical in small letters", report(results=found("critical")), 1),
        ("a WARNING", report(results=found("WARNING")), 0),
        ("a rule that could not run", report(errors=[{"level": "error", "message": "no"}]), 1),
        ("a file read in part", report(errors=[{"level": "warn", "message": "part"}]), 0),
        ("no file read", report(paths={"scanned": []}), 2),
        ("no word about files", json.dumps({"results": []}), 2),
        ("a list", "[]", 2),
        ("what a failed engine writes", "<ERROR: missing output>", 2),
        ("nothing", "", 2),
    ]
    return ["%s: exit %d, and %d was due" % (name, judge(text)[0], want)
            for name, text, want in cases if judge(text)[0] != want]


def main(args):
    if args == ["--self-test"]:
        wrong = self_test()
        for line in wrong:
            print("semgrep gate, self test: " + line, file=sys.stderr)
        if not wrong:
            print("semgrep gate: the self test passed")
        return 2 if wrong else 0
    if len(args) != 1:
        print("usage: semgrep_gate.py REPORT, or semgrep_gate.py --self-test", file=sys.stderr)
        return 2
    try:
        with open(args[0], encoding="utf-8") as handle:
            text = handle.read()
    except (OSError, UnicodeDecodeError) as exc:
        print("semgrep gate: cannot read the report: %s" % exc, file=sys.stderr)
        return 2
    code, lines = judge(text)
    print("\n".join(lines))
    return code


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))

#!/usr/bin/env python3
"""Fuzz every target of the tree, or one share of them.

    python3 .github/scripts/fuzz.py --each 20s
    python3 .github/scripts/fuzz.py --each 20m --share 2/2 --at-once 2
    python3 .github/scripts/fuzz.py --list
    python3 .github/scripts/fuzz.py --self-test

The targets are read out of the test files. Until 2026-12-22 they stood in a
list inside fuzz.yml, which named three while the tree had twelve, and nobody
noticed the other nine.

Every target of the share runs, also after one of them has failed, so one run
reports everything it found. A run of the go command that fuzzed nothing counts
as a failure: go test ends with success when the name it was given matches no
target.

Targets that run at once share the processors, so each of them tries fewer
inputs in the same time.

Exit codes: 0 nothing found, 1 a target failed, 2 nothing could be fuzzed.
"""

import argparse
import concurrent.futures
import os
import pathlib
import re
import subprocess
import sys
import tempfile

TARGET = re.compile(r"^func (Fuzz\w+)\(\w+ \*testing\.F\)", re.MULTILINE)
DURATION = re.compile(r"([1-9]\d*)([smh])", re.ASCII)
SECONDS = {"s": 1, "m": 60, "h": 3600}

# How long a target may take beside the fuzzing itself: building the package and
# running the inputs kept from earlier runs. One that hangs is stopped after it.
BESIDE = 600


def targets(root):
    """Every target below root as (package, name), in one order everywhere."""
    found = []
    for path in root.rglob("*_test.go"):
        for name in TARGET.findall(path.read_text(encoding="utf-8")):
            found.append(("./" + path.parent.relative_to(root).as_posix(), name))
    return sorted(found)


def share_of(everything, share):
    """The targets of one share, written 2/5 for the second of five."""
    which, of = (int(part) for part in share.split("/"))
    if not 1 <= which <= of:
        raise ValueError("there is no share %s" % share)
    return everything[which - 1::of]


def seconds(text):
    """How many seconds a duration such as 20s or 10m is."""
    match = DURATION.fullmatch(text)
    if not match:
        raise ValueError("write a duration as 20s or 10m, not as %s" % text)
    return int(match.group(1)) * SECONDS[match.group(2)]


def failure(code, output):
    """Why a run of one target counts as failed, or nothing."""
    if code != 0:
        return "it ended with %s" % code
    if "fuzz: elapsed" not in output:
        return "nothing was fuzzed"
    return ""


def workers(processors, at_once):
    """How many processes one target gets when so many targets run at once."""
    return max(1, processors // at_once)


def fuzz(root, package, name, length, parallel):
    """Fuzz one target for so many seconds. Returns why it failed, or nothing,
    and what is worth reading of what it said.

    One second for making a failing or an interesting input smaller, and not the
    minute go takes by default. Measured on 2026-12-22 on one of the targets: 25
    seconds gave 18 thousand tries with the minute and 245 thousand with the
    second, because the minute was spent on inputs that found nothing.
    """
    command = ["go", "test", "-run", "^$", "-fuzz", "^%s$" % name, "-fuzztime", "%ds" % length,
               "-fuzzminimizetime", "1s", "-parallel", str(parallel), package]
    try:
        done = subprocess.run(command, cwd=root, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                              encoding="utf-8", errors="replace", timeout=length + BESIDE,
                              check=False)
    except subprocess.TimeoutExpired:
        return "it was stopped, because it did not end %d minutes after its time" % (BESIDE // 60), ""
    why = failure(done.returncode, done.stdout)
    # Of a target that found nothing the last line of the count is enough. Of
    # one that failed everything but the count is worth reading.
    lines = done.stdout.splitlines()
    counted = [line for line in lines if line.startswith("fuzz: elapsed")]
    return why, "\n".join([line for line in lines if line not in counted] if why else counted[-1:])


def run(root, length, chosen, at_once):
    """Fuzz the chosen targets for so many seconds each and return the exit code."""
    if not chosen:
        print("fuzz: no target was found, so nothing was fuzzed", file=sys.stderr)
        return 2
    failed = []
    parallel = workers(os.cpu_count() or 1, at_once)
    with concurrent.futures.ThreadPoolExecutor(at_once) as pool:
        running = {pool.submit(fuzz, root, package, name, length, parallel): "%s %s" % (package, name)
                   for package, name in chosen}
        # Printed as each one ends, so what two of them say is never mixed.
        for ended in concurrent.futures.as_completed(running):
            why, said = ended.result()
            print("== %s\n%s" % (running[ended], said), flush=True)
            if why:
                failed.append("%s: %s" % (running[ended], why))
    print("fuzz: %d target(s) for %d s each, %d failed" % (len(chosen), length, len(failed)))
    if failed:
        print("\n".join("  " + line for line in failed))
        print("The input that broke a target is in testdata/fuzz beside its package. Add it to the "
              "seeds of the target together with the fix.")
    return 1 if failed else 0


def self_test():
    """Ask every decision above about a case made for it. Returns what is wrong."""
    wrong = []

    def due(what, got, want):
        if got != want:
            wrong.append("%s gave %r, and %r was due" % (what, got, want))

    with tempfile.TemporaryDirectory() as folder:
        root = pathlib.Path(folder)
        (root / "b").mkdir()
        (root / "b" / "x_test.go").write_text(
            "func FuzzTwo(f *testing.F) {\n// func FuzzNot(f *testing.F)\nfunc TestFuzz(t *testing.T) {\n",
            encoding="utf-8")
        (root / "a_test.go").write_text("func FuzzOne(f *testing.F) {\n", encoding="utf-8")
        (root / "b" / "x.go").write_text("func FuzzNoTest(f *testing.F) {\n", encoding="utf-8")
        due("the reading of the test files", targets(root), [("./.", "FuzzOne"), ("./b", "FuzzTwo")])
    everything = list(range(12))
    shares = [share_of(everything, "%d/5" % which) for which in range(1, 6)]
    due("the five shares put together", sorted(sum(shares, [])), everything)
    due("the largest share less the smallest", max(map(len, shares)) - min(map(len, shares)), 1)
    due("ten minutes", seconds("10m"), 600)
    due("four processors for two targets", workers(4, 2), 2)
    due("one processor for two targets", workers(1, 2), 1)
    for what, call in (("a share past the last", lambda: share_of(everything, "6/5")),
                       ("a duration without a unit", lambda: seconds("20")),
                       ("a duration with more behind it", lambda: seconds("20s -exec=x"))):
        try:
            wrong.append("%s was taken as %r" % (what, call()))
        except ValueError:
            pass
    due("a target that found nothing", failure(0, "fuzz: elapsed: 3s, execs: 9\nPASS"), "")
    due("a target that failed", failure(1, "fuzz: elapsed: 3s, execs: 9\nFAIL"), "it ended with 1")
    due("a name that matched no target", failure(0, "testing: warning: no fuzz tests to fuzz\nPASS"),
        "nothing was fuzzed")
    return wrong


def main():
    parser = argparse.ArgumentParser(description="Fuzz every target of the tree, or one share of them.")
    parser.add_argument("--each", default="20s", help="how long each target is fuzzed, such as 20s or 10m")
    parser.add_argument("--share", default="1/1", help="which share of the targets, such as 2/5")
    parser.add_argument("--at-once", type=int, default=1, help="how many targets run at the same time")
    parser.add_argument("--list", action="store_true", help="name the targets and fuzz nothing")
    parser.add_argument("--self-test", action="store_true", help="check this script and fuzz nothing")
    given = parser.parse_args()
    if given.self_test:
        wrong = self_test()
        for line in wrong:
            print("fuzz, self test: " + line, file=sys.stderr)
        if not wrong:
            print("fuzz: the self test passed")
        return 2 if wrong else 0
    root = pathlib.Path(__file__).resolve().parents[2]
    try:
        length = seconds(given.each)
        chosen = share_of(targets(root), given.share)
    except ValueError as exc:
        parser.error(str(exc))
    if given.at_once < 1:
        parser.error("at least one target has to run")
    if given.list:
        for package, name in chosen:
            print(package, name)
        return 0 if chosen else 2
    return run(root, length, chosen, given.at_once)


if __name__ == "__main__":
    sys.exit(main())

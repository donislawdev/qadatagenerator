#!/usr/bin/env python3
"""Say which of the versions written inside this repository have fallen behind.

    python3 .github/scripts/tool_versions.py
    python3 .github/scripts/tool_versions.py --self-test

Dependabot reads go.mod, the actions and the image of semgrep.yml. It does not
read a version written inside a command or in a file of ours, and those are the
compiler, the linters, the website generator, the software renderer that ships
with the window and the tool that builds the installer. This reads them where
they are written and asks each one's own registry what is newest:

- Go, everywhere the workflows, our own actions and go.mod name it, at go.dev
- a tool fetched with go run or go install, and golangci-lint, at the Go module
  proxy
- Hugo, and the renderer in .github/mesa-dist-win, at their GitHub releases
- WiX, at NuGet

A release younger than a week is mentioned and not asked for, which is the
cooldown of .github/dependabot.yml. Go is the exception, because its point
releases are mostly security fixes.

WiX is held at version 5 on purpose. Versions 6 and 7 come under the Open Source
Maintenance Fee, an agreement this project has not made. A newer 5 is asked for.

Exit codes: 0 nothing is behind, 1 something is, 2 a version could not be read
or a registry did not answer, so there is no whole answer.

Adapted on 2026-12-22 from the same script in Testing Files Generator, a project
of the same owner under the same licence.
"""

import datetime
import json
import os
import pathlib
import re
import sys
import time
import urllib.request

ROOT = pathlib.Path(__file__).resolve().parents[2]
# Where a step is written: in a workflow, or in an action of ours a workflow uses.
STEPS = (".github/workflows/*.yml", ".github/actions/*/action.yml")
RENDERER_PIN = ".github/mesa-dist-win"
INSTALLER_SCRIPT = ".github/scripts/build_msi.py"

HOLD = datetime.timedelta(days=7)

# Seconds before each try. A registry that misses one request is not a finding.
WAITS = (0, 5, 20)

# The most this reads of one answer. The longest one asked for is a page of
# GitHub releases, a few hundred kilobytes.
MOST = 16 * 1024 * 1024


class Unanswered(Exception):
    """A version that could not be read or compared, said in a sentence."""


def fetch(url):
    """The text a registry answers with, asked again when it does not come."""
    headers = {"User-Agent": "tool-versions"}
    token = os.environ.get("GH_TOKEN")
    if token and url.startswith("https://api.github.com/"):
        headers["Authorization"] = "Bearer " + token
    why = None
    for wait in WAITS:
        time.sleep(wait)
        try:
            with urllib.request.urlopen(urllib.request.Request(url, headers=headers), timeout=30) as answer:
                body = answer.read(MOST + 1)
        except OSError as exc:
            why = exc
            continue
        if len(body) > MOST:
            raise Unanswered("%s answered with more than %d bytes, which is no list of versions" % (url, MOST))
        return body.decode("utf-8")
    raise Unanswered("%s did not answer in %d tries: %s" % (url, len(WAITS), why))


def key(version):
    """A release as numbers to compare, or None for a release candidate."""
    bare = re.sub(r"^(v|go)", "", version)
    if not re.fullmatch(r"\d+(\.\d+)*", bare):
        return None
    return tuple(int(part) for part in bare.split("."))


def when(text):
    return datetime.datetime.fromisoformat(text.replace("Z", "+00:00"))


def the_one(found, what):
    """The one value a version is written with in every place that names it."""
    values = sorted(set(found))
    if not values:
        raise Unanswered("no version of %s was found, so nothing was asked about it" % what)
    if len(values) > 1:
        raise Unanswered("%s is written with %d different versions: %s" % (what, len(values), ", ".join(values)))
    if key(values[0]) is None:
        raise Unanswered("%s is at %s, which is not a release" % (what, values[0]))
    return values[0]


def verdict(pinned, released, now):
    """What to say about a version, and the release it should move to if any.

    released is every release with the time it came out.
    """
    newer = sorted(((key(v), v) for v in released if key(v) and key(v) > key(pinned)), reverse=True)
    old_enough = [v for _, v in newer if now - released[v] >= HOLD]
    young = [v for _, v in newer if now - released[v] < HOLD]
    said = "behind, %s is out" % old_enough[0] if old_enough else "current"
    if young:
        said += ", and %s came out %d day(s) ago" % (young[0], (now - released[young[0]]).days)
    return said, (old_enough[0] if old_enough else None)


def go_verdict(pinned, supported):
    """The same for Go, out of the releases go.dev lists: the newest of each
    line that still gets fixes."""
    line = key(pinned)[:2]
    lines = {key(v)[:2]: v for v in supported if key(v)}
    if not lines:
        raise Unanswered("go.dev named no release of Go")
    newest = lines[max(lines)]
    if line not in lines:
        return "behind, Go %d.%d gets no more fixes and %s is out" % (line + (newest,)), newest
    if key(lines[line]) > key(pinned):
        return "behind, %s is out" % lines[line], lines[line]
    if max(lines) > line:
        return "current, and %s starts a newer line" % newest, None
    return "current", None


def read_pins(files):
    """Every version this asks about, by what it is a version of.

    files is the text of every file that may name one, by path.
    """
    flows = "\n".join(text for rel, text in sorted(files.items()) if rel.endswith(".yml"))
    pins = {}

    go = re.findall(r"^\s*GOTOOLCHAIN:\s*go([\d.]+)", flows, re.M)
    go += re.findall(r"^\s*go-version(?:-input)?:\s*\"([^\"]+)\"", flows, re.M)
    go += re.findall(r"^go ([\d.]+)$", files.get("go.mod", ""), re.M)
    pins["go"] = go

    for module, version in re.findall(r"go (?:run|install) ([\w./-]+?)/cmd/[\w-]+@(\S+)", flows):
        pins.setdefault("module " + module, []).append(version)
    pins["module github.com/golangci/golangci-lint/v2"] = re.findall(
        r"golangci/golangci-lint-action@.*\n\s+with:\n\s+version:\s*(\S+)", flows)

    pins["release gohugoio/hugo"] = re.findall(r"^\s*HUGO_VERSION:\s*\"([^\"]+)\"", flows, re.M)
    pins["release pal1000/mesa-dist-win"] = re.findall(r"^version=(\S+)$", files.get(RENDERER_PIN, ""), re.M)

    pins["wix"] = re.findall(r"dotnet tool install --global wix --version (\d\S*)", flows)
    pins["wix"] += re.findall(r"^WIX_VERSION = \"([^\"]+)\"", files.get(INSTALLER_SCRIPT, ""), re.M)
    return pins


def ask_module(module, pinned, now):
    # The proxy wants an upper case letter as "!" and the small one.
    path = re.sub(r"[A-Z]", lambda m: "!" + m.group(0).lower(), module)
    base = "https://proxy.golang.org/%s/@v/" % path
    newer = [v for v in fetch(base + "list").split() if key(v) and key(v) > key(pinned)]
    return verdict(pinned, {v: when(json.loads(fetch(base + v + ".info"))["Time"]) for v in newer}, now)


def ask_releases(project, pinned, now):
    listed = json.loads(fetch("https://api.github.com/repos/%s/releases?per_page=30" % project))
    released = {r["tag_name"]: when(r["published_at"]) for r in listed
                if not r["draft"] and not r["prerelease"]}
    if not any(key(v) for v in released):
        raise Unanswered("%s lists no release this can compare" % project)
    return verdict(pinned, released, now)


def ask_wix(pinned):
    listed = json.loads(fetch("https://api.nuget.org/v3-flatcontainer/wix/index.json"))["versions"]
    same = [v for v in listed if key(v) and key(v)[0] == key(pinned)[0]]
    newest = max(same, key=key, default=pinned)
    if key(newest) > key(pinned):
        return "behind, %s is out" % newest, newest
    return "current, and held at version %d on purpose" % key(pinned)[0], None


def ask(what, pinned, now):
    kind, _, name = what.partition(" ")
    if kind == "go":
        listed = json.loads(fetch("https://go.dev/dl/?mode=json"))
        return go_verdict(pinned, [r["version"][2:] for r in listed if r["stable"]])
    if kind == "module":
        return ask_module(name, pinned, now)
    if kind == "release":
        return ask_releases(name, pinned, now)
    return ask_wix(pinned)


def tree():
    files = {p.relative_to(ROOT).as_posix(): p.read_text(encoding="utf-8")
             for steps in STEPS for p in ROOT.glob(steps)}
    for rel in ("go.mod", RENDERER_PIN, INSTALLER_SCRIPT):
        files[rel] = (ROOT / rel).read_text(encoding="utf-8")
    return files


def self_test():
    """The verdicts and the reading of versions, on examples made for them and
    with no network. Returns what came out wrong."""
    now = when("2026-12-22T12:00:00Z")
    old, young = when("2026-12-01T00:00:00Z"), when("2026-12-20T00:00:00Z")
    wrong = []

    def same(name, got, want):
        if got != want:
            wrong.append("%s: %r, and %r was due" % (name, got, want))

    def refused(name, call, *args):
        try:
            wrong.append("%s: answered %r, and a refusal was due" % (name, call(*args)))
        except Unanswered:
            pass

    same("nothing newer", verdict("v1.2.0", {"v1.2.0": old, "v1.1.9": old}, now), ("current", None))
    same("a newer one", verdict("v1.9.0", {"v1.10.0": old}, now), ("behind, v1.10.0 is out", "v1.10.0"))
    same("a young one", verdict("v1.0.0", {"v1.0.1": young}, now)[1], None)
    same("a young one after an old one", verdict("v1.0.0", {"v1.0.1": old, "v1.0.2": young}, now)[1], "v1.0.1")
    same("a release candidate", verdict("v1.0.0", {"v2.0.0-rc.1": old}, now), ("current", None))
    same("Go with a fix", go_verdict("1.27.5", ["1.27.6", "1.26.13"])[1], "1.27.6")
    same("Go at the newest", go_verdict("1.27.5", ["1.27.5", "1.26.12"]), ("current", None))
    same("Go with a newer line", go_verdict("1.27.5", ["1.28.0", "1.27.5"])[1], None)
    same("Go out of support", go_verdict("1.27.5", ["1.29.0", "1.28.3"])[1], "1.29.0")
    refused("no release of Go", go_verdict, "1.27.5", [])
    refused("two versions of one thing", the_one, ["1.0", "1.1"], "it")
    refused("no version", the_one, [], "it")
    refused("a branch", the_one, ["latest"], "it")

    # Of the tree itself, so a version written in a new way is a red run and
    # not a tool nobody asks about.
    pins = read_pins(tree())
    for what in sorted(pins):
        try:
            the_one(pins[what], what)
        except Unanswered as exc:
            wrong.append(str(exc))
    for what in ("module honnef.co/go/tools", "module github.com/google/osv-scanner/v2"):
        if what not in pins:
            wrong.append("no version of %s was read out of the workflows" % what)
    return wrong


def report_self_test():
    wrong = self_test()
    for line in wrong:
        print("tool versions, self test: " + line, file=sys.stderr)
    if not wrong:
        print("tool versions: the self test passed")
    return 2 if wrong else 0


def main(args):
    if args == ["--self-test"]:
        return report_self_test()
    if args:
        print("usage: tool_versions.py, or tool_versions.py --self-test", file=sys.stderr)
        return 2

    now = datetime.datetime.now(datetime.timezone.utc)
    behind = unanswered = 0
    # Every one is asked even after one fails, or the first registry that is
    # down would hide what the others say.
    for what, found in sorted(read_pins(tree()).items()):
        name = what.partition(" ")[2] or what
        try:
            pinned = the_one(found, name)
            said, due = ask(what, pinned, now)
        except (Unanswered, ValueError, KeyError, TypeError) as exc:
            unanswered += 1
            print("::error::%s: no answer (%s: %s)" % (name, type(exc).__name__, exc))
            continue
        behind += due is not None
        print("%s%s %s: %s" % ("::error::" if due else "", name, pinned, said))
    print("%d behind, %d without an answer" % (behind, unanswered))
    if unanswered:
        return 2
    return 1 if behind else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))

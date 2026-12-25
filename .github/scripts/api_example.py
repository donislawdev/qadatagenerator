#!/usr/bin/env python3
"""Walk through examples/api the way its README tells a reader to, and hold it to what it says.

    python .github/scripts/api_example.py <qadg>

It starts the API of the example, writes the requests with the qadg it is given, sends them with
the command of the README and compares the answers. The API as it is has to end the comparison
with exit code 4 and with every line the README quotes, and the repaired one with 0. The recipe
made from the description of the API has to make customers the repaired API takes, all of them.

This is the one place where requests this program writes reach a server in CI. The tests in Go
read the files and send nothing, and they cannot tell that a tool sends something else.

Exit status 0 when both ways end as the README says, 1 otherwise.
"""
import contextlib
import csv
import pathlib
import re
import socket
import subprocess
import sys
import tempfile
import time

EXAMPLE = pathlib.Path(__file__).resolve().parents[2] / "examples" / "api"
README = (EXAMPLE / "README.md").read_text(encoding="utf-8")
PORT_IN_README = "8080"
COMPARE_FOUND, COMPARE_CLEAN = 4, 0
CREATED = "201"


def command(beginning, **places):
    """A command of the README, by how it begins, with some of its words replaced."""
    line = next((line for line in README.splitlines() if line.startswith(beginning)), None)
    if line is None:
        sys.exit(f"the README has no command that begins with {beginning!r}")
    return [places.get(word, word) for word in line.split()]


def free_port():
    with socket.socket() as taken:
        taken.bind(("127.0.0.1", 0))
        return str(taken.getsockname()[1])


@contextlib.contextmanager
def running(port, *flags):
    """The API of the example on a port of its own, once it answers."""
    server = subprocess.Popen([sys.executable, "server.py", "--port", port, *flags], cwd=EXAMPLE)
    try:
        for _ in range(100):
            with socket.socket() as asking:
                if asking.connect_ex(("127.0.0.1", int(port))) == 0:
                    break
            time.sleep(0.1)
        else:
            sys.exit("the API of the example did not start in ten seconds")
        yield
    finally:
        server.terminate()
        server.wait()


def send(qadg, out, *flags, **places):
    """The steps of the README up to the answers, which are then in results.csv of out."""
    port = free_port()
    generate = [word.replace(PORT_IN_README, port)
                for word in command("qadg generate", qadg=qadg, out=str(out), **places)]
    with running(port, *flags):
        subprocess.run(generate, cwd=EXAMPLE, check=True)
        subprocess.run(command("curl"), cwd=out, check=True, stdout=subprocess.DEVNULL)


def from_description(qadg, folder):
    """What is wrong with the recipe made from the description of the API, or nothing."""
    line = command("qadg recipe", qadg=qadg)
    recipe, out = folder / line[-1], folder / "described"
    # The README sends the recipe to a file with the > of a shell, and there is no shell here.
    made = subprocess.run(line[:line.index(">")], cwd=EXAMPLE, check=True, stdout=subprocess.PIPE)
    recipe.write_bytes(made.stdout)
    send(qadg, out, "--fixed", **{"customers.yaml": str(recipe)})
    with open(out / "results.csv", encoding="utf-8", newline="") as answers:
        statuses = [answer["status"] for answer in csv.DictReader(answers)]
    refused = [status for status in statuses if status != CREATED]
    if refused or not statuses:
        return [f"of {len(statuses)} customers made from the description the repaired API refused {len(refused)}"]
    return []


def compare(qadg, folder, *flags):
    """The exit code and the text of the comparison, after the steps of the README."""
    out = folder / ("out" + "".join(flags))
    send(qadg, out, *flags)
    ended = subprocess.run(command("qadg verify", qadg=qadg), cwd=out, stdout=subprocess.PIPE,
                           stderr=subprocess.STDOUT, encoding="utf-8")
    return ended.returncode, ended.stdout


def main():
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    qadg = str(pathlib.Path(sys.argv[1]).resolve())
    quoted = re.findall(r"^error: .+$", README, re.M)
    if len(quoted) != 4:
        sys.exit(f"the README quotes {len(quoted)} lines of the comparison and not four")
    wrong = []
    with tempfile.TemporaryDirectory() as folder:
        code, said = compare(qadg, pathlib.Path(folder))
        lines = said.splitlines()
        wrong += [f"the comparison does not say: {line}" for line in quoted
                  if not any(printed.startswith(line.removesuffix(" ...")) for printed in lines)]
        if code != COMPARE_FOUND:
            wrong.append(f"the API with its mistakes ended with exit code {code} and not {COMPARE_FOUND}")
        repaired, after = compare(qadg, pathlib.Path(folder), "--fixed")
        if repaired != COMPARE_CLEAN:
            wrong.append(f"the repaired API ended with exit code {repaired} and not {COMPARE_CLEAN}:\n{after}")
        wrong += from_description(qadg, pathlib.Path(folder))
    if wrong:
        sys.exit("\n".join([*wrong, "The comparison of the API with its mistakes said:", said]))
    print("The example ends the way its README says.")


if __name__ == "__main__":
    main()

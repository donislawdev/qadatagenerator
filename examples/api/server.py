#!/usr/bin/env python3
"""A small API with four mistakes in it, to try the requests of QA Data Generator on.

    python server.py             the API as it is
    python server.py --fixed     the same API with the four mistakes repaired
    python server.py --port 9000 on another port than 8080

It takes customers at POST /customers. A customer it takes is answered with 201, one it
refuses with 400 or 422, and nothing is stored. Only this computer can reach it. It needs
Python 3.9 or newer and no packages.

The four mistakes, each of them common:

  1. Nobody checks how long a name is, so a name too long for its column gets in.
  2. A card number is taken when it has 12 to 19 digits. The check digit at its end is not
     checked, so a mistyped number gets in.
  3. A field that is missing or null ends in an error of the server, 500, where the sender
     should be told what is missing.
  4. A name may hold letters from A to Z and nothing else, so O'Brien is turned away.
"""

import argparse
import datetime
import json
import re
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

LONGEST_NAME = 30


def name_problem(name, fixed):
    if not name.strip():
        return "is empty"
    if not fixed:
        return None if re.fullmatch("[A-Za-z ]+", name) else "holds something else than letters"
    if len(name) > LONGEST_NAME:
        return f"is longer than {LONGEST_NAME} characters"
    if name != name.strip() or not all(symbol.isprintable() for symbol in name):
        return "holds a character no name has"
    return None


def date_problem(date):
    if not re.fullmatch("[0-9]{4}-[0-9]{2}-[0-9]{2}", date):
        return "is not written as year-month-day"
    try:
        born = datetime.date.fromisoformat(date)
    except ValueError:
        return "is a day that does not exist"
    return "is in the future" if born > datetime.date.today() else None


def card_problem(card, fixed):
    digits = re.sub("[ -]", "", card)
    if not re.fullmatch("[0-9]{12,19}", digits):
        return "is not a card number"
    return "has a wrong check digit" if fixed and not check_digit_fits(digits) else None


def check_digit_fits(digits):
    """The Luhn check: every second digit from the right counts twice."""
    total = 0
    for place, digit in enumerate(reversed(digits)):
        value = int(digit) * (1 + place % 2)
        total += value - 9 if value > 9 else value
    return total % 10 == 0


def problem_with(customer, fixed):
    """What is wrong with a customer, or None when nothing is."""
    if fixed:
        for field in ("id", "first_name", "last_name", "birth_date", "card", "newsletter"):
            if customer.get(field) is None:
                return f"{field} is missing"
    if type(customer["id"]) is not int:
        return "id is not a whole number"
    if type(customer["newsletter"]) is not bool:
        return "newsletter is not true or false"
    return problem_with_text(customer, fixed)


def problem_with_text(customer, fixed):
    """What is wrong with the fields that hold text, or None when nothing is."""
    checks = {
        "first_name": lambda value: name_problem(value, fixed),
        "last_name": lambda value: name_problem(value, fixed),
        "birth_date": date_problem,
        "card": lambda value: card_problem(value, fixed),
    }
    for field, check in checks.items():
        if not isinstance(customer[field], str):
            # Without the repair a field that is null is one that is missing.
            if customer[field] is None:
                raise TypeError(f"{field} is null")
            return f"{field} is not text"
        problem = check(customer[field])
        if problem:
            return f"{field} {problem}"
    return None


def once(pairs):
    """An object of JSON whose names are all different, which json does not check by itself."""
    if len({name for name, _ in pairs}) < len(pairs):
        raise ValueError("a name stands twice in one object")
    return dict(pairs)


def answer_to(body, content_type, fixed):
    """The status and the message one request is answered with."""
    if content_type != "application/json":
        return 415, "send the customer as application/json"
    try:
        customer = json.loads(body.decode("utf-8"), object_pairs_hook=once)
    except ValueError:
        return 400, "the body is not JSON"
    if not isinstance(customer, dict):
        return 400, "the body is not one customer"
    try:
        problem = problem_with(customer, fixed)
    except (KeyError, TypeError):
        return 500, "the server failed"
    return (422, problem) if problem else (201, "created")


class Customers(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"
    fixed = False

    def do_POST(self):
        body = self.rfile.read(int(self.headers.get("Content-Length") or 0))
        if self.path == "/customers":
            status, message = answer_to(body, self.headers.get_content_type(), self.fixed)
        else:
            status, message = 404, "customers are taken at /customers"
        said = json.dumps({"message": message}).encode("utf-8") + b"\n"
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(said)))
        self.end_headers()
        self.wfile.write(said)


def main():
    parser = argparse.ArgumentParser(description="A small API with four mistakes in it.")
    parser.add_argument("--fixed", action="store_true", help="repair the four mistakes")
    parser.add_argument("--port", type=int, default=8080, help="the port to listen on, 8080 unless you say otherwise")
    asked = parser.parse_args()
    Customers.fixed = asked.fixed
    with ThreadingHTTPServer(("127.0.0.1", asked.port), Customers) as server:
        print(f"Taking customers at http://localhost:{server.server_port}/customers. Press Ctrl+C to stop.", flush=True)
        try:
            server.serve_forever()
        except KeyboardInterrupt:
            print("Stopped.")


if __name__ == "__main__":
    main()

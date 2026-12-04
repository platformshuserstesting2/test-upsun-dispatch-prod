"""Add numbers given on the command line.

Usage:
    python add_numbers.py 1 2 3.5   # prints 6.5
"""

import argparse
import math
import re
from fractions import Fraction


def parse_number(text):
    """Parse text as an int if possible, otherwise as a float."""
    try:
        return int(text)
    except ValueError:
        pass
    try:
        value = float(text)
    except ValueError:
        raise argparse.ArgumentTypeError("invalid number: %r" % text)
    if not math.isfinite(value):
        raise argparse.ArgumentTypeError("invalid number: %r" % text)
    return value


def add_numbers(numbers):
    """Return the sum of an iterable of numbers.

    The result is an int when every input is an int, otherwise a float.
    Raises ValueError if the total is not a finite number.
    """
    numbers = list(numbers)
    floats = [n for n in numbers if isinstance(n, float)]
    int_total = sum(n for n in numbers if not isinstance(n, float))
    if not floats:
        return int_total
    # Add exactly so an intermediate overflow can't reject a finite total.
    try:
        total = float(sum(map(Fraction, floats)) + int_total)
    except OverflowError:
        raise ValueError("sum is too large")
    if not math.isfinite(total):
        raise ValueError("sum is not a finite number")
    return total


def main(argv=None):
    parser = argparse.ArgumentParser(description="Add numbers together.")
    parser.add_argument(
        "numbers",
        nargs="+",
        type=parse_number,
        help="integers or floats to add",
    )
    # Older Pythons (before 3.14) don't treat exponent forms like -1e5 as
    # negative numbers and would reject them as unknown options. Underscores
    # are allowed so that -1_000 is read like 1_000.
    parser._negative_number_matcher = re.compile(
        r"^-(\d+(_\d+)*(\.(\d+(_\d+)*)?)?|\.\d+(_\d+)*)([eE][+-]?\d+(_\d+)*)?$"
    )
    args = parser.parse_args(argv)
    try:
        # str() of an int with more than 4300 digits raises ValueError.
        text = str(add_numbers(args.numbers))
    except ValueError as exc:
        parser.error(str(exc))
    print(text)


if __name__ == "__main__":
    main()

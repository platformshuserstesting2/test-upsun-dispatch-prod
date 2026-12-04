"""Add numbers given on the command line.

Usage:
    python add_numbers.py 1 2 3.5   # prints 6.5
"""

import argparse
import math
import re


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
    """
    return sum(numbers)


def main(argv=None):
    parser = argparse.ArgumentParser(description="Add numbers together.")
    parser.add_argument(
        "numbers",
        nargs="+",
        type=parse_number,
        help="integers or floats to add",
    )
    # Older Pythons (before 3.14) don't treat exponent forms like -1e5 as
    # negative numbers and would reject them as unknown options.
    parser._negative_number_matcher = re.compile(
        r"^-(\d+\.?\d*|\.\d+)([eE][+-]?\d+)?$"
    )
    args = parser.parse_args(argv)
    print(add_numbers(args.numbers))


if __name__ == "__main__":
    main()

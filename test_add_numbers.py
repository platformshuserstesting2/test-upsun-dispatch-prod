import contextlib
import io
import unittest

from add_numbers import add_numbers, main


def run_main(argv):
    out = io.StringIO()
    with contextlib.redirect_stdout(out):
        main(argv)
    return out.getvalue().strip()


class AddNumbersFunctionTests(unittest.TestCase):
    def test_integers(self):
        result = add_numbers([1, 2, 3])
        self.assertEqual(result, 6)
        self.assertIsInstance(result, int)

    def test_floats(self):
        self.assertEqual(add_numbers([1.5, 2]), 3.5)

    def test_negative(self):
        self.assertEqual(add_numbers([-1, 5]), 4)


class CliTests(unittest.TestCase):
    def test_integers_print_without_decimal(self):
        self.assertEqual(run_main(["1", "2", "3"]), "6")

    def test_mixed_floats(self):
        self.assertEqual(run_main(["1", "2", "3.5"]), "6.5")
        self.assertEqual(run_main(["1.5", "2"]), "3.5")

    def test_negative_numbers(self):
        self.assertEqual(run_main(["-1", "5"]), "4")
        self.assertEqual(run_main(["-1.5", "2"]), "0.5")

    def test_negative_exponent_numbers(self):
        self.assertEqual(run_main(["-1e5", "3"]), "-99997.0")
        self.assertEqual(run_main(["-1.5E+2", "-2e-1"]), "-150.2")

    def test_no_arguments_exits_2(self):
        with contextlib.redirect_stderr(io.StringIO()):
            with self.assertRaises(SystemExit) as ctx:
                main([])
        self.assertEqual(ctx.exception.code, 2)

    def test_non_numeric_exits_2(self):
        with contextlib.redirect_stderr(io.StringIO()):
            with self.assertRaises(SystemExit) as ctx:
                main(["1", "a"])
        self.assertEqual(ctx.exception.code, 2)

    def test_non_finite_exits_2(self):
        for bad in ("nan", "inf", "-inf", "infinity", "1e400"):
            with self.subTest(bad=bad):
                with contextlib.redirect_stderr(io.StringIO()):
                    with self.assertRaises(SystemExit) as ctx:
                        main(["1", bad])
                self.assertEqual(ctx.exception.code, 2)


if __name__ == "__main__":
    unittest.main()

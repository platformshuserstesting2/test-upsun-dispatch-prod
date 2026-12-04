test for upsun production

## Adding numbers

`add_numbers.py` sums any number of integers or floats given as arguments:

```
python add_numbers.py 1 2 3.5   # 6.5
python add_numbers.py 1 2 3     # 6
python add_numbers.py -1 5      # 4
```

Running it with no arguments, or with a non-numeric argument, prints a usage
error and exits with code 2. The function can also be imported:

```python
from add_numbers import add_numbers

add_numbers([1, 2, 3])  # 6
```

Run the tests with `python3 -m unittest -v`.

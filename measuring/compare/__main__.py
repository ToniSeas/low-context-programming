"""python -m compare <group before> <group after> <results of an example>..."""

import sys
from pathlib import Path

from compare import compare

before, after, *files = sys.argv[1:]
table, result = compare(before, after, [Path(file).expanduser() for file in files])
print(f"{table}\n\n{result}")

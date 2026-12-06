"""Emit the Go -run expression for one hosted PostgreSQL contract partition."""

import argparse
import re
import subprocess
import sys


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary")
    parser.add_argument("shard", type=int)
    parser.add_argument("count", type=int)
    args = parser.parse_args()
    if not 0 <= args.shard < args.count:
        parser.error("shard must be a zero-based index below count")
    listing = subprocess.check_output(
        [args.binary, "-test.list", "^(Test|Example|Fuzz)"], text=True,
    )
    names = sorted(listing.splitlines())
    if len(names) < args.count or len(names) != len(set(names)):
        raise ValueError("empty partition or duplicate Go check")
    if not all(re.fullmatch(r"(?:Test|Example|Fuzz)\w*", name) for name in names):
        raise ValueError("unexpected entry in the test binary inventory")
    selected = names[args.shard::args.count]
    print(f"Partition {args.shard + 1}/{args.count}: {len(selected)} of {len(names)} database checks", file=sys.stderr)
    print("^(" + "|".join(map(re.escape, selected)) + ")$")


if __name__ == "__main__":
    main()

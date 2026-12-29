"""Makes programs of an example, and measures them.

python -m make <example> <work> <group>=<page>... [--runs 3]

A group is a name with the page of rules that its sessions get as AGENTS.md, such as `with=LCP.md`.
A group without a page, such as `without=`, gets nothing. The work folder has to be outside every repository, because
a session also reads the AGENTS.md of the folders above it. It gets each program and `<example>.json`, which
`python -m compare` reads. After an interruption, the same command goes on after the last finished request.
"""

import argparse
import json
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

import example
from container import build
from make import finished, save

AT_ONCE = 3  # more can overload Docker, and then the sessions wait for their commands


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("example")
    parser.add_argument("work", type=Path)
    parser.add_argument("groups", nargs="+", metavar="group=page")
    parser.add_argument("--runs", type=int, default=3)
    options = parser.parse_args()
    folder, work = example.EXAMPLES / options.example, options.work.expanduser().resolve() / options.example
    work.mkdir(parents=True, exist_ok=True)
    image = build(folder)
    groups = dict(group.split("=", 1) for group in options.groups)
    with ThreadPoolExecutor(AT_ONCE) as pool:
        jobs = {
            group: [pool.submit(finished, folder, image, work / f"{group}-{run}", page) for run in range(options.runs)]
            for group, page in groups.items()
        }
        results = {group: [job.result() for job in started] for group, started in jobs.items()}
    record = work.parent / f"{options.example}.json"
    earlier = json.loads(record.read_text(encoding="utf-8")) if record.exists() else {}
    save(record, earlier | results)


main()

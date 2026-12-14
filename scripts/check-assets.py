#!/usr/bin/env python3
"""Compare the Go assets with the pinned oxblade-icon-sets Git tree."""

import argparse
import io
from pathlib import Path
import subprocess
import tarfile
import tomllib

ROOT = Path(__file__).resolve().parents[1]


def verify_tree(archive, source, destination, *, count=None):
    """Compare every file under a directory and reject extra files."""
    members = {
        Path(member.name.removeprefix(source + "/")): member
        for member in archive
        if member.isfile() and member.name.startswith(source + "/")
    }
    paths = {path.relative_to(destination) for path in destination.rglob("*") if path.is_file()}
    if paths != members.keys():
        difference = min(paths.symmetric_difference(members))
        raise ValueError(f"{destination.relative_to(ROOT) / difference}: missing or extra file")
    if count is not None and len(members) != count:
        raise ValueError(f"{source}: found {len(members)} files, expected {count}")
    for path, member in members.items():
        check_file(archive, member, destination / path)


def check_file(archive, member, path):
    with archive.extractfile(member) as original:
        if path.is_symlink() or not path.is_file() or path.read_bytes() != original.read():
            raise ValueError(f"{path.relative_to(ROOT)}: differs from the pinned Git tree")


def check_assets(checkout):
    with (ROOT / "sets.toml").open("rb") as file:
        pins = tomllib.load(file)
    commit = pins.pop("twin")["commit"]
    data = subprocess.check_output(
        ["git", "-C", str(checkout), "archive", commit, "crates", "license-sources"]
    )
    with tarfile.open(fileobj=io.BytesIO(data), mode="r:") as archive:
        for spec in pins.values():
            source = f"crates/{spec['twin_crate']}"
            destination = ROOT / spec["directory"]
            notice = archive.getmember(f"{source}/NOTICE")
            check_file(archive, notice, destination / "NOTICE")
            verify_tree(archive, f"{source}/LICENSES", destination / "LICENSES")
            for part in spec.get("parts", []):
                style = part["directory"]
                check_file(archive, notice, destination / style / "NOTICE")
                verify_tree(
                    archive, f"{source}/svg/{style}", destination / style / "svg", count=part["count"]
                )
            if "parts" not in spec:
                verify_tree(archive, f"{source}/svg", destination / "svg", count=spec["count"])
            print(f"{spec['directory']}: verified {spec['count']:,} SVGs and attribution files")
        for source, destination in (
            ("crates/oxblade-lucide/LICENSES/ISC.txt", "LICENSES/ISC.txt"),
            ("license-sources/CC-BY-4.0.txt", "LICENSES/CC-BY-4.0.txt"),
            ("license-sources/CC-BY-4.0.txt", "license-sources/CC-BY-4.0.txt"),
        ):
            check_file(archive, archive.getmember(source), ROOT / destination)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("checkout", type=Path, help="path to a Git checkout of oxblade-icon-sets")
    args = parser.parse_args()
    try:
        check_assets(args.checkout)
    except (OSError, KeyError, ValueError, subprocess.CalledProcessError) as error:
        parser.exit(1, f"{error}\n")


if __name__ == "__main__":
    main()

#!/usr/bin/env python3
"""Stamp the release version (base + UTC DDMM) into the canonical files."""

from __future__ import annotations

import argparse
import datetime
import pathlib
import re

ROOT = pathlib.Path(__file__).resolve().parents[2]


def replace_exact(path: pathlib.Path, pattern: str, replacement: str, expected: int) -> None:
    text = path.read_text(encoding="utf-8")
    updated, count = re.subn(pattern, replacement, text)
    if count != expected:
        raise SystemExit(f"{path.relative_to(ROOT)}: expected {expected} match(es), got {count}: {pattern}")
    if updated != text:
        path.write_text(updated, encoding="utf-8", newline="")


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--stamp", default=datetime.datetime.now(datetime.timezone.utc).strftime("%d%m"))
    args = parser.parse_args()
    stamp = args.stamp
    if not re.fullmatch(r"\d{4}", stamp):
        raise SystemExit(f"invalid stamp: {stamp!r}")

    now = datetime.datetime.now(datetime.timezone.utc)
    today_stamp = now.strftime("%d%m")
    if stamp != today_stamp:
        raise SystemExit(f"stamp {stamp} does not match current UTC DDMM {today_stamp}")

    core_path = ROOT / "core/core.go"
    core = core_path.read_text(encoding="utf-8")
    parts = []
    for field in ("x", "y", "z"):
        match = re.search(rf"(?m)^\s*Version_{field}\s+byte\s*=\s*(\d+)\s*$", core)
        if not match:
            raise SystemExit(f"core/core.go: Version_{field} not found")
        parts.append(match.group(1))
    version = f"{'.'.join(parts)}-{stamp}.x1la"

    replace_exact(core_path, r"(?m)^const versionHHMM = \d{4}$", f"const versionHHMM = {stamp}", 1)
    replace_exact(
        ROOT / "core/version_test.go",
        r'(?m)(want := fmt\.Sprintf\("%d\.%d\.%d-)\d{4}(\.x1la")',
        rf"\g<1>{stamp}\g<2>",
        1,
    )

    version_re = re.compile(r"\bv?\d+\.\d+\.\d+-\d{4}\.x1la\b")

    def replace_versions(text: str) -> tuple[str, int]:
        return version_re.subn(
            lambda match: ("v" if match.group(0).startswith("v") else "") + version,
            text,
        )

    for rel in ("README.md", "docs/fork/X1LA.md"):
        path = ROOT / rel
        text = path.read_text(encoding="utf-8")
        updated, count = replace_versions(text)
        if count == 0:
            raise SystemExit(f"{rel}: no version example found")
        if updated != text:
            path.write_text(updated, encoding="utf-8", newline="")

    skill_path = ROOT / ".claude/skills/release/SKILL.md"
    text = skill_path.read_text(encoding="utf-8")
    updated, count = replace_versions(text)
    if count == 0:
        raise SystemExit(".claude/skills/release/SKILL.md: no version example found")
    date_example = f"{now.day} {now.strftime('%b')} {now.year}"
    updated, count = re.subn(
        r"e\.g\. \d{1,2} [A-Z][a-z]{2} \d{4} gives `\d{4}`",
        f"e.g. {date_example} gives `{stamp}`",
        updated,
    )
    if count != 1:
        raise SystemExit(f".claude/skills/release/SKILL.md: date example matched {count} times")
    skill_path.write_text(updated, encoding="utf-8", newline="")

    print(version)


if __name__ == "__main__":
    main()

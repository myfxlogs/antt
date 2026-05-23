#!/usr/bin/env python3
"""Fail if layout shell sidebars use raw CJK in menu labels instead of t('...')."""
from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
TARGETS = [
    ROOT / "frontend" / "src" / "components" / "layout" / "MainLayout.tsx",
    ROOT / "frontend" / "src" / "components" / "layout" / "AdminLayout.tsx",
]

# CJK unified ideographs (common range)
_CJK = re.compile(r"[\u4e00-\u9fff]")


def check_file(path: Path) -> list[tuple[int, str]]:
    text = path.read_text(encoding="utf-8")
    bad: list[tuple[int, str]] = []
    for i, line in enumerate(text.splitlines(), 1):
        stripped = line.strip()
        if "label:" not in stripped or stripped.startswith("//"):
            continue
        if "label:" in stripped and "t(" in stripped:
            continue
        if _CJK.search(stripped):
            bad.append((i, stripped))
    return bad


def main() -> int:
    any_missing = False
    all_bad: list[tuple[str, list[tuple[int, str]]]] = []
    for target in TARGETS:
        if not target.is_file():
            print(f"missing {target}", file=sys.stderr)
            return 1
        bad = check_file(target)
        if bad:
            any_missing = True
            all_bad.append((target.relative_to(ROOT).as_posix(), bad))

    if any_missing:
        print("Layout shell: menu labels must use t('...'), not raw localized text:", file=sys.stderr)
        for rel, rows in all_bad:
            print(f"  {rel}", file=sys.stderr)
            for ln, content in rows:
                print(f"    L{ln}: {content}", file=sys.stderr)
        return 1
    print("MainLayout nav i18n check: ok")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

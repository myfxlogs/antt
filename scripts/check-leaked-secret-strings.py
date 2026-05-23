#!/usr/bin/env python3
"""
Fail CI if historically committed weak secrets reappear (专项 §4.1 / WP1.1).

Scans text-like files under the repo root, skipping common vendor/build dirs.
"""

from __future__ import annotations

import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]

SKIP_DIR_NAMES = {
    ".git",
    "backups",
    "node_modules",
    "dist",
    ".venv",
    "__pycache__",
    ".pytest_cache",
    "coverage",
    "Emulator",
    "mtproto",
    "tools/proto-gen/node_modules",
    "frontend/node_modules",
    "frontend/dist",
    "backend/bin",
    "tools/proto-gen/bin",
}

TEXT_SUFFIXES = {
    ".go",
    ".yml",
    ".yaml",
    ".md",
    ".ts",
    ".tsx",
    ".js",
    ".json",
    ".sh",
    ".sql",
    ".toml",
    ".mod",
    ".sum",
    ".example",
    ".mdc",
    "Dockerfile",
    "Makefile",
}

# Known-bad literals that must never return to the tree (replace with env / placeholders).
FORBIDDEN = (
    "HavEr7901",
    "e3c00f1701463b13be5e55bd327f72c7",
    "antrader_jwt_secret_key_production_change_this_in_production",
)


def should_skip_dir(path: Path) -> bool:
    return path.name in SKIP_DIR_NAMES


def is_probably_text(path: Path) -> bool:
    if path.name in {"Dockerfile", "Makefile", ".env.example"}:
        return True
    return path.suffix in TEXT_SUFFIXES


def main() -> int:
    hits: list[tuple[Path, str]] = []
    for p in ROOT.rglob("*"):
        if not p.is_file():
            continue
        if any(part in SKIP_DIR_NAMES for part in p.parts):
            continue
        if not is_probably_text(p):
            continue
        try:
            data = p.read_text(encoding="utf-8", errors="replace")
        except OSError:
            continue
        for bad in FORBIDDEN:
            if bad in data:
                hits.append((p, bad))

    if not hits:
        return 0

    print("Banned secret substrings found:", file=sys.stderr)
    for path, bad in sorted(hits, key=lambda x: str(x[0])):
        rel = path.relative_to(ROOT)
        print(f"  {rel}: contains {bad!r}", file=sys.stderr)
    return 1


if __name__ == "__main__":
    raise SystemExit(main())

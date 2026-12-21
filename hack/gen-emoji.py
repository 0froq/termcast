#!/usr/bin/env python3
"""Generate internal/emoji/data/emoji.json from emojibase-data (MIT).

Usage:
  python3 hack/gen-emoji.py INPUT_DIR > internal/emoji/data/emoji.json

INPUT_DIR must contain the four files downloaded from emojibase-data v18.0.0:
  en.json       <- https://unpkg.com/emojibase-data@18.0.0/en/data.json
  zh.json       <- https://unpkg.com/emojibase-data@18.0.0/zh/data.json
  github.json   <- https://unpkg.com/emojibase-data@18.0.0/en/shortcodes/github.json
  emojibase.json<- https://unpkg.com/emojibase-data@18.0.0/en/shortcodes/emojibase.json

Chinese labels and tags come from CLDR annotations distributed via emojibase.
"""
import json
import pathlib
import sys


def load(directory, name):
    path = pathlib.Path(directory) / name
    return json.loads(path.read_text(encoding="utf-8"))


def as_list(value):
    if value is None:
        return []
    if isinstance(value, str):
        return [value]
    return list(value)


def dedupe(items):
    seen = set()
    out = []
    for item in items:
        item = str(item).strip()
        if not item:
            continue
        key = item.lower()
        if key in seen:
            continue
        seen.add(key)
        out.append(item)
    return out


def main():
    if len(sys.argv) != 2:
        raise SystemExit("usage: gen-emoji.py INPUT_DIR")
    directory = sys.argv[1]
    en = {e["hexcode"]: e for e in load(directory, "en.json")}
    zh = {e["hexcode"]: e for e in load(directory, "zh.json")}
    github = load(directory, "github.json")
    emojibase = load(directory, "emojibase.json")

    entries = []
    for hexcode, e in en.items():
        emoji = e.get("emoji") or ""
        if not emoji:
            continue
        tags = []
        tags += as_list(e.get("tags"))
        z = zh.get(hexcode, {})
        tags += as_list(z.get("tags"))
        tags += as_list(github.get(hexcode))
        tags += as_list(emojibase.get(hexcode))
        entries.append({
            "e": emoji,
            "le": e.get("label", ""),
            "lz": z.get("label", ""),
            "t": dedupe(tags),
        })
    out = json.dumps(entries, ensure_ascii=False, separators=(",", ":"))
    sys.stdout.write(out)


if __name__ == "__main__":
    main()

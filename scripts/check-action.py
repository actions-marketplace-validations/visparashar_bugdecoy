#!/usr/bin/env python3
"""Checks action.yml against what GitHub Marketplace asks of a listing.

Marketplace shows these problems only on the release page, after the release
is out. See "Publishing actions in GitHub Marketplace" in GitHub's docs.
"""
import glob
import os
import re
import sys

import yaml

os.chdir(os.path.join(os.path.dirname(os.path.abspath(__file__)), ".."))
with open("action.yml", encoding="utf-8") as f:
    action = yaml.safe_load(f)
with open("docs/action.md", encoding="utf-8") as f:
    docs = f.read()

COLORS = {"white", "black", "yellow", "blue", "green", "orange", "red", "purple", "gray-dark"}
branding = action.get("branding", {})
checks = {
    "action.yml has a name": action.get("name"),
    "the description has at most 125 characters": 0 < len(action.get("description", "")) <= 125,
    "branding has an icon": re.fullmatch(r"[a-z0-9-]+", branding.get("icon", "")),
    "branding has a color GitHub knows": branding.get("color") in COLORS,
    "there is one action file at the root": len(glob.glob("action.y*ml")) == 1,
    "there is a README": os.path.exists("README.md"),
}
for kind in ("inputs", "outputs"):
    for name, about in action.get(kind, {}).items():
        checks[f"{kind[:-1]} {name} is described"] = about.get("description")
        checks[f"{kind[:-1]} {name} is in docs/action.md"] = f"`{name}`" in docs

problems = [what for what, ok in checks.items() if not ok]
for what in problems:
    print(f"not true: {what}")
if not problems:
    print(f"{action['name']}: ready for GitHub Marketplace ({len(checks)} checks)")
sys.exit(1 if problems else 0)

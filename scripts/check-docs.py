#!/usr/bin/env python3
"""Checks that links inside the docs and the site lead somewhere.

It looks at files and headings in this repository, not at other websites, so
it needs no network and never fails because someone else's site is down.
"""
import glob
import os
import re
import sys

os.chdir(os.path.join(os.path.dirname(os.path.abspath(__file__)), ".."))
REPO = "https://github.com/visparashar/bugdecoy"
problems = []


def read(path):
    with open(path, encoding="utf-8") as f:
        return f.read()


def anchors(path):
    text = re.sub(r"^```.*?^```", "", read(path), flags=re.M | re.S)
    names = set()
    for heading in re.findall(r"^#+ (.*)$", text, re.M):
        name = re.sub(r"[^\w\- ]", "", heading.lower()).strip().replace(" ", "-")
        names.add(name)
    return names


def check(source, link, path, anchor):
    if path and not os.path.exists(path):
        problems.append(f"{source}: {link}: no such file")
    elif anchor and path.endswith(".md") and anchor not in anchors(path):
        problems.append(f"{source}: {link}: no such heading")


def check_url(source, link):
    """Links to this repository on GitHub, by their path on main."""
    rest = link[len(REPO):]
    if m := re.match(r"/(?:blob|tree)/main/([^#?]+)(?:#(.*))?$", rest):
        check(source, link, m[1], m[2])
    elif m := re.match(r"#(.+)$", rest):
        check(source, link, "README.md", m[1])
    elif m := re.match(r"/issues/new\?template=(.+)$", rest):
        check(source, link, ".github/ISSUE_TEMPLATE/" + m[1], None)


for source in glob.glob("*.md") + glob.glob("docs/*.md") + glob.glob(".github/*.md"):
    text = re.sub(r"^```.*?^```", "", read(source), flags=re.M | re.S)
    for link in re.findall(r"\]\(([^)\s]+)\)", text):
        if link.startswith(REPO):
            check_url(source, link)
        elif not re.match(r"[a-z]+:", link):
            path, _, anchor = link.partition("#")
            full = os.path.normpath(os.path.join(os.path.dirname(source), path)) if path else source
            check(source, link, full, anchor)

site = read("site/index.html")
ids = set(re.findall(r'\bid="([^"]+)"', site))
for link in re.findall(r'href="([^"]+)"', site):
    if link.startswith("#") and link[1:] not in ids:
        problems.append(f"site/index.html: {link}: no such id")
    elif link.startswith(REPO):
        check_url("site/index.html", link)

print("\n".join(problems) or "All links inside the docs and the site lead somewhere.")
sys.exit(1 if problems else 0)

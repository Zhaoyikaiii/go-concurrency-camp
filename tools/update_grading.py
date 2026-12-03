"""Pin explicitly reviewed Go exercise materials from a Git commit."""

import argparse
import hashlib
from pathlib import Path
import re
import subprocess


ROOT = Path(__file__).resolve().parents[1]
MANIFEST = ROOT / "internal/camp/grading.sha256"
MATERIAL = re.compile(
    r"go\.mod|internal/check/[\w-]+\.go|"
    r"l[1-9][0-9]*-[0-9]{2,}/(?:README(?:\.zh-CN)?\.md|[\w-]+_test\.go)"
)


def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--commit", required=True, help="reviewed Git revision")
    parser.add_argument("paths", nargs="+", help="exact paths relative to practice/")
    args = parser.parse_args()
    commit = git("rev-parse", "--verify", "--end-of-options", args.commit + "^{commit}").decode().strip()
    hashes = {}
    for line in MANIFEST.read_text(encoding="utf-8").splitlines():
        digest, name = line.split("  ", 1)
        hashes[name] = digest
    for name in args.paths:
        if not MATERIAL.fullmatch(name):
            parser.error(f"unexpected exercise material: {name}")
        blob = git("show", f"{commit}:practice/{name}")
        hashes[name] = hashlib.sha256(blob.replace(b"\r\n", b"\n")).hexdigest()
    data = "".join(f"{hashes[name]}  {name}\n" for name in sorted(hashes))
    MANIFEST.write_bytes(data.encode())


if __name__ == "__main__":
    main()

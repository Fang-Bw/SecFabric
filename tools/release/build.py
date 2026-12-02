#!/usr/bin/env python3
"""Build standalone release archives; frontend must already be embedded by make web."""
import argparse
from datetime import datetime, timezone
import hashlib
from pathlib import Path
import os
import re
import subprocess
import tarfile
import tempfile

ROOT = Path(__file__).resolve().parents[2]
PLATFORMS = ("darwin/amd64", "darwin/arm64", "linux/amd64", "linux/arm64")


def include(info):
    if any(part in {"__pycache__", "node_modules", ".DS_Store"} for part in Path(info.name).parts):
        return None
    info.uid, info.gid, info.uname, info.gname = 0, 0, "root", "root"
    return info


def catalog_package_categories(root):
    categories = []
    for entry in sorted((root / "packages").iterdir()):
        if not entry.is_dir() or entry.name in {"converted", "official"}:
            continue
        if any(child.is_dir() and (child / "package.yaml").is_file() for child in entry.iterdir()):
            categories.append(f"packages/{entry.name}")
    return categories


def package(root, binary, archive):
    with tarfile.open(archive, "w:gz") as tar:
        tar.add(binary, arcname="secfabric", filter=include)
        members = [
            "LICENSE", "NOTICE", "README.md", "README.en.md", "SECURITY.md", "CHANGELOG.md",
            "docs/guides", "docs/spec", "docs/api", "docs/deployment.md", "docs/conversion-coverage.md",
            "docs/conversion/hub", "docs/conversion/builtin", "docs/images", "docs/licenses",
            "packages/catalog.json", "docs/catalog",
        ] + catalog_package_categories(root)
        for name in members:
            tar.add(root / name, arcname=name, filter=include)
        tar.add(root / "internal/app/restful/etc/secfabric.yaml", arcname="secfabric.yaml", filter=include)
        for name in ["go-inventory.json", "texts", "README.md"]:
            tar.add(root / "tools/licenses" / name, arcname=f"licenses/{name}", filter=include)
        tar.add(root / "web/package-lock.json", arcname="licenses/npm-package-lock.json", filter=include)
        tar.add(root / "third_party/zxcvbn", arcname="licenses/zxcvbn", filter=include)

    verify_archive(archive)


LOCAL_PATH = re.compile(r"/Users/|/home/[^/\s]+/")
# Reviewed vendor HTTP routes that share the /home/<segment>/ shape (Topsec
# device web API). They are protocol facts, not machine directories.
NATIVE_HTTP_ROUTES = frozenset({"/home/default/", "/home/index/", "/home/login/", "/home/restLogin/", "/home/restLogout/"})


def local_path(content):
    """Return the first machine-specific path fragment in text, if any."""
    for match in LOCAL_PATH.finditer(content):
        if match.group(0) not in NATIVE_HTTP_ROUTES:
            return match.group(0)
    return None


def verify_archive(archive):
    """Reject machine-specific paths in every UTF-8 text member, not binaries."""
    with tarfile.open(archive) as tar:
        for member in tar:
            if not member.isfile():
                continue
            payload = tar.extractfile(member).read()
            if b"\0" in payload:
                continue
            try:
                content = payload.decode("utf-8")
            except UnicodeError:
                continue
            if local_path(content):
                raise ValueError(f"release text contains a local absolute path: {member.name}")


def write_checksums(archives, destination):
    destination.write_text("".join(f"{hashlib.sha256(path.read_bytes()).hexdigest()}  {path.name}\n"
                                   for path in sorted(archives)))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--go", default=os.environ.get("GO", "go"))
    parser.add_argument("--version", default="dev")
    parser.add_argument("--commit", default="unknown")
    parser.add_argument("--build-time", default="unknown")
    parser.add_argument("--platforms", nargs="+", choices=PLATFORMS, default=PLATFORMS)
    args = parser.parse_args()
    if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._+-]*", args.version):
        parser.error("version must be a safe filename component")
    for value in [args.commit, args.build_time]:
        if not re.fullmatch(r"[A-Za-z0-9._:+-]+", value):
            parser.error("build metadata cannot contain whitespace or shell syntax")
    timestamp = args.build_time if args.build_time != "unknown" else datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    flags = "-s -w " + " ".join(f"-X github.com/JimWen/secfabric/cmd.{key}={value}"
                                for key, value in [("Version", args.version), ("Commit", args.commit), ("BuildTime", timestamp)])
    output = ROOT / "dist"
    output.mkdir(exist_ok=True)
    archives = []
    with tempfile.TemporaryDirectory(prefix="secfabric-release-") as temp:
        binary = Path(temp) / "secfabric"
        for platform in args.platforms:
            goos, goarch = platform.split("/")
            env = dict(os.environ, GOTOOLCHAIN="local", CGO_ENABLED="0", GOOS=goos, GOARCH=goarch)
            subprocess.run([args.go, "build", "-trimpath", "-ldflags", flags, "-o", str(binary), "."], cwd=ROOT, env=env, check=True)
            archive = output / f"secfabric_{args.version}_{goos}_{goarch}.tar.gz"
            package(ROOT, binary, archive)
            archives.append(archive)
            print(f"Built {archive.relative_to(ROOT)}", flush=True)
    write_checksums(archives, output / "checksums.txt")


if __name__ == "__main__":
    main()

#!/usr/bin/env python3
"""Export a clean source tree and build a self-contained Linux/amd64 package."""
import argparse
from datetime import datetime, timezone
import gzip
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import tarfile
import zipfile

VERSION = "0.11.3"
IMAGE = "reisfeld-rcon:0.11.3-suite"
SOURCE = Path(__file__).resolve().parent.parent
ROOT_FILES = {"Dockerfile", "Dockerfile.suite", "go.mod", "go.sum", "LICENSE",
              "README.md", "CHANGELOG.md", "THIRD_PARTY_NOTICES.md", "package.json", ".gitignore", ".dockerignore", "install.sh"}
DIRECTORIES = {"api", "cmd", "config", "rcon", "internal", "seeding", "session", "maps", "frontend", "deploy", "docs", ".github"}
SUFFIXES = {".go", ".json", ".js", ".mjs", ".css", ".html", ".svg", ".png", ".jpg", ".ico", ".py", ".yaml", ".yml", ".md", ".example"}


def public_file(relative):
    if any(part in {".git", "__pycache__", "data", "runtime", "backups", "node_modules"} for part in relative.parts):
        return False
    if relative.as_posix() == "config/chat-config.json":
        return False
    if len(relative.parts) == 1:
        return relative.name in ROOT_FILES
    if relative.parts[0] not in DIRECTORIES or relative.suffix not in SUFFIXES:
        return False
    # Only generic shipped defaults belong in a public package, never operator configs.
    if relative.suffix == ".json" and relative.parts[0] in {"config", "deploy"}:
        return relative.parts[:2] == ("deploy", "defaults")
    if relative.name in {"settings.json", "compose.json"}:
        return False
    return True


def export_source(destination):
    destination.mkdir(parents=True, exist_ok=False)
    included = []
    for path in sorted(SOURCE.rglob("*")):
        relative = path.relative_to(SOURCE)
        if not path.is_file() or path.is_symlink() or not public_file(relative):
            continue
        target = destination / relative
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(path, target)
        included.append(relative.as_posix())
    # The legacy monitor's default config is the same safe config shipped by the suite.
    shutil.copyfile(SOURCE / "deploy/defaults/seeding.json", destination / "seeding-config.json")
    included.append("seeding-config.json")
    return included


def digest(path):
    value = hashlib.sha256()
    with path.open("rb") as stream:
        for block in iter(lambda: stream.read(1024 * 1024), b""):
            value.update(block)
    return value.hexdigest()


def build(output, skip_build=False, commit="unknown", build_date=None):
    build_date = build_date or datetime.now(timezone.utc).isoformat()
    output.mkdir(parents=True, exist_ok=True)
    source = output / f"reisfeld-suite-{VERSION}-source"
    included = export_source(source)
    subprocess.run(["node", "--test", *map(str, sorted((source / "frontend/tests").glob("*.test.mjs")))], cwd=source, check=True)
    if not skip_build:
        subprocess.run(["docker", "build", "--platform", "linux/amd64", "--target", "runtime", "--build-arg", f"GIT_COMMIT={commit}", "--build-arg", f"BUILD_DATE={build_date}", "-f", "Dockerfile.suite", "-t", IMAGE, "."], cwd=source, check=True)
    bundle = output / f"reisfeld-suite-{VERSION}-linux-amd64"
    bundle.mkdir(exist_ok=False)
    image = bundle / "reisfeld-suite-image.tar.gz"
    # Stream docker save through gzip: no uncompressed image archive is needed.
    with image.open("wb") as stream, gzip.GzipFile(fileobj=stream, mode="wb", mtime=0) as compressed:
        process = subprocess.Popen(["docker", "save", IMAGE], stdout=subprocess.PIPE)
        try:
            shutil.copyfileobj(process.stdout, compressed, 1024 * 1024)
        finally:
            process.stdout.close()
        if process.wait() != 0:
            raise RuntimeError("docker save failed")
    (bundle / "image.sha256").write_text(digest(image) + "  reisfeld-suite-image.tar.gz\n", encoding="utf-8")
    for relative in ("install.sh", "README.md", "LICENSE", "THIRD_PARTY_NOTICES.md", "CHANGELOG.md", "deploy/install.py", "deploy/migrate.py",
                     "deploy/Caddyfile.example", "docs/INSTALL.de.md", "docs/INSTALL.en.md", "docs/VOTE4MAP.md"):
        destination = bundle / relative
        destination.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(source / relative, destination)
    manifest = {"version": VERSION, "image": IMAGE, "platform": "linux/amd64", "commit": commit, "buildDate": build_date,
                "defaults": {"bind": "127.0.0.1", "gameWrites": "dry-run", "vipRewards": False, "vipExpiry": False},
                "imageSha256": digest(image), "sourceFiles": included}
    (bundle / "release.json").write_text(json.dumps(manifest, indent=2) + "\n", encoding="utf-8")
    checksums = [f"{digest(path)}  {path.relative_to(bundle).as_posix()}" for path in sorted(bundle.rglob("*")) if path.is_file()]
    (bundle / "SHA256SUMS").write_text("\n".join(checksums) + "\n", encoding="utf-8")
    package = output / (bundle.name + ".tar.gz")
    with tarfile.open(package, "w:gz") as archive:
        archive.add(bundle, arcname=bundle.name)
    source_zip = output / (source.name + ".zip")
    with zipfile.ZipFile(source_zip, "w", compression=zipfile.ZIP_DEFLATED) as archive:
        for path in sorted(source.rglob("*")):
            if path.is_file():
                archive.write(path, (Path(source.name) / path.relative_to(source)).as_posix())
    (output / "SHA256SUMS").write_text("\n".join(f"{digest(path)}  {path.name}" for path in (package, source_zip)) + "\n", encoding="utf-8")
    print("Complete installer:", package)
    print("Clean source:", source_zip)
    return package, source_zip


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, default=SOURCE.parent / "dist")
    parser.add_argument("--skip-build", action="store_true", help="Use an already built image (local packaging only)")
    parser.add_argument("--commit", default="unknown", help="Source commit recorded in the image and release manifest")
    parser.add_argument("--build-date", help="UTC build timestamp (defaults to current time)")
    arguments = parser.parse_args()
    build(arguments.output.resolve(), arguments.skip_build, arguments.commit, arguments.build_date)

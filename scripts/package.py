#!/usr/bin/env python3
"""Create JSONUI candidate archives; never publish or create a Git tag."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import platform
import re
import shutil
import subprocess
import tarfile
import tempfile
import zipfile

ROOT = Path(__file__).resolve().parents[1]
TARGETS = (
    ("linux", "amd64"),
    ("linux", "arm64"),
    ("darwin", "amd64"),
    ("darwin", "arm64"),
    ("windows", "amd64"),
)
DOCS = ("README.md", "LICENSE.txt", "CHANGELOG.md", "test.json", "test.jsonl")


def go_output(*args):
    return subprocess.check_output(["go", *args], cwd=ROOT, text=True)


def dependency_notices(destination):
    """Include the licence files from the actual Go toolchain and modules."""
    destination.mkdir()
    goroot = Path(go_output("env", "GOROOT").strip())
    shutil.copyfile(goroot / "LICENSE", destination / "Go-LICENSE.txt")
    if (goroot / "PATENTS").is_file():
        shutil.copyfile(goroot / "PATENTS", destination / "Go-PATENTS.txt")
    output = go_output("list", "-m", "-json", "all")
    decoder = json.JSONDecoder()
    remaining = output.lstrip()
    while remaining:
        module, offset = decoder.raw_decode(remaining)
        remaining = remaining[offset:].lstrip()
        if module.get("Main"):
            continue
        directory = Path(module["Dir"])
        identifier = module["Path"].replace("/", "_")
        version = module.get("Version", "unknown")
        notices = sorted(
            p for p in directory.iterdir()
            if p.is_file() and p.name.lower().startswith(
                ("license", "licence", "copying", "notice", "patents")
            )
        )
        if not notices:
            raise RuntimeError(f"No licence notices found for {module['Path']}")
        for notice in notices:
            name = f"{identifier}-{version}-{notice.name}"
            shutil.copyfile(notice, destination / name)


def create_archive(stage, output, name, windows):
    files = sorted(p for p in stage.rglob("*") if p.is_file())
    if windows:
        archive = output / f"{name}.zip"
        with zipfile.ZipFile(archive, "w", zipfile.ZIP_DEFLATED) as zf:
            for path in files:
                zf.write(path, f"{name}/{path.relative_to(stage).as_posix()}")
        with zipfile.ZipFile(archive) as zf:
            if zf.testzip() is not None:
                raise RuntimeError(f"Invalid ZIP: {archive}")
    else:
        archive = output / f"{name}.tar.gz"
        with tarfile.open(archive, "w:gz") as tf:
            for path in files:
                tf.add(path, arcname=f"{name}/{path.relative_to(stage).as_posix()}")
        with tarfile.open(archive, "r:gz") as tf:
            if len(tf.getmembers()) != len(files):
                raise RuntimeError(f"Invalid tar archive: {archive}")
    return archive


def native_linux_smoke_test(binary, version):
    actual = subprocess.check_output(
        [str(binary), "-version"], text=True
    ).strip()
    if actual != f"jsonui {version}":
        raise RuntimeError(f"Unexpected version output: {actual}")
    help_result = subprocess.run(
        [str(binary), "-help"], capture_output=True, text=True, check=True
    )
    if "Usage: jsonui" not in help_result.stdout + help_result.stderr:
        raise RuntimeError("Packaged binary did not print help")
    # Check invalid input fails before terminal initialization.
    bad = subprocess.run(
        [str(binary)], input="{", capture_output=True, text=True
    )
    if bad.returncode == 0 or "invalid JSON" not in bad.stderr:
        raise RuntimeError("Packaged binary accepted malformed JSON")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--version", required=True)
    parser.add_argument("--output", type=Path, default=ROOT / "dist")
    args = parser.parse_args()
    if not re.fullmatch(r"v[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z.-]+)?", args.version):
        parser.error("version must be a v-prefixed semantic version")
    output = args.output.resolve()
    output.mkdir(parents=True, exist_ok=True)
    if any(output.iterdir()):
        parser.error(f"output directory must be empty: {output}")

    subprocess.run(["go", "mod", "download"], cwd=ROOT, check=True)
    archives = []
    with tempfile.TemporaryDirectory(prefix="jsonui-package-") as temp:
        workspace = Path(temp)
        notices = workspace / "notices"
        dependency_notices(notices)
        for os_name, arch in TARGETS:
            name = f"jsonui-{args.version}-{os_name}-{arch}"
            stage = workspace / name
            stage.mkdir()
            binary = stage / ("jsonui.exe" if os_name == "windows" else "jsonui")
            env = {**os.environ, "GOOS": os_name, "GOARCH": arch, "CGO_ENABLED": "0"}
            subprocess.run(
                ["go", "build", "-trimpath", "-ldflags", f"-X main.version={args.version}",
                 "-o", str(binary), "."],
                cwd=ROOT, env=env, check=True,
            )
            if binary.stat().st_size == 0:
                raise RuntimeError(f"Empty binary: {binary}")
            if os_name != "windows":
                binary.chmod(0o755)
            if os_name == "linux" and arch == "amd64" and platform.system() == "Linux" and platform.machine() in ("x86_64", "AMD64"):
                native_linux_smoke_test(binary, args.version)
            for doc in DOCS:
                shutil.copyfile(ROOT / doc, stage / doc)
            shutil.copytree(notices, stage / "third-party-notices")
            archive = create_archive(stage, output, name, os_name == "windows")
            archives.append(archive)
            print(f"Created {archive.name}", flush=True)
    sums = []
    for archive in sorted(archives):
        with archive.open("rb") as handle:
            digest = hashlib.file_digest(handle, "sha256").hexdigest()
        sums.append(f"{digest}  {archive.name}\n")
    (output / "SHA256SUMS").write_text("".join(sums), encoding="ascii")
    print(f"Created {len(archives)} archives and SHA256SUMS", flush=True)


if __name__ == "__main__":
    main()

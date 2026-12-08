"""Build reproducible archives from a verified public Go module in a clean directory."""
import argparse
import gzip
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import tarfile
import tempfile

MODULE = "github.com/bishoku/vmcp-tools/cli/v2"


def archive(target, files):
    with target.open("wb") as raw, gzip.GzipFile(filename="", fileobj=raw, mode="wb", mtime=0) as gz:
        with tarfile.open(fileobj=gz, mode="w", format=tarfile.USTAR_FORMAT) as tar:
            for name, path in files.items():
                entry = tarfile.TarInfo(name)
                entry.size = path.stat().st_size
                entry.mode = 0o755 if name == "vmcp-tools" else 0o644
                with path.open("rb") as data:
                    tar.addfile(entry, data)


def build(tag, sha, output):
    if not re.fullmatch(r"v2\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)", tag) or not re.fullmatch("[0-9a-f]{40}", sha):
        raise ValueError("expected a stable v2 tag and full commit")
    output = output.resolve()
    output.mkdir()
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        env = dict(os.environ, GOWORK="off", CGO_ENABLED="0", GOSUMDB="sum.golang.org",
                   GONOSUMDB="none", GOPROXY="https://proxy.golang.org,direct")

        def go(*args, **extra):
            return subprocess.check_output(["go", *args], cwd=root, env={**env, **extra}, text=True)

        go("mod", "init", "example.org/release")
        go("mod", "edit", "-require=" + MODULE + "@" + tag)
        meta = json.loads(go("mod", "download", "-json", MODULE + "@" + tag))
        if meta["Version"] != tag or meta["Origin"]["Hash"] != sha or not meta["Sum"]:
            raise ValueError("public module does not match the verified release commit")
        source = Path(meta["Dir"])
        binary = root / "vmcp-tools"
        revision = root / "REVISION"
        revision.write_text(sha + "\n")
        for system in ("darwin", "linux"):
            for arch in ("amd64", "arm64"):
                go("build", "-mod=mod", "-trimpath", "-o", str(binary), MODULE + "/cmd/vmcp-tools",
                   GOOS=system, GOARCH=arch)
                info = go("version", "-m", str(binary))
                if f"mod\t{MODULE}\t{tag}\t{meta['Sum']}" not in info:
                    raise ValueError("binary has unexpected CLI identity")
                if system == "linux" and arch == "amd64" and os.uname().sysname == "Linux" and os.uname().machine == "x86_64":
                    if subprocess.check_output([binary, "version"], text=True).strip() != f"vmcp-tools {tag} (default SDK v1.0.0, plugin ABI c1)":
                        raise ValueError("unexpected CLI version")
                archive(output / f"vmcp-tools_{tag}_{system}_{arch}.tar.gz", {
                    "vmcp-tools": binary, "LICENSE": source / "LICENSE", "NOTICE": source / "NOTICE",
                    "REVISION": revision, "RELEASE.md": source / "release-notes" / (tag + ".md"),
                })
        go("mod", "verify")
    sums = "".join(f"{hashlib.sha256(p.read_bytes()).hexdigest()}  {p.name}\n"
                   for p in sorted(output.glob("*.tar.gz")))
    (output / "SHA256SUMS").write_text(sums)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("tag")
    parser.add_argument("sha")
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    build(args.tag, args.sha, args.output)

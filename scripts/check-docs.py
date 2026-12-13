"""Check local documentation links and examples without contacting a catalog."""
import argparse
import json
import os
from pathlib import Path
import re
import shlex
import subprocess
import tempfile
from urllib.parse import unquote, urlsplit

ROOT = Path(__file__).resolve().parents[1]
DOCS = ROOT / "docs"
SCAFFOLD = ROOT / "cli/internal/app/scaffold"
FENCE = re.compile(r"^```([\w-]*)\n(.*?)^```[ \t]*$", re.M | re.S)


def check_links():
    files = [ROOT / name for name in (
        "README.md", "RELEASING.md", "cli/MANAGEMENT.md", "cli/MIGRATION.md"
    )]
    files.extend(DOCS.rglob("*.md"))
    files.extend(SCAFFOLD.rglob("*.md"))
    anchors = {}
    links = []
    for page in files:
        source = page.read_text(encoding="utf-8")
        for lang, body in FENCE.findall(source):
            if lang == "json":
                json.loads(body)
        prose = FENCE.sub("", source)
        # Local heading fragments in these guides use GitHub's simple ASCII slugs.
        anchors[page] = {
            re.sub(r"[^\w -]", "", h.lower()).strip().replace(" ", "-")
            for h in re.findall(r"^#+ (.+)$", prose, re.M)
        }
        for href in re.findall(r"\[[^\]\n]+\]\(([^)\n]+)\)", prose):
            url = urlsplit(href)
            if not url.scheme and not url.netloc:
                target = (page.parent / unquote(url.path)).resolve() if url.path else page
                links.append((page, target, unquote(url.fragment), href))
    broken = []
    for source, target, anchor, href in links:
        if not target.is_file() or (anchor and anchor not in anchors.get(target, set())):
            broken.append(f"{source.relative_to(ROOT)} -> {href}")
    if broken:
        raise SystemExit("Broken links\n" + "\n".join(broken))
    print(f"Checked {len(links)} local links across {len(files)} pages")


def examples(binary):
    env = dict(os.environ, GOWORK="off")
    env.pop("VMCP_MANAGEMENT_TOKEN", None)
    with tempfile.TemporaryDirectory() as tmp:
        cwd = Path(tmp)
        env["VMCP_CONFIG"] = str(cwd / "config.json")
        for guide in ("getting-started", "guides/your-first-plugin"):
            cwd = Path(tmp)
            destinations = iter(["handler.go", "handler_test.go"])
            source = (DOCS / (guide + ".md")).read_text(encoding="utf-8")
            for lang, body in FENCE.findall(source):
                tool = cwd / "internal/tools/lookup"
                if lang == "sh":
                    for line in body.splitlines():
                        args = shlex.split(line)
                        if not args:
                            continue
                        if args[0] == "cd" and args[1:] in (["quick"], ["customers"]):
                            cwd = cwd / args[1]
                            continue
                        if args[0] == "vmcp-tools":
                            args[0] = binary
                        elif args[0] != "gofmt":
                            raise ValueError(f"Unexpected example command {line}")
                        subprocess.run(args, cwd=cwd, env=env, check=True)
                elif lang == "yaml":
                    (cwd / "vmcp.yaml").write_text(body, encoding="utf-8")
                elif lang == "go":
                    (tool / next(destinations)).write_text(body, encoding="utf-8")
                elif lang == "json":
                    (tool / "testdata/success.json").write_text(body, encoding="utf-8")
            if not (cwd / "dist/plugin.vmcp").is_file():
                raise SystemExit(f"{guide} did not build a plugin")

        report = subprocess.check_output(
            [binary, "composite-rest", "mock", "--list", "-o", "json"], cwd=cwd, env=env)
        formats = (DOCS / "agents/structured-output.md").read_text(encoding="utf-8")
        expected = next(json.loads(body) for lang, body in FENCE.findall(formats) if lang == "json")
        if json.loads(report) != expected:
            raise SystemExit("mock --list output differs from the documented example")

        failure = (DOCS / "guides/handling-errors.md").read_text(encoding="utf-8")
        test = cwd / "internal/tools/lookup/handler_test.go"
        code = test.read_text(encoding="utf-8").replace('import (', 'import (\n    "errors"', 1)
        test.write_text(code + "\n" + dict(FENCE.findall(failure))["go"], encoding="utf-8")
        subprocess.run([binary, "composite-rest", "test", "--tool", "lookup"],
                       cwd=cwd, env=env, check=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--cli", type=Path, help="also run tutorials with this CLI binary")
    args = parser.parse_args()
    check_links()
    if args.cli:
        examples(args.cli.resolve())

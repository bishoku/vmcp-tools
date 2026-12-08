import importlib.util
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("package_cli", HERE / "package-cli.py")
package = importlib.util.module_from_spec(spec)
spec.loader.exec_module(package)


class ReleaseTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.dist = self.root / "dist"
        self.remote = self.root / "remote"
        self.dist.mkdir()
        self.remote.mkdir()
        for system in ("darwin", "linux"):
            for arch in ("amd64", "arm64"):
                (self.dist / f"vmcp-tools_v2.0.0_{system}_{arch}.tar.gz").write_text(system + arch)
        sums = subprocess.check_output(["sha256sum", *sorted(p.name for p in self.dist.iterdir())], cwd=self.dist)
        (self.dist / "SHA256SUMS").write_bytes(sums)
        (self.dist / "SHA256SUMS.sigstore.json").write_text("valid")
        self.tool("gh", """
case "$1 $2" in
  api*) echo "${REMOTE_SHA:-$EXPECTED_SHA}" ;;
  'release view') ls remote ;;
  'release upload') test ! -e "remote/${4#dist/}"; cp "$4" remote ;;
  'release download') cp "remote/$5" "$7/" ;;
  *) exit 1 ;;
esac
""")
        self.tool("cosign", """
test "$1" = verify-blob
test "$4" = --certificate-identity
test "$5" = https://github.com/bishoku/vmcp-tools/.github/workflows/release.yml@refs/heads/main
test "$6" = --certificate-oidc-issuer
test "$7" = https://token.actions.githubusercontent.com
test "$(cat "$3")" = valid
""")

    def tool(self, name, body):
        path = self.root / name
        path.write_text("#!/bin/bash\nset -eu\n" + body)
        path.chmod(0o755)

    def publish(self, **changes):
        env = dict(os.environ, PATH=str(self.root) + os.pathsep + os.environ["PATH"],
                   EXPECTED_SHA="a" * 40, TAG="cli/v2.0.0", GH_REPO="bishoku/vmcp-tools")
        env.update(changes)
        return subprocess.run(["bash", HERE / "publish-cli.sh"], cwd=self.root, env=env,
                              capture_output=True, text=True)

    def test_resume_and_repeat(self):
        shutil.copy(next(self.dist.glob("*.tar.gz")), self.remote)
        for _ in range(2):
            result = self.publish()
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(len(list(self.remote.iterdir())), 6)

    def test_conflicting_archive(self):
        path = self.remote / "vmcp-tools_v2.0.0_darwin_amd64.tar.gz"
        path.write_text("different")
        self.assertNotEqual(self.publish().returncode, 0)
        self.assertEqual(path.read_text(), "different")

    def test_moved_tag(self):
        self.assertNotEqual(self.publish(REMOTE_SHA="b" * 40).returncode, 0)
        self.assertFalse(list(self.remote.iterdir()))

    def test_invalid_local_signature(self):
        (self.dist / "SHA256SUMS.sigstore.json").write_text("invalid")
        self.assertNotEqual(self.publish().returncode, 0)
        self.assertFalse(list(self.remote.iterdir()))

    def test_invalid_existing_signature(self):
        (self.remote / "SHA256SUMS.sigstore.json").write_text("invalid")
        self.assertNotEqual(self.publish().returncode, 0)

    def test_modified_binary(self):
        next(self.dist.glob("*.tar.gz")).write_text("modified")
        self.assertNotEqual(self.publish().returncode, 0)
        self.assertFalse(list(self.remote.iterdir()))

    def test_archive_ignores_host_time_and_permissions(self):
        binary = self.root / "binary"
        binary.write_bytes(b"test")
        package.archive(self.root / "a", {"vmcp-tools": binary})
        binary.chmod(0o700)
        os.utime(binary, (123, 123))
        package.archive(self.root / "b", {"vmcp-tools": binary})
        self.assertEqual((self.root / "a").read_bytes(), (self.root / "b").read_bytes())

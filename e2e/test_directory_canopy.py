"""Smoke tests through the built GitHub CLI extension."""

import os
import subprocess
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


class DirectoryCanopyTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        build = tempfile.TemporaryDirectory()
        cls.addClassCleanup(build.cleanup)
        suffix = ".exe" if os.name == "nt" else ""
        cls.binary = Path(build.name) / f"gh-directory-canopy{suffix}"
        env = os.environ.copy()
        env.setdefault("GOCACHE", str(ROOT / ".gocache"))
        subprocess.run(
            ["go", "build", "-o", cls.binary, "./cmd/gh-directory-canopy"],
            cwd=ROOT,
            env=env,
            check=True,
            timeout=120,
        )

    def invoke(self, *args):
        return subprocess.run(
            [self.binary, *args],
            check=False,
            capture_output=True,
            text=True,
            timeout=10,
        )

    def test_help(self):
        result = self.invoke("--help")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("Usage: gh directory-canopy", result.stdout)
        self.assertEqual(result.stderr, "")

    def test_unknown_command(self):
        result = self.invoke("unknown")
        self.assertEqual(result.returncode, 2)
        self.assertEqual(result.stdout, "")
        self.assertIn("Unexpected argument", result.stderr)

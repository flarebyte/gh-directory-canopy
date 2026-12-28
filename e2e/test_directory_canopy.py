"""Smoke tests through the built GitHub CLI extension."""

import csv
import json
import os
import subprocess
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
EXAMPLES = ROOT / "doc" / "design-meta" / "examples"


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

    def invoke(self, *args, cwd=None):
        return subprocess.run(
            [self.binary, *args],
            check=False,
            capture_output=True,
            cwd=cwd,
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

    def test_filter_matches_design_example_from_nested_directory(self):
        with tempfile.TemporaryDirectory() as temp:
            checkout = Path(temp)
            subprocess.run(["git", "init", "-q", str(checkout)], check=True, timeout=10)
            project = checkout / "project"
            project.mkdir()
            config_name = ".gh-directory-canopy.cue"
            (project / config_name).write_bytes((EXAMPLES / config_name).read_bytes())
            (checkout / "Makefile").touch()
            (project / ".gitignore").write_text("ignored/\n", encoding="utf-8")
            ignored = project / "ignored"
            ignored.mkdir()
            (ignored / "Makefile").touch()

            expected = {"api-source": [], "build-files": []}
            with (EXAMPLES / "matching-example.csv").open(encoding="utf-8") as fixture:
                for row in csv.DictReader(fixture):
                    path = project / row["path"]
                    path.parent.mkdir(parents=True, exist_ok=True)
                    path.touch()
                    if row["matching_rules"]:
                        expected[row["matching_rules"]].append(row["path"])

            nested = project / "src" / "modules"
            result = self.invoke("filter", "api-source", cwd=nested)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(result.stdout.splitlines(), sorted(expected["api-source"]))

            result = self.invoke("filter", "--all", "--format=json", cwd=nested)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(
                json.loads(result.stdout),
                [
                    {"rule": rule, "files": sorted(files)}
                    for rule, files in expected.items()
                ],
            )
            result = self.invoke("filter", "--all", "--count", cwd=nested)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(
                result.stdout.splitlines(),
                [f"{rule}\t{len(files)}" for rule, files in expected.items()],
            )

    def test_describe_reads_configuration_without_git_or_script_files(self):
        with tempfile.TemporaryDirectory() as temp:
            project = Path(temp)
            config_name = ".gh-directory-canopy.cue"
            config = (EXAMPLES / config_name).read_text(encoding="utf-8")
            (project / config_name).write_text(
                config.replace('format:     "text"', 'format:     "json"'),
                encoding="utf-8",
            )
            result = self.invoke("describe", "--all", cwd=project)
            self.assertEqual(result.returncode, 0, result.stderr)
            metadata = json.loads(result.stdout)
            self.assertEqual(
                [rule["name"] for rule in metadata], ["api-source", "build-files"]
            )
            self.assertEqual(
                metadata[0]["purpose"], "Keep request handling easy to locate."
            )
            self.assertEqual(
                set(metadata[0]),
                {
                    "name",
                    "description",
                    "purpose",
                    "architecture_notes",
                    "responsibilities",
                },
            )

            result = self.invoke("filter", "api-source", "--count", cwd=project)
            self.assertEqual(result.returncode, 2)
            self.assertEqual(result.stdout, "")
            self.assertIn("--count requires --all", result.stderr)

            (project / config_name).write_text(
                config + "\nunexpectedField: true\n", encoding="utf-8"
            )
            result = self.invoke("describe", "api-source", cwd=project)
            self.assertEqual(result.returncode, 2)
            self.assertEqual(result.stdout, "")
            self.assertIn("unexpectedField", result.stderr)

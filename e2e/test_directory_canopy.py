"""Smoke tests through the built GitHub CLI extension."""

import csv
import json
import os
import shutil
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

    def invoke(self, *args, cwd=None, env=None):
        return subprocess.run(
            [self.binary, *args],
            check=False,
            capture_output=True,
            cwd=cwd,
            env=env,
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

    def test_script_help_and_validate_version_mismatch_without_file_discovery(self):
        with tempfile.TemporaryDirectory() as temp:
            project = Path(temp)
            values = {"path": "Makefile"}
            script = {
                "name": "required-path",
                "path": "script/check_required_path.py",
                "version": 1,
            }
            self.write_rule(project, "build-files", values, [script])
            shutil.copytree(EXAMPLES / "script", project / "script")

            result = self.invoke(
                "script-help",
                "build-files",
                "required-path",
                "--format",
                "json",
                cwd=project,
            )
            self.assertEqual(result.returncode, 0, result.stderr)
            help_result = json.loads(result.stdout)
            self.assertEqual(help_result["version"], 2)
            self.assertEqual(help_result["fields"][0]["name"], "requiredPath")

            result = self.invoke("validate", "--all", "--format", "json", cwd=project)
            self.assertEqual(result.returncode, 2, result.stderr)
            report = json.loads(result.stdout)
            self.assertEqual(
                (report["invalid"], report["tests"], report["errors"]), (1, 0, 0)
            )
            issue = report["rules"][0]["scripts"][0]["issues"][0]
            self.assertEqual(issue["code"], "version_mismatch")
            self.assertIn("values.requiredPath", issue["migration"]["instructions"])

    @unittest.skipUnless(shutil.which("bun"), "Bun is required for mixed-runtime E2E")
    def test_runs_python_and_bun_with_ordered_checks_and_color(self):
        with tempfile.TemporaryDirectory() as temp:
            project = Path(temp)
            subprocess.run(["git", "init", "-q", temp], check=True, timeout=10)
            config = (EXAMPLES / ".gh-directory-canopy.cue").read_bytes()
            (project / ".gh-directory-canopy.cue").write_bytes(config)
            shutil.copytree(EXAMPLES / "script", project / "script")
            for path in ("Makefile", "lib/api/view.tsx", "src/modules/api/user.ts"):
                fixture = project / path
                fixture.parent.mkdir(parents=True, exist_ok=True)
                fixture.touch()

            result = self.invoke("run", "--all", "--format", "json", cwd=project)
            self.assertEqual(result.returncode, 0, result.stderr)
            report = json.loads(result.stdout)
            self.assertEqual((report["tests"], report["failed"]), (4, 0))
            self.assertEqual(
                [r["name"] for r in report["rules"]], ["api-source", "build-files"]
            )
            self.assertEqual(
                [s["name"] for s in report["rules"][0]["scripts"]],
                ["required-path", "api-filenames"],
            )

            result = self.invoke("validate", "--all", "--format", "json", cwd=project)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(json.loads(result.stdout)["tests"], 0)

            # Use a different basename so this works on case-insensitive disks.
            (project / "src/modules/api/UserDetails.ts").touch()
            config = config.replace(b'"summary"', b'"per_test"').replace(
                b'"auto"', b"true"
            )
            (project / ".gh-directory-canopy.cue").write_bytes(config)
            env = os.environ.copy()
            env.pop("NO_COLOR", None)
            result = self.invoke("run", "--all", cwd=project, env=env)
            self.assertEqual(result.returncode, 1, result.stderr)
            self.assertIn(
                "\x1b[32m✓\x1b[0m build-files / required-path / required-path",
                result.stdout,
            )
            self.assertIn("\x1b[31m✗\x1b[0m api-source / api-filenames", result.stdout)
            self.assertIn("at src/modules/api/UserDetails.ts", result.stdout)

            result = self.invoke(
                "run", "--all", cwd=project, env=dict(env, NO_COLOR="1")
            )
            self.assertEqual(result.returncode, 1, result.stderr)
            self.assertNotIn("\x1b", result.stdout)
            self.assertIn("✗ api-source / api-filenames", result.stdout)

    def test_timeout_and_invalid_report_do_not_block_later_scripts(self):
        with tempfile.TemporaryDirectory() as temp:
            project = Path(temp)
            subprocess.run(["git", "init", "-q", temp], check=True, timeout=10)
            scripts = [
                {"name": "slow", "path": "slow.py", "version": 1, "timeoutSeconds": 1},
                {"name": "invalid-report", "path": "bad.py", "version": 1},
                {"name": "report", "path": "good.py", "version": 1},
            ]
            self.write_rule(project, "checks", {}, scripts)
            (project / "slow.py").write_text(
                "import time\ntime.sleep(60)\n", encoding="utf-8"
            )
            (project / "bad.py").write_text(
                'print(\'{"command":"run","version":1,"status":"completed","checks":[],"reports":["../outside"]}\')\n',
                encoding="utf-8",
            )
            (project / "good.py").write_text(
                "from pathlib import Path\n"
                'Path("report.txt").write_text("details", encoding="utf-8")\n'
                'print(\'{"command":"run","version":1,"status":"completed","checks":[],"reports":["report.txt"]}\')\n',
                encoding="utf-8",
            )
            result = self.invoke("run", "--all", "--format", "json", cwd=project)
            self.assertEqual(result.returncode, 1, result.stderr)
            report = json.loads(result.stdout)
            self.assertEqual(report["errors"], 2)
            outcomes = report["rules"][0]["scripts"]
            self.assertIn("timed out after 1s", outcomes[0]["error"])
            self.assertIn("invalid report path", outcomes[1]["error"])
            self.assertEqual(outcomes[2]["reports"], ["report.txt"])
            self.assertEqual(
                (project / "report.txt").read_text(encoding="utf-8"), "details"
            )

    def write_rule(self, project, name, values, scripts):
        config = {
            "rules": [
                {
                    "name": name,
                    "description": "Fixture",
                    "purpose": "Exercise the script runner",
                    "architecture_notes": "",
                    "responsibilities": [],
                    "values": values,
                    "scripts": scripts,
                }
            ]
        }
        (project / ".gh-directory-canopy.cue").write_text(
            json.dumps(config), encoding="utf-8"
        )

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

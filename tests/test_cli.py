import json
import subprocess
import sys
import unittest
from pathlib import Path

from seu_cli import __version__


ROOT = Path(__file__).resolve().parents[1]


class CliTests(unittest.TestCase):
    def invoke(self, *args):
        return subprocess.run(
            [sys.executable, "-m", "seu_cli.cli", *args],
            cwd=ROOT,
            capture_output=True,
            text=True,
            timeout=10,
        )

    def read_json(self, *args, code=0):
        result = self.invoke(*args)
        self.assertEqual(result.returncode, code, result.stderr)
        self.assertEqual(result.stderr, "")
        return json.loads(result.stdout)

    def test_version_and_spending_defaults(self):
        version = self.invoke("--version")
        self.assertEqual(version.returncode, 0)
        self.assertEqual(version.stdout.strip(), f"seu-cli {__version__}")

        description = self.read_json("schema", "spending")
        self.assertEqual(description["authentication"], "browser_session")
        self.assertEqual(description["effect"], "read")
        parameters = {parameter["name"]: parameter for parameter in description["parameters"]}
        self.assertEqual(set(parameters), {"days", "space", "resume"})
        self.assertEqual(parameters["days"]["type"], "integer")
        self.assertEqual(parameters["days"]["default"], 7)
        self.assertEqual(parameters["resume"]["type"], "boolean")
        self.assertFalse(parameters["resume"]["default"])

    def test_discovery_and_nested_repair(self):
        commands = self.read_json("schema")["commands"]
        self.assertIn(["balance"], [command["command"] for command in commands])
        command_path = self.read_json("schema", "schema")["parameters"][0]
        self.assertFalse(command_path["required"])
        self.assertEqual(command_path["default"], [])
        repair = self.read_json("schema", "repair")["commands"]
        self.assertEqual({command["command"][-1] for command in repair}, {"schema", "draft", "prepare", "open"})

        prepare = self.read_json("schema", "repair", "prepare")
        self.assertEqual(prepare["effect"], "prepare_draft")
        self.assertIn("repair prepare", prepare["usage"])
        fields = {parameter["name"]: parameter["required"] for parameter in prepare["parameters"]}
        self.assertTrue(fields["category"])
        self.assertFalse(fields["space"])
        self.assertIn("photo", self.read_json("repair", "schema")["required_fields"])

    def test_error_channels_and_exit_codes(self):
        result = self.invoke("spending", "--days", "invalid")
        self.assertEqual(result.returncode, 2)
        self.assertEqual(result.stdout, "")
        self.assertIn("--days", result.stderr)

        missing = self.read_json("schema", "repair", "unknown", code=1)
        self.assertEqual(missing["state"], "command_not_found")


if __name__ == "__main__":
    unittest.main()

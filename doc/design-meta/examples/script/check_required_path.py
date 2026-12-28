"""Check that the rule's configured path appears in its selected files."""

import json
import sys

VERSION = 2


def validate(version, values):
    if version != VERSION:
        issue = {
            "field": "/version",
            "code": "version_mismatch",
            "message": f"Configured version {version} does not match script version {VERSION}.",
        }
        if version == 1:
            issue["migration"] = {
                "fromVersion": 1,
                "toVersion": VERSION,
                "instructions": "Rename values.path to values.requiredPath and set the script entry version to 2.",
            }
        return [issue]

    issue = {"field": "/values/requiredPath"}
    if "requiredPath" not in values:
        return [dict(issue, code="required", message="Set requiredPath.")]
    path = values["requiredPath"]
    if not isinstance(path, str):
        return [dict(issue, code="invalid_type", message="Expected a string for requiredPath.")]
    if "\\" in path or any(part in ("", ".", "..") for part in path.split("/")):
        return [dict(issue, code="invalid_value", message="Expected a normalized slash-separated project path.")]
    return []


def respond(request):
    command = request["command"]
    response = {"command": command, "version": VERSION}
    if command == "help":
        return dict(response, description="Check that a configured path appears in the selected files.", fields=[{
            "name": "requiredPath",
            "type": "string",
            "required": True,
            "description": "Project-relative path that must be selected.",
            "constraints": ["Use forward slashes and omit empty, dot, and parent segments."],
            "examples": ["src/modules/api/user.ts"],
        }])
    if command not in ("run", "validate"):
        raise ValueError(f"Unsupported command: {command}")

    issues = validate(request["version"], request["values"])
    if issues:
        return dict(response, status="invalid", issues=issues)
    if command == "validate":
        return dict(response, status="valid")

    required = request["values"]["requiredPath"]
    result = {"test": "required-path", "action": "pass"}
    if required not in request["files"]:
        result["action"] = "fail"
        result["message"] = f"Expected {required} among the selected files."
    return dict(response, status="completed", checks=[result])


print(json.dumps(respond(json.load(sys.stdin))))

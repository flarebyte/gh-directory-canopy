"""Check that the rule's configured path appears in its selected files."""

import json
import sys

request = json.load(sys.stdin)
required = request["values"]["requiredPath"]
result = {"test": "required-path", "action": "pass"}
if required not in request["files"]:
    result["action"] = "fail"
    result["message"] = f"Expected {required} among the selected files."

json.dump({"checks": [result]}, sys.stdout)
sys.stdout.write("\n")

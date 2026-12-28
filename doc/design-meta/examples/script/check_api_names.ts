import { basename } from "node:path";
import type {
  CheckResult, ScriptRequest, ScriptResponse, ValidationIssue,
} from "../script-protocol";

const version = 1;

function validate(expectedVersion: number, value: unknown): ValidationIssue[] {
  if (expectedVersion !== version) {
    return [{
      field: "/version",
      code: "version_mismatch",
      message: `Configured version ${expectedVersion} does not match script version ${version}.`,
    }];
  }
  if (value !== undefined && typeof value !== "boolean") {
    return [{
      field: "/values/requireLowercase",
      code: "invalid_type",
      message: "Expected a boolean for requireLowercase.",
    }];
  }
  return [];
}

function respond(request: ScriptRequest): ScriptResponse {
  const { command } = request;
  if (command === "help") {
    return {
      command,
      version,
      description: "Check that selected files have lowercase basenames.",
      fields: [{
        name: "requireLowercase",
        type: "boolean",
        required: false,
        description: "Set false to skip the lowercase check.",
        default: true,
        examples: [true, false],
      }],
    };
  }
  if (command !== "run" && command !== "validate") {
    throw new Error(`Unsupported command: ${command}`);
  }

  const value = request.values.requireLowercase;
  const [issue, ...rest] = validate(request.version, value);
  if (issue) return { command, version, status: "invalid", issues: [issue, ...rest] };
  if (command === "validate") return { command, version, status: "valid" };

  const checks: CheckResult[] = value === false
    ? [{ test: "lowercase-api-name", action: "skip", message: "Lowercase check disabled." }]
    : request.files.map((file): CheckResult => {
      const test = `lowercase-api-name:${file}`;
      const name = basename(file);
      if (name === name.toLowerCase()) return { test, action: "pass" };
      return {
        test, action: "fail", message: "Use a lowercase API filename.", location: { file },
      };
    });
  return { command, version, status: "completed", checks };
}

console.log(JSON.stringify(respond(await Bun.stdin.json())));

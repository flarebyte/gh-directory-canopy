import type { RuleMetadata, RuleValue, RuleValues } from "./configuration";

export interface RunRequest {
  command: "run";
  version: number;
  rule: RuleMetadata;
  files: string[];
  values: RuleValues;
}

export type ScriptRequest =
  | RunRequest
  | { command: "validate"; version: number; values: RuleValues }
  | { command: "help" };

export interface ValueHelp {
  name: string;
  type: "string" | "string[]" | "number" | "boolean";
  required: boolean;
  description: string;
  constraints?: string[];
  allowedValues?: RuleValue[];
  default?: RuleValue;
  examples?: RuleValue[];
}

export interface HelpResponse {
  command: "help";
  version: number;
  description: string;
  fields: ValueHelp[];
}

export interface MigrationAdvice {
  fromVersion: number;
  toVersion: number;
  instructions: string;
}

export interface ValidationIssue {
  field: string; // JSON Pointer into the request, such as "/values/requiredPath".
  code: "required" | "invalid_type" | "invalid_value" | "version_mismatch";
  message: string;
  migration?: MigrationAdvice;
}

export interface ReportFiles {
  reports?: string[]; // Existing report files, relative to the project root.
}

export interface InvalidResponse extends ReportFiles {
  command: "run" | "validate";
  version: number;
  status: "invalid";
  issues: [ValidationIssue, ...ValidationIssue[]];
}

export type ScriptResponse =
  | HelpResponse
  | InvalidResponse
  | (ReportFiles & { command: "validate"; version: number; status: "valid" })
  | (ReportFiles & { command: "run"; version: number; status: "completed"; checks: CheckResult[] });

// Coordinates are positive integers. A column requires a line.
export type CheckLocation = { file: string } & (
  | { line?: never; column?: never }
  | { line: number; column?: number }
);

export type CheckResult =
  | { test: string; action: "pass" | "skip"; message?: string; location?: CheckLocation }
  | { test: string; action: "fail"; message: string; location?: CheckLocation };

export interface RunReport {
  status: "pass" | "fail";
  durationMs: number;
  tests: number; // Number of reported checks, including skips and failures.
  failed: number; // Failed checks. Execution errors are counted separately.
  skipped: number;
  errors: number;
  invalid: number; // Scripts blocked by invalid values or a version mismatch.
  rules: {
    name: string;
    scripts: (
      | (ReportFiles & { name: string; path: string; status: "pass" | "fail"; checks: CheckResult[] })
      | (ReportFiles & { name: string; path: string; status: "invalid"; version: number; issues: InvalidResponse["issues"] })
      | { name: string; path: string; status: "error"; error: string }
    )[];
  }[];
}

// JSON request sent to the api-source required-path script.
export const request: RunRequest = {
  "command": "run",
  "version": 2,
  "rule": {
    "name": "api-source",
    "description": "TypeScript API source under src/ and lib/.",
    "purpose": "Keep request handling easy to locate.",
    "architecture_notes": "API modules translate requests into application calls.",
    "responsibilities": ["Parse incoming requests.", "Map application results to responses."]
  },
  "files": ["lib/api/view.tsx", "src/modules/api/user.ts"],
  "values": {
    "requiredPath": "src/modules/api/user.ts",
    "minSelectedFiles": 2,
    "allowedExtensions": [".ts", ".tsx"],
    "requireLowercase": true
  }
};

// JSON response from check_required_path.py for the request above.
export const success: Extract<ScriptResponse, { status: "completed" }> = {
  "command": "run",
  "version": 2,
  "status": "completed",
  "checks": [{"test": "required-path", "action": "pass"}]
};

// JSON response if the request omits src/modules/api/user.ts from files.
export const failure: Extract<ScriptResponse, { status: "completed" }> = {
  "command": "run",
  "version": 2,
  "status": "completed",
  "checks": [{
    "test": "required-path",
    "action": "fail",
    "message": "Expected src/modules/api/user.ts among the selected files."
  }]
};

// Example from a validator that also writes a report before responding.
export const failureWithReports: ScriptResponse = {
  "command": "run",
  "version": 2,
  "status": "completed",
  "checks": failure.checks,
  "reports": ["reports/canopy/api-source/required-path.json"]
};

// JSON response from check_api_names.ts when the request also includes
// the selected file src/modules/api/User.ts.
export const failureWithLocation: Extract<ScriptResponse, { status: "completed" }> = {
  "command": "run",
  "version": 1,
  "status": "completed",
  "checks": [{
    "test": "lowercase-api-name:lib/api/view.tsx",
    "action": "pass"
  }, {
    "test": "lowercase-api-name:src/modules/api/User.ts",
    "action": "fail",
    "message": "Use a lowercase API filename.",
    "location": {"file": "src/modules/api/User.ts"}
  }, {
    "test": "lowercase-api-name:src/modules/api/user.ts",
    "action": "pass"
  }]
};

// Example JSON output for an api-source run in which user.ts is missing
// and the Bun runtime cannot start.
export const report: RunReport = {
  "status": "fail",
  "durationMs": 42,
  "tests": 1,
  "failed": 1,
  "skipped": 0,
  "errors": 1,
  "invalid": 0,
  "rules": [{
    "name": "api-source",
    "scripts": [
      {
        "name": "required-path",
        "path": "script/check_required_path.py",
        "status": "fail",
        "checks": failure.checks,
        "reports": ["reports/canopy/api-source/required-path.json"]
      },
      {"name": "api-filenames", "path": "script/check_api_names.ts", "status": "error", "error": "bun executable not found"}
    ]
  }]
};

export const helpRequest: ScriptRequest = {"command": "help"};

export const help: HelpResponse = {
  "command": "help",
  "version": 2,
  "description": "Check that a configured path appears in the selected files.",
  "fields": [{
    "name": "requiredPath",
    "type": "string",
    "required": true,
    "description": "Project-relative path that must be selected.",
    "constraints": ["Use forward slashes and omit empty, dot, and parent segments."],
    "examples": ["src/modules/api/user.ts"]
  }]
};

export const validateRequest: ScriptRequest = {
  "command": "validate",
  "version": 2,
  "values": {"requiredPath": 42}
};

export const invalidValues: InvalidResponse = {
  "command": "validate",
  "version": 2,
  "status": "invalid",
  "issues": [{
    "field": "/values/requiredPath",
    "code": "invalid_type",
    "message": "Expected a string for requiredPath."
  }]
};

export const validValues: ScriptResponse = {
  "command": "validate", "version": 2, "status": "valid"
};

// JSON output from validate api-source with an invalid requiredPath.
export const validationReport: RunReport = {
  "status": "fail",
  "durationMs": 25,
  "tests": 0,
  "failed": 0,
  "skipped": 0,
  "errors": 0,
  "invalid": 1,
  "rules": [{
    "name": "api-source",
    "scripts": [
      {
        "name": "required-path",
        "path": "script/check_required_path.py",
        "status": "invalid",
        "version": invalidValues.version,
        "issues": invalidValues.issues
      },
      {"name": "api-filenames", "path": "script/check_api_names.ts", "status": "pass", "checks": []}
    ]
  }]
};

// Response when the CUE entry still pins version 1.
export const versionMismatch: InvalidResponse = {
  "command": "validate",
  "version": 2,
  "status": "invalid",
  "issues": [{
    "field": "/version",
    "code": "version_mismatch",
    "message": "Configured version 1 does not match script version 2.",
    "migration": {
      "fromVersion": 1,
      "toVersion": 2,
      "instructions": "Rename values.path to values.requiredPath and set the script entry version to 2."
    }
  }]
};

export const optionalFieldHelp: HelpResponse = {
  "command": "help",
  "version": 1,
  "description": "Check that selected files have lowercase basenames.",
  "fields": [{
    "name": "requireLowercase",
    "type": "boolean",
    "required": false,
    "description": "Set false to skip the lowercase check.",
    "default": true,
    "examples": [true, false]
  }]
};

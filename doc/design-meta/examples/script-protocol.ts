import type { RuleMetadata, RuleValues } from "./configuration";

export interface ScriptRequest {
  rule: RuleMetadata;
  files: string[];
  values: RuleValues;
}

export interface CheckLocation {
  file: string;
  line?: number;
  column?: number; // Requires line. Both coordinates are positive integers.
}

export type CheckResult =
  | { test: string; action: "pass" | "skip"; message?: string; location?: CheckLocation }
  | { test: string; action: "fail"; message: string; location?: CheckLocation };

export interface ScriptResponse {
  checks: CheckResult[]; // Use [] when there are no checks to report.
}

export interface RunReport {
  status: "pass" | "fail";
  durationMs: number;
  tests: number; // Number of reported checks, including skips and failures.
  failed: number; // Failed checks. Execution errors are counted separately.
  skipped: number;
  errors: number;
  rules: {
    name: string;
    scripts: (
      | { name: string; path: string; status: "pass" | "fail"; checks: CheckResult[] }
      | { name: string; path: string; status: "error"; error: string }
    )[];
  }[];
}

// JSON request sent to each api-source script.
export const request: ScriptRequest = {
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
export const success: ScriptResponse = {
  "checks": [{"test": "required-path", "action": "pass"}]
};

// JSON response if the request omits src/modules/api/user.ts from files.
export const failure: ScriptResponse = {
  "checks": [{
    "test": "required-path",
    "action": "fail",
    "message": "Expected src/modules/api/user.ts among the selected files."
  }]
};

// JSON response from check_api_names.ts when the request also includes
// the selected file src/modules/api/User.ts.
export const failureWithLocation: ScriptResponse = {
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
  "rules": [{
    "name": "api-source",
    "scripts": [
      {"name": "required-path", "path": "script/check_required_path.py", "status": "fail", "checks": failure.checks},
      {"name": "api-filenames", "path": "script/check_api_names.ts", "status": "error", "error": "bun executable not found"}
    ]
  }]
};

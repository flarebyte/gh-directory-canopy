import type { RuleMetadata } from "./configuration";

export type DescribeRule = RuleMetadata;
export type DescribeAllRules = RuleMetadata[];

// gh directory-canopy describe api-source --format json
export const apiSource: DescribeRule = {
  "name": "api-source",
  "description": "TypeScript API source under src/ and lib/.",
  "purpose": "Keep request handling easy to locate.",
  "architecture_notes": "API modules translate requests into application calls.",
  "responsibilities": [
    "Parse incoming requests.",
    "Map application results to responses."
  ]
};

// gh directory-canopy describe --all --format json
export const rules: DescribeAllRules = [
  apiSource,
  {
    "name": "build-files",
    "description": "Makefiles at any directory depth.",
    "purpose": "Document the build entry point.",
    "architecture_notes": "Makefiles define developer commands for their directories.",
    "responsibilities": ["Provide the build targets."]
  }
];

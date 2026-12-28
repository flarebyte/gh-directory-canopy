export type RuleFiles = string[];
export type AllRuleFiles = { rule: string; files: string[] }[];
export type AllRuleCounts = { rule: string; count: number }[];

// gh directory-canopy filter api-source --format json
export const apiFiles: RuleFiles = ["lib/api/view.tsx", "src/modules/api/user.ts"];

// gh directory-canopy filter --all --format json
export const ruleFiles: AllRuleFiles = [
  { "rule": "api-source", "files": apiFiles },
  { "rule": "build-files", "files": ["Makefile", "tools/Makefile"] },
];

// gh directory-canopy filter --all --count --format json
export const ruleCounts: AllRuleCounts = [
  { "rule": "api-source", "count": 2 },
  { "rule": "build-files", "count": 2 },
];

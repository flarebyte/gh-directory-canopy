// Type reference for the CUE configuration. The runtime configuration is CUE.
export interface CanopyConfiguration {
  rules: CanopyRule[];
  devOutput?: DevOutput;
  scriptTimeoutSeconds?: number; // Positive integer. Default: 30.
}

export interface RuleMetadata {
  name: string;
  description: string;
  purpose: string;
  architecture_notes: string;
  responsibilities: string[];
}

export interface CanopyRule extends RuleMetadata {
  filters?: FileFilters;
  values?: RuleValues;
  scripts: [RuleScript, ...RuleScript[]];
}

export type RuleValue = string | string[] | number | boolean;
export type RuleValues = Record<string, RuleValue>;

export type RuleScript = {
  name: string;
  path: string;
  version: number; // Positive integer pinned to the script's values contract.
  timeoutSeconds?: number; // Overrides scriptTimeoutSeconds for this entry.
} & (
  | { runtime?: "python3"; dependencies?: { manager: "uv"; root: string } }
  | { runtime: "bun"; dependencies?: { manager: "bun"; root: string } }
);

export interface DevOutput {
  format?: "text" | "json"; // Default: text.
  color?: "auto" | "true" | "false" | boolean; // Default: auto. NO_COLOR takes precedence.
  style?: "summary" | "per_test"; // Default: summary.
  showPassed?: boolean; // Default: true.
}

export interface FileFilters {
  // Every non-empty property must match. Values within a property use OR.
  include?: FileFilter;
  // Any matching value in any property rejects the file.
  exclude?: FileFilter;
}

export interface FileFilter {
  extensions?: string[]; // Exact path.Ext values, such as ".ts" or "".
  names?: string[]; // path.Match patterns over path.Base.
  pathPrefixes?: string[]; // Literal directory prefixes ending in "/".
  directories?: string[]; // path.Match patterns over individual parent components.
}

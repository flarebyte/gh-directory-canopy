// Type reference for the CUE configuration. The runtime configuration is CUE.
export interface CanopyConfiguration {
  rules: CanopyRule[];
}

export interface CanopyRule {
  name: string;
  description: string;
  purpose: string;
  architecture_notes: string;
  responsibilities: string[];
  filters?: FileFilters;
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

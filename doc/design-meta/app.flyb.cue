package flyb

source: "gh-directory-canopy"
name:   "gh-directory-canopy"
modules: ["core"]

reports: [{
	title:       "Directory Canopy specification"
	filepath:    "../design/design.md"
	description: "Rule configuration, file selection, script execution, and validation reporting."
	sections: [{
		title: "Project specification"
		sections: [{
			title: "Requirements and current CLI behavior"
			notes: ["canopy.specifications", "canopy.cli"]
		}]
	}, {
		title: "Rule configuration and file selection"
		sections: [{
			title: "Project-root configuration"
			notes: ["canopy.configuration", "canopy.configuration-types"]
		}, {
			title: "Example inputs and matching output"
			notes: ["canopy.matching-example-context", "canopy.matching-example"]
		}, {
			title: "Inspect file matches"
			notes: ["canopy.filter-text", "canopy.filter-json"]
		}, {
			title: "Inspect rule metadata"
			notes: ["canopy.describe-text", "canopy.describe-json"]
		}]
	}, {
		title: "Rule execution and reporting"
		sections: [{
			title: "Script protocol and result examples"
			notes: ["canopy.script-protocol"]
		}, {
			title: "Example validators"
			notes: ["canopy.python-validator", "canopy.bun-validator"]
		}, {
			title: "Flarebyte tooling conventions"
			notes: ["canopy.tooling"]
		}, {
			title: "Example command output"
			notes: ["canopy.run-output"]
		}]
	}, {
		title: "Concept registry"
		sections: [{
			title: "Specification concepts"
			notes: ["canopy.concepts"]
		}]
	}]
}]

notes: [{
	name:     "canopy.cli"
	title:    "CLI invocations"
	filepath: "examples/cli.sh"
	labels: ["cli", "example"]
}, {
	name:     "canopy.concepts"
	title:    "Concept registry"
	filepath: "examples/concepts.csv"
	arguments: ["format-csv=table"]
	labels: ["concept", "csv"]
}, {
	name:     "canopy.configuration"
	title:    ".gh-directory-canopy.cue example"
	filepath: "examples/.gh-directory-canopy.cue"
	labels: ["configuration", "cue", "example"]
}, {
	name:     "canopy.configuration-types"
	title:    "Configuration fields"
	filepath: "examples/configuration.ts"
	labels: ["configuration", "typescript"]
}, {
	name:     "canopy.matching-example"
	title:    "Candidate paths and expected rule matches"
	filepath: "examples/matching-example.csv"
	arguments: ["format-csv=table"]
	labels: ["csv", "example"]
}, {
	name:     "canopy.matching-example-context"
	title:    "How to read the example"
	markdown: "The candidate paths are the inputs to both example rules. The matching_rules column shows which rules select each path. An empty cell means neither rule selects it. Canopy supplies the paths selected by a rule in the files field of each of its script requests."
}, {
	name:     "canopy.describe-text"
	title:    "Describe text output"
	filepath: "examples/describe-output.yaml"
	labels: ["cli", "example"]
}, {
	name:     "canopy.describe-json"
	title:    "Describe JSON output"
	filepath: "examples/describe-output.ts"
	labels: ["cli", "example", "typescript"]
}, {
	name:     "canopy.specifications"
	title:    "Specifications"
	filepath: "examples/specifications.csv"
	arguments: ["format-csv=table"]
	labels: ["csv", "specification"]
}, {
	name:     "canopy.script-protocol"
	title:    "Script request, responses, and aggregate JSON report"
	filepath: "examples/script-protocol.ts"
	labels: ["example", "typescript"]
}, {
	name:     "canopy.filter-text"
	title:    "Filter text output"
	filepath: "examples/filter-output.yaml"
	labels: ["cli", "example"]
}, {
	name:     "canopy.filter-json"
	title:    "Filter JSON output"
	filepath: "examples/filter-output.ts"
	labels: ["cli", "example", "typescript"]
}, {
	name:     "canopy.python-validator"
	title:    "Python required-path validator"
	filepath: "examples/script/check_required_path.py"
	labels: ["example", "python"]
}, {
	name:     "canopy.bun-validator"
	title:    "Bun API filename validator"
	filepath: "examples/script/check_api_names.ts"
	labels: ["example", "typescript"]
}, {
	name:     "canopy.tooling"
	title:    "Runtime and output conventions"
	filepath: "examples/tooling.yaml"
	labels: ["tooling"]
}, {
	name:     "canopy.run-output"
	title:    "Success and failure examples"
	filepath: "examples/run-output.yaml"
	labels: ["cli", "example", "reporting"]
}]

relationships: []

argumentRegistry: {
	version: "1"
	arguments: [{
		name:      "format-csv"
		valueType: "enum"
		scopes: ["note"]
		allowedValues: ["table", "raw"]
	}]
}

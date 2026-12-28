package flyb

source: "gh-directory-canopy"
name:   "gh-directory-canopy"
modules: ["core"]

reports: [{
	title:       "Directory Canopy specification"
	filepath:    "../design/design.md"
	description: "Project goals, rule configuration, file selection, current CLI behavior, and open design questions."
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
		}]
	}, {
		title: "Open questions"
		sections: [{
			title: "Directory reference"
			notes: ["canopy.open-questions"]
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
	markdown: "The candidate paths are the inputs to both example rules. The matching_rules column shows which rules select each path. An empty cell means neither rule selects it. The table describes matching behavior for verification. The CLI output format is an open design question."
}, {
	name:     "canopy.open-questions"
	title:    "Open questions"
	filepath: "examples/open-questions.csv"
	arguments: ["format-csv=table"]
	labels: ["csv", "question"]
}, {
	name:     "canopy.specifications"
	title:    "Specifications"
	filepath: "examples/specifications.csv"
	arguments: ["format-csv=table"]
	labels: ["csv", "specification"]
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

package flyb

source: "gh-directory-canopy"
name:   "gh-directory-canopy"
modules: ["core"]

reports: [{
	title:       "Directory Canopy specification"
	filepath:    "../design/design.md"
	description: "Project goals, current CLI behavior, and open design questions."
	sections: [{
		title: "CLI and project scope"
		sections: [{
			title: "Project scope and CLI behavior"
			notes: ["canopy.specifications", "canopy.cli"]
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

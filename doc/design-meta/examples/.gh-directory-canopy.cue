// Example project-root configuration.
rules: [{
	name:               "api-source"
	description:        "TypeScript API source under src/ and lib/."
	purpose:            "Keep request handling easy to locate."
	architecture_notes: "API modules translate requests into application calls."
	responsibilities: [
		"Parse incoming requests.",
		"Map application results to responses.",
	]
	filters: {
		include: {
			extensions: [".ts", ".tsx"]
			pathPrefixes: ["src/", "lib/"]
			directories: ["api"]
		}
		exclude: {
			names: ["*.test.ts"]
			directories: ["*generated*"]
		}
	}
}, {
	name:               "build-files"
	description:        "Makefiles at any directory depth."
	purpose:            "Document the build entry point."
	architecture_notes: "Makefiles define developer commands for their directories."
	responsibilities: ["Provide the build targets."]
	filters: {
		include: {
			names: ["Makefile"]
			extensions: [""]
		}
	}
}]

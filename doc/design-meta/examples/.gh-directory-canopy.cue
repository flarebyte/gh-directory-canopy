// Example project-root configuration.
scriptTimeoutSeconds: 30

devOutput: {
	format:     "text"
	color:      "auto"
	style:      "summary"
	showPassed: true
}

rules: [{
	name:               "api-source"
	description:        "TypeScript API source under src/ and lib/."
	purpose:            "Keep request handling easy to locate."
	architecture_notes: "API modules translate requests into application calls."
	responsibilities: [
		"Parse incoming requests.",
		"Map application results to responses.",
	]
	values: {
		requiredPath:     "src/modules/api/user.ts"
		minSelectedFiles: 2
		allowedExtensions: [".ts", ".tsx"]
		requireLowercase: true
	}
	scripts: [{
		name:    "required-path"
		path:    "script/check_required_path.py"
		version: 2
	}, {
		name:           "api-filenames"
		path:           "script/check_api_names.ts"
		runtime:        "bun"
		timeoutSeconds: 60
		version:        1
	}]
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
	values: {
		requiredPath: "Makefile"
	}
	scripts: [{
		name:    "required-path"
		path:    "script/check_required_path.py"
		version: 2
	}]
	filters: {
		include: {
			names: ["Makefile"]
			extensions: [""]
		}
	}
}]

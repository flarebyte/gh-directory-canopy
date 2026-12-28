#Config: {
	rules: [...#Rule]
	devOutput: {
		format:     *"text" | "json"
		color:      *"auto" | "true" | "false" | bool
		style:      *"summary" | "per_test"
		showPassed: *true | bool
	}
	scriptTimeoutSeconds: *30 | #Timeout
}

#Timeout: int & >=1 & <=9223372036

#Rule: {
	name:               string & !=""
	description:        string
	purpose:            string
	architecture_notes: string
	responsibilities: [...string]
	filters?: #Filters
	values?: {[string]: string | [...string] | number | bool}
	scripts: [#Script, ...#Script]
}

#Filters: {
	include?: #Filter
	exclude?: #Filter
}

#Filter: {
	extensions?: [...string]
	names?: [...string]
	pathPrefixes?: [...string]
	directories?: [...string]
}

#Script: {
	name:            string & !=""
	path:            string & !=""
	version:         int & >=1 & <=9007199254740991
	runtime:         *"python3" | "bun"
	timeoutSeconds?: #Timeout
	dependencies?: {
		manager: "uv" | "bun"
		root:    string & !=""
	}
}

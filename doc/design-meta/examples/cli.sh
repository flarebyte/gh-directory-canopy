# Show usage (exit 0).
gh directory-canopy
gh directory-canopy --help
gh directory-canopy -h

# Exercise usage errors (exit 2).
gh directory-canopy unknown
gh directory-canopy --help extra

# Proposed validation commands.
gh directory-canopy run api-source
gh directory-canopy run --all

# Replay a request captured for each script from the project checkout.
python3 script/check_required_path.py < required-path-request.json
bun --no-install run script/check_api_names.ts < api-filenames-request.json

# Run integration tests with the repository's configured Flarebyte runtime.
gh flarebyte e2e

# Inspect one script or validate settings without running checks.
gh directory-canopy script-help api-source required-path
gh directory-canopy validate api-source
gh directory-canopy validate --all

# Inspect a script with its runtime before updating an older CUE entry.
printf '%s\n' '{"command":"help"}' | python3 script/check_required_path.py

# Inspect matches without running scripts.
gh directory-canopy filter api-source
gh directory-canopy filter api-source --format json
gh directory-canopy filter --all
gh directory-canopy filter --all --format json
gh directory-canopy filter --all --count
gh directory-canopy filter --all --count --format json

# Read why rules exist without scanning files or running scripts.
gh directory-canopy describe api-source
gh directory-canopy describe api-source --format json
gh directory-canopy describe --all
gh directory-canopy describe --all --format json

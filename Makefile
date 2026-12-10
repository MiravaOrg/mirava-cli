# Builds the npm/ directory: one package per platform plus the mirava-cli
# wrapper (copied from packaging/mirava.js). The whole directory is
# generated, so it is gitignored. Publish from npm/ after `make npm`.
#
# Version defaults to the string printed by `mirava` with no arguments.
# Override with `make npm VERSION=1.2.3`.

VERSION ?= $(shell sed -n 's/.*mirava cli version \([0-9.][0-9.]*\).*/\1/p' cmd/root.go)

# goos/goarch/npm-os/npm-cpu. npm calls amd64 "x64" and windows "win32".
PLATFORMS := \
	linux/amd64/linux/x64 \
	linux/arm64/linux/arm64 \
	darwin/amd64/darwin/x64 \
	darwin/arm64/darwin/arm64 \
	windows/amd64/win32/x64 \
	windows/arm64/win32/arm64

.PHONY: npm clean

npm:
	test -n "$(VERSION)" || { echo "could not read version from cmd/root.go; pass VERSION=x.y.z" >&2; exit 1; }
	rm -rf npm
	set -e; \
	for spec in $(PLATFORMS); do \
		goos=$${spec%%/*}; rest=$${spec#*/}; \
		goarch=$${rest%%/*}; rest=$${rest#*/}; \
		npmos=$${rest%%/*}; npmcpu=$${rest#*/}; \
		ext=; [ "$$goos" = windows ] && ext=.exe; \
		pkg="mirava-cli-$$npmos-$$npmcpu"; \
		echo "building $$pkg ($(VERSION))"; \
		mkdir -p "npm/$$pkg/bin"; \
		GOOS=$$goos GOARCH=$$goarch CGO_ENABLED=0 \
			go build -trimpath -ldflags="-s -w" -o "npm/$$pkg/bin/mirava$$ext" .; \
		printf '%s\n' \
			'{' \
			"  \"name\": \"$$pkg\"," \
			'  "version": "$(VERSION)",' \
			"  \"description\": \"mirava binary for $$npmos-$$npmcpu. Installed automatically by mirava-cli; do not install directly.\"," \
			'  "license": "Apache-2.0",' \
			'  "repository": {' \
			'    "type": "git",' \
			'    "url": "git+https://github.com/MiravaOrg/mirava-cli.git"' \
			'  },' \
			"  \"os\": [\"$$npmos\"]," \
			"  \"cpu\": [\"$$npmcpu\"]," \
			'  "files": ["bin/"]' \
			'}' > "npm/$$pkg/package.json"; \
	done
	mkdir -p npm/mirava-cli/bin
	cp LICENSE npm/mirava-cli/LICENSE
	printf '%s\n' \
		'{' \
		'  "name": "mirava-cli",' \
		'  "version": "$(VERSION)",' \
		'  "description": "Testing Mirrors CLI",' \
		'  "license": "Apache-2.0",' \
		'  "repository": {' \
		'    "type": "git",' \
		'    "url": "git+https://github.com/MiravaOrg/mirava-cli.git"' \
		'  },' \
		'  "homepage": "https://github.com/MiravaOrg/mirava-cli#readme",' \
		'  "bin": { "mirava": "bin/mirava.js" },' \
		'  "files": ["bin/"],' \
		'  "engines": { "node": ">=18" },' \
		'  "optionalDependencies": {' \
		'    "mirava-cli-linux-x64": "$(VERSION)",' \
		'    "mirava-cli-linux-arm64": "$(VERSION)",' \
		'    "mirava-cli-darwin-x64": "$(VERSION)",' \
		'    "mirava-cli-darwin-arm64": "$(VERSION)",' \
		'    "mirava-cli-win32-x64": "$(VERSION)",' \
		'    "mirava-cli-win32-arm64": "$(VERSION)"' \
		'  }' \
		'}' > npm/mirava-cli/package.json
	cp packaging/mirava.js npm/mirava-cli/bin/mirava.js
	chmod +x npm/mirava-cli/bin/mirava.js

clean:
	rm -rf npm

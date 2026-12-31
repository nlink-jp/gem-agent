BINARY  := gem-agent
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-X main.version=$(VERSION)"
DIST_DIR := dist

# macOS Developer ID signing / notarization (see nlink-jp/.github
# CONVENTIONS.md §Code Signing). Defaults match any Developer ID
# Application cert in the keychain and the org-standard notary
# profile. Builds without these fall back to ad-hoc / un-notarized
# with a one-line warning — see scripts/codesign-darwin.sh.
CODESIGN_IDENTITY ?= Developer ID Application
NOTARY_PROFILE    ?= nlink-jp-notary

.PHONY: build build-all package verify-release test vet lint docs-check gate-check check rowprobe pinprobe resizeprobe escprobe vuln clean

build:
	@mkdir -p $(DIST_DIR)
	go build -trimpath $(LDFLAGS) -o $(DIST_DIR)/$(BINARY) .
	@scripts/codesign-darwin.sh $(DIST_DIR)/$(BINARY) "$(CODESIGN_IDENTITY)"

# gem-agent is macOS-only by design (sandbox-exec based isolation);
# darwin ships arm64 only per the org Release Archive Standard.
build-all:
	@mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath $(LDFLAGS) -o $(DIST_DIR)/$(BINARY)-darwin-arm64 .
	@scripts/codesign-darwin.sh $(DIST_DIR)/$(BINARY)-darwin-arm64 "$(CODESIGN_IDENTITY)" "$(BINARY)"

## package: Archive the darwin build with the canonical binary name +
## README.md + LICENSE, then notarize. Asset naming follows the org
## Release Archive Standard (gem-agent-vX.Y.Z-darwin-arm64.zip).
package: vuln build-all
	@cd $(DIST_DIR) && \
		stage=_pkg; rm -rf $$stage; mkdir -p $$stage; \
		cp "$(BINARY)-darwin-arm64" "$$stage/$(BINARY)"; \
		cp ../README.md ../LICENSE $$stage/; \
		( cd $$stage && zip -q "../$(BINARY)-$(VERSION)-darwin-arm64.zip" * ); \
		rm -rf $$stage
	@scripts/notarize-darwin.sh $(DIST_DIR)/$(BINARY)-$(VERSION)-darwin-arm64.zip "$(NOTARY_PROFILE)"

# verify-release inspects the packaged zip from INSIDE the repo: the
# ad-hoc "cd scratch && unzip && gh release ..." chain stranded gh in a
# non-repo cwd three releases in a row. Run this, then gh from here.
# The notarization marker is the gate, written by notarize-darwin.sh
# only on "status: Accepted". spctl is shown for information but NOT
# gated on: piped through head it cannot fail the chain anyway (the
# pipeline's exit status is head's), and its online ticket lookup can
# lag a fresh submission. An un-notarised zip once shipped with this
# target green — the probe failed on an updated Apple agreement, the
# script failed open by design, and nothing here checked.
#
# spctl's `|| true` used to sit at the end of an `unzip && --version &&
# spctl` chain, where it forgave the whole chain: a zip that did not
# unpack, or a binary that did not run, still ended in "verify-release:
# OK" (review 2026-09-08, F-04). Unpacking, running, and reporting this
# version are hard gates now, each with its own failure line, and the
# informational probe is the only thing allowed to fail. What the gate
# does on a bad zip is itself checked — scripts/verify-release-selftest.sh,
# run by `make check`, because the way this target failed was that
# nobody exercised it.
verify-release:
	@test -f "$(DIST_DIR)/$(BINARY)-$(VERSION)-darwin-arm64.zip.notarized" || { \
		echo "verify-release: FAIL — $(BINARY)-$(VERSION)-darwin-arm64.zip has no notarization marker."; \
		echo "  make package must end with '[notarize] ...: Accepted'. Do not upload this zip."; \
		exit 1; }
	@test "$(DIST_DIR)/$(BINARY)-$(VERSION)-darwin-arm64.zip.notarized" -nt "$(DIST_DIR)/$(BINARY)-$(VERSION)-darwin-arm64.zip" || { \
		echo "verify-release: FAIL — the zip was rebuilt after its marker (re-run make package)."; \
		exit 1; }
	@tmp=$$(mktemp -d); rc=0; \
		if ! unzip -oq "$(DIST_DIR)/$(BINARY)-$(VERSION)-darwin-arm64.zip" -d "$$tmp"; then \
			echo "verify-release: FAIL — the zip does not unpack. Do not upload it."; rc=1; \
		elif ! out=$$("$$tmp/$(BINARY)" --version 2>&1); then \
			echo "verify-release: FAIL — the packaged binary does not run:"; \
			echo "  $$out"; rc=1; \
		elif ! printf '%s\n' "$$out" | grep -qF "$(VERSION)"; then \
			echo "verify-release: FAIL — the packaged binary reports \"$$out\", not $(VERSION)."; \
			echo "  The zip holds a build from another tag (re-run make package)."; rc=1; \
		else \
			echo "  $$out"; \
			spctl -a -vv -t install "$$tmp/$(BINARY)" 2>&1 | head -2 || true; \
		fi; \
		rm -rf "$$tmp"; \
		exit $$rc
	@scripts/verify-build-paths.py "$(DIST_DIR)" "$(VERSION)"
	@echo "verify-release: OK ($(VERSION), notarized, unpacks, runs, reports its version)"

test:
	go test ./...

vet:
	go vet ./...

## lint: golangci-lint with the org config (.golangci.yml). errcheck is
## on everywhere except writes to the CLI's own streams, so an ignored
## error has to be written as one — an unchecked Close on a file this
## tool wrote is a real defect class, not noise.
lint:
	golangci-lint run ./...

## docs-check: docs/en and docs/ja must be full structural mirrors. A
## missing translation is invisible in review — it looks exactly like a
## document nobody has written yet — so it is checked mechanically.
docs-check:
	@scripts/docs-mirror-check.sh

## gate-check: verify-release must reject a bad zip. The gate is only
## ever run by hand at release time, which is how it stayed green over a
## chain it had stopped checking.
gate-check:
	@scripts/verify-release-selftest.sh

check: vet lint test docs-check gate-check build

## labels: every operator-facing string in one document (dist/labels.md)
## for the read-through before a release: the ja/en UI catalog with verbs
## filled in, the cmd notes/errors/help, and the built binary's --help
## pages. Text scattered over forty files cannot be read as the operator
## reads it; collected, it can (AGENTS.md §Build / test).
labels: build
	@mkdir -p $(DIST_DIR)
	@go run ./tools/labels > $(DIST_DIR)/labels.md
	@echo "" >> $(DIST_DIR)/labels.md; echo "## --help pages" >> $(DIST_DIR)/labels.md
	@for c in "" sessions trust workdirs "workdirs clean"; do \
		echo "" >> $(DIST_DIR)/labels.md; echo '```' >> $(DIST_DIR)/labels.md; \
		echo "$$ gem-agent $$c --help" >> $(DIST_DIR)/labels.md; \
		$(DIST_DIR)/$(BINARY) $$c --help >> $(DIST_DIR)/labels.md 2>&1; \
		echo '```' >> $(DIST_DIR)/labels.md; done
	@echo "labels: $(DIST_DIR)/labels.md ($$(grep -c '^- ' $(DIST_DIR)/labels.md) strings) — read it through before a release"

## rowprobe: does this terminal honour an inline image's DECLARED height
## (ADR-0089)? Draws sized payloads into /dev/tty and reports the rows
## each one really costs. Needs a terminal that draws — one that does not
## reports INCONCLUSIVE rather than a verdict.
## The table goes to stdout and the pictures to the terminal, so
## `make rowprobe > dist/rowprobe.txt` keeps one while showing the other.
rowprobe:
	@go run ./tools/rowprobe

## pinprobe: does the bottom pin survive an image line, on the path that
## actually prints one (ADR-0089)? Runs the experiment under tmux and
## prints the table it measured: the real model on the real emit path,
## every case against its control, and the regime arranged from the
## terminal's own height rather than a constant — a filler count chosen
## for a 30-row pane put an 80-row window on the other side of the branch
## and the wrong label reached the ADR. rowprobe answers what ONE image
## costs with scrolling prevented; this answers what the accounting costs
## with scrolling happening. `go run ./tools/pinprobe -only X` runs one
## case in the foreground for a human to watch.
pinprobe:
	@go run ./tools/pinprobe -drive

## resizeprobe: what does narrowing and widening the window do to the
## screen and the scrollback (ADR-0094)? Runs the product's shrink —
## ARM=erase, the default — or ARM=none, a model with no sweep writer, in
## this terminal: the real model on the real
## emit path, pictures where the terminal draws, and the operator asked to
## resize. It clears the tab's scrollback first, so use a spare tab.
## `pbpaste | go run ./tools/resizeprobe -analyze` counts a copy of the
## tab's text; `go run ./tools/resizeprobe -drive` runs every arm under tmux.
## `-steps fit,150` makes the probe resize the window itself (CSI 8 t),
## to reach a width a drag cannot aim at; tmux ignores it.
resizeprobe:
	@go run ./tools/resizeprobe -arm $(or $(ARM),erase)

## escprobe: what does an escape sequence in text from outside the runtime
## do to a real terminal once the TUI shows it (ADR-0093)? Runs every case
## on five channels — a streamed reply live and flushed, a thought, a tool
## event, an approval dialog — in a private tmux server with set-clipboard
## on, and reads back the pane title, the paste buffers and the screen.
## Nothing reaches the operator's own tmux or clipboard. `go run
## ./tools/escprobe -ui -case OSC0 -channel reply` runs one to watch.
escprobe:
	@go run ./tools/escprobe -drive

## vuln: known vulnerabilities this build can reach, in the modules it
## requires and in the standard library of the toolchain that builds it.
## `package` runs it first, so a release cannot be built past a finding:
## v0.102.0 shipped with advisories in a module because the check was a
## step someone had to remember. It is not part of `check` — it needs the
## network, and its database changes under an unchanged tree.
vuln:
	govulncheck ./...

clean:
	rm -rf $(DIST_DIR)

# Homebrew tap generation (see scripts/release-brew.mk). After `make package`,
# `make brew` generates this formula from the built darwin-arm64 zip into the
# local nlink-jp/homebrew-tap checkout. The package target is unchanged.
BREW_KIND := formula
BREW_DESC := Interactive CLI agent runtime on Vertex AI Gemini
include scripts/release-brew.mk

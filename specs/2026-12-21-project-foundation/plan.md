# Phase 0 — Project Foundation Plan

This plan implements [requirements.md](requirements.md). Execute the task groups in order, and treat each group as complete only when its listed checks pass. No hosted CI is configured.

## 1. Initialize the Go module and pinned toolchain

**Files:** `go.mod`

- Initialize the module at the repository root with module path `maki`.
- Set the Go directive to `go 1.27`; validate with a Go 1.27.x toolchain.
- Keep the module free of third-party dependencies, `require` entries, `replace` directives, and vendored code. Do not add a `go.sum` unless the Go tooling requires one (it should not with no dependencies).
- Do not add `internal/` or other future-phase directories yet.

**Done when:** `go.mod` declares `module maki` and `go 1.27`, has no dependencies, and `go version` reports a `go1.27.x` toolchain.

## 2. Add the placeholder CLI and its smoke test

**Files:** `cmd/maki/main.go`, `cmd/maki/main_test.go`

- Implement a `run(args []string, stdout, stderr io.Writer) int` entry point in `cmd/maki/main.go`.
- Make `main` a thin wrapper: `os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))`.
- In `run`, ignore the arguments and environment, write exactly `maki: not implemented` plus a newline to `stderr`, write nothing to `stdout`, and return `1`. Do not add flag parsing, help output, or file access.
- Add `TestStubReportsNotImplemented` in `cmd/maki/main_test.go`. Use table-driven cases for no arguments and a representative script invocation with arguments. For each case, assert exit status `1`, empty stdout, and exact stderr `maki: not implemented\n`.
- Keep the stub's placeholder status clear in comments so it is not mistaken for the CLI contract implemented later.

**Done when:** `gofmt` reports no changes for the new files and `go test ./cmd/maki -run TestStubReportsNotImplemented` passes.

## 3. Add the local Linux quality gate

**Files:** `scripts/check.sh`

- Create an executable POSIX-compatible shell script with `#!/bin/sh` and fail-fast behavior (`set -eu`).
- Resolve the repository root from the script's own location and change to it so invocation from any working directory is equivalent.
- Run the required checks in this order:
  1. Capture `gofmt -l .`; if it lists any files, print the list to stderr and fail.
  2. Run `go vet ./...`.
  3. Run `go test ./...`.
  4. Create a temporary directory outside the repository and run `go build -o "$tmpdir/maki" ./cmd/maki`.
- Register a trap that removes the temporary directory on exit and on interruption, including when the build or an earlier check fails. Leave no binary or temporary files in the repository.
- Do not add a hosted CI workflow.

**Done when:** `scripts/check.sh` is executable, running it from the repository root succeeds, running it by absolute path from outside the repository succeeds, and a review of the script confirms each check fails the gate and cleanup runs on both success and failure.

## 4. Document the CLI contract convention

**File:** `specs/cli-contract.md`

- Write the planned V1 CLI contract. State up front that the document defines future behavior, is not implemented in Phase 0, and that the stub is the declared exception.
- Define the invocation forms and option handling:
  - `maki -h` or `maki --help` is recognized before the script path and prints usage to stdout, exits 0, and runs no script.
  - `maki [--] <script> [script-args...]` is the normal form. `--` ends CLI option processing before the script path and allows a script path beginning with `-`.
  - After the script path is consumed, every remaining token is passed to the script verbatim, including option-like tokens and `--`; help flags in that position are script arguments.
  - No arguments, an unknown option before the script path, or a missing or unreadable script path produces a diagnostic on stderr and exit status 2.
- Define stream and environment behavior: the script inherits stdin, stdout, stderr, and the environment; help uses stdout; CLI and runtime diagnostics use stderr.
- Include an exit-status table:
  - `0`: normal script completion or help.
  - `1`: script runtime failure, with a diagnostic on stderr.
  - `2`: CLI usage error or script-path error, with a diagnostic on stderr.
  - `0–255` from an explicit script exit: used directly as the process exit status.
- Keep this document aligned with the mission and tech stack: it defines the CLI boundary and does not specify language syntax or system built-ins.

**Done when:** the document covers every bullet above and a reviewer can map each item to the corresponding requirement in [requirements.md](requirements.md) without contradiction.

## 5. Document the diagnostic quality bar

**File:** `specs/diagnostics.md`

- Describe the required qualities of syntax, semantic, runtime, and CLI diagnostics.
- Require source diagnostics to identify the script path and a 1-based line and column. Require runtime diagnostics to identify the failed operation and source location where available.
- Require each diagnostic to explain the cause in plain language, retain useful system or tool detail, and offer an actionable correction where practical.
- Require CLI usage errors to identify the offending input and show correct usage.
- State that diagnostics go to stderr, that operational failures are reported as language or CLI diagnostics rather than raw Go panics or stack traces, and that a Go panic is an implementation defect.
- State that diagnostic wording is deterministic, asserted by tests, and changed deliberately.
- Note that exact rendering and message wording are settled when each diagnostic is implemented; the quality bar itself is binding.

**Done when:** `specs/diagnostics.md` covers every point above and agrees with [tech-stack.md](../tech-stack.md).

## 6. Document the testing-layer conventions

**File:** `specs/testing.md`

- Define the three layers:
  - **Unit tests:** use only the standard `testing` package, live beside the package under test, isolate one component, and avoid depending on real processes or host filesystem state.
  - **Fixture-based tests:** cover accepted and rejected source programs, expected execution results, and expected diagnostics; both successful and failing cases are required where a rule has an error path.
  - **Integration tests:** exercise the compiled CLI or executable and real system boundaries using isolated temporary directories (`t.TempDir` where tests are written in Go), controlled explicit environments, deterministic local commands, and cleanup. They must not depend on the invoking user's home directory, ambient environment, or external network.
- Require changes to cover relevant diagnostics and failure paths, not only successful behavior.
- State that Phase 0 adds only the stub smoke test. Fixture directories, integration harnesses, and shared helper packages are added only when real tests need them.
- Keep test frameworks limited to the Go standard library.

**Done when:** `specs/testing.md` covers the three layers, isolation, diagnostics/error-path expectations, the standard-library-only rule, and the Phase 0 deferral, with no contradiction of [requirements.md](requirements.md).

## 7. Document the specification-change workflow

**File:** `specs/spec-workflow.md`

- Establish that the README and `specs/` documents are the sources of truth and that implementation must not silently diverge from them.
- Define the required flow for a behavior change:
  1. Identify the affected README, `specs/`, or convention document.
  2. Update the documentation first or alongside the implementation, recording deliberate decisions rather than leaving a silent gap.
  3. Update or add the relevant unit, fixture, or integration tests, including diagnostics and error paths.
  4. Run `scripts/check.sh` and any applicable validation checklist.
- State that contradictions between documents are resolved by an explicit document update, never by assuming one document overrides another.
- State that behavior outside V1 is parked as post-V1 rather than inserted into a phase.
- Record the dated feature-spec convention: `specs/YYYY-MM-DD-<feature-name>/` contains `requirements.md`, `plan.md`, and `validation.md`.
- State explicitly that the workflow is documentation-only in Phase 0: no CI enforcement, PR template, or automated documentation check is added.

**Done when:** `specs/spec-workflow.md` covers every point above and matches the workflow described in [mission.md](../mission.md) and [roadmap.md](../roadmap.md).

## 8. Close out against validation

- Run `./scripts/check.sh` from the repository root and verify exit status 0 with no leftover artifacts.
- Run `go list -m all` and confirm the only listed module is `maki`.
- Run `go mod tidy -diff` and confirm it exits 0 with no output.
- Review the changed-file set against the scope in [requirements.md](requirements.md): no `README.md` edit, no `docs/` or `CONTRIBUTING.md`, no hosted CI configuration, no placeholder packages, no built binary, and no language implementation.
- Complete the checklists in [validation.md](validation.md). Record the local gate output as the merge evidence; no remote CI run is required.

**Done when:** every required check in [validation.md](validation.md) passes and every checklist item is checked.

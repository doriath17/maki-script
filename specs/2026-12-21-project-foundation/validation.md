# Phase 0 — Project Foundation Validation

Use this as the merge gate for the Phase 0 implementation. Every criterion is required. Validation is local only: no hosted CI run is required, and no remote status is merge evidence.

## Required commands

Run on Linux with a Go 1.27.x toolchain. Commands 3–6 run from the repository root unless noted.

1. `go version` reports a `go1.27.x` toolchain.
2. `test -x scripts/check.sh` exits 0.
3. `./scripts/check.sh` exits 0 and prints no unformatted-file list.
4. From a directory outside the repository, run the same script by absolute path; it exits 0. This confirms root resolution does not depend on the caller's working directory.
5. `go list -m all` exits 0 and prints only `maki`.
6. `go mod tidy -diff` exits 0 with empty output.
7. After the gate runs, the repository contains no new binary, temporary directory, or other build artifact.

## Roadmap traceability

Each Phase 0 roadmap task must map to an artifact and evidence:

| Roadmap task                                                         | Required artifact                                     | Evidence                                                               |
| -------------------------------------------------------------------- | ----------------------------------------------------- | ---------------------------------------------------------------------- |
| 1. Initialize the module, layout, and pinned toolchain               | `go.mod`, `cmd/maki/main.go`, `cmd/maki/main_test.go` | Required commands 1, 5, and 6; stub/smoke-test checks; scope checklist |
| 2. Configure Linux checks for formatting, vetting, tests, and builds | `scripts/check.sh`                                    | Required commands 2–4 and 7; local-gate checks                         |
| 3. Define the CLI contract                                           | `specs/cli-contract.md`                               | CLI-contract checklist                                                 |
| 4. Set the diagnostic quality bar                                    | `specs/diagnostics.md`                                | Diagnostics checklist                                                  |
| 5. Define the testing layers                                         | `specs/testing.md`                                    | Testing checklist                                                      |
| 6. Establish the specification-change workflow                       | `specs/spec-workflow.md`                              | Specification-workflow checklist                                       |

## Scope and artifact checklist

- [x] `go.mod` declares `module maki` and `go 1.27`, with no `require` or `replace` entries and no third-party dependencies.
- [x] `cmd/maki/main.go` and `cmd/maki/main_test.go` exist; no other command packages exist.
- [x] `scripts/check.sh` exists and is executable.
- [x] `specs/cli-contract.md`, `specs/diagnostics.md`, `specs/testing.md`, and `specs/spec-workflow.md` exist at those exact paths.
- [x] No `.github/workflows` directory or other hosted CI configuration was added.
- [x] No `docs/` directory, `CONTRIBUTING.md`, PR template, or automated specification check was added.
- [x] `README.md` is unchanged.
- [x] No `go.sum`, built `maki` binary, temp directory, or other generated artifact is present in the tree.
- [x] No fixture directories, integration harness, shared test helper package, `internal/` package, or empty placeholder directory was added.
- [x] No behavior beyond the placeholder stub exists: no argument parser, help renderer, script loader, lexer, parser, semantic analyzer, interpreter, or system built-in.

## Placeholder CLI and smoke-test checks

- [x] `cmd/maki/main.go` factors behavior into a function accepting CLI arguments and stdout/stderr writers and returning an exit status; `main` supplies `os.Args`, the standard streams, and `os.Exit`.
- [x] The stub ignores arguments and writes exactly `maki: not implemented\n` to stderr, writes nothing to stdout, and returns status 1.
- [x] The stub performs no option parsing, file access, or environment-dependent behavior.
- [x] `TestStubReportsNotImplemented` covers a no-argument call and a call with arguments.
- [x] The smoke test asserts exit status 1, empty stdout, and the exact stderr text.
- [x] `go test ./cmd/maki -run TestStubReportsNotImplemented` passes.

## Local-gate checks

- [x] `scripts/check.sh` uses a POSIX-compatible shell shebang, `set -eu`, and root resolution based on the script location.
- [x] The script runs formatting, vetting, tests, and the `cmd/maki` build in that order.
- [x] The formatting step lists offending files and exits non-zero when `gofmt` reports unformatted Go source.
- [x] The build output goes to a temporary directory outside the repository, and a trap removes it on success and failure.
- [x] The script exits 0 only when all four checks succeed.
- [x] No hosted CI configuration duplicates or replaces the local gate.

## Convention-document checklist

### CLI contract (`specs/cli-contract.md`)

- [x] States that the contract is documentation only in Phase 0 and that the stub is the declared exception.
- [x] Specifies `maki -h` and `maki --help` before the script path, printing usage to stdout, exiting 0, and running no script.
- [x] Specifies `maki [--] <script> [script-args...]`, including `--` ending option processing so a script path may begin with `-`.
- [x] Specifies that all tokens after the script path pass to the script verbatim, including option-like tokens and `--`.
- [x] Specifies that no arguments, an unknown pre-script option, or a missing or unreadable script path produces a stderr diagnostic and exit status 2.
- [x] Specifies inherited stdin, stdout, stderr, and environment; help on stdout; diagnostics on stderr.
- [x] Lists exit statuses `0` (normal completion or help), `1` (runtime failure with stderr diagnostic), `2` (CLI usage or script-path error), and direct mapping of explicit script exit statuses `0–255`.
- [x] Does not contradict `mission.md` or `tech-stack.md` or claim Phase 0 implements the contract.

### Diagnostics (`specs/diagnostics.md`)

- [x] Requires source diagnostics to include the script path and 1-based line and column.
- [x] Requires runtime diagnostics to identify the failed operation and source location where available.
- [x] Requires a clear cause, useful system or tool detail, and an actionable correction where practical.
- [x] Requires CLI errors to name the offending input and show usage.
- [x] States that diagnostics go to stderr, operational failures are language or CLI diagnostics, and raw Go panics or stack traces are not diagnostics.
- [x] States that wording is deterministic, asserted by tests, and changed deliberately.
- [x] Leaves exact message rendering to the implementing phase while making this quality bar binding.

### Testing (`specs/testing.md`)

- [x] Requires unit tests using only the standard `testing` package, colocated with the package under test.
- [x] Requires fixture-based tests for accepted and rejected source programs, expected execution outcomes, and expected diagnostics.
- [x] Requires integration tests with isolated temporary directories, controlled explicit environments, deterministic local commands, cleanup, and no host-state or external-network dependence.
- [x] Requires success, diagnostic, and failure paths to be covered where relevant.
- [x] States that Phase 0 adds only the smoke test and defers fixture, integration, and helper infrastructure.
- [x] Restricts test tooling to the Go standard library.

### Specification workflow (`specs/spec-workflow.md`)

- [x] Treats the README and `specs/` documents as sources of truth with no silent divergence.
- [x] Requires documented behavior changes to update the relevant specification before or alongside implementation and tests.
- [x] Requires unit, fixture, or integration tests, including diagnostics and error paths, alongside the change.
- [x] Requires running `scripts/check.sh` and any applicable validation checklist.
- [x] Resolves contradictions by explicit document update rather than assuming precedence.
- [x] Parks out-of-V1 behavior as post-V1 instead of inserting it into a phase.
- [x] Records the `specs/YYYY-MM-DD-<feature-name>/` feature-spec layout with requirements, plan, and validation documents.
- [x] States that the workflow is documentation-only in Phase 0: no CI enforcement, PR template, or automated documentation check.

## Cross-document consistency

- [x] All documents agree on module path `maki`, Go 1.27, the standard-library-only rule, local gate only, and the Phase 0 stub exception.
- [x] No document asks for a hosted CI workflow, a `docs/` directory, `CONTRIBUTING.md`, or README changes.
- [x] No document promises language or CLI behavior as implemented in Phase 0.
- [x] Every roadmap Phase 0 task appears in the traceability table and has no unchecked criterion.

## Merge blockers

The change is not mergeable if any required command fails, any checklist item is unchecked, or any of the following is true:

- A Phase 0 roadmap task lacks its artifact or validation evidence.
- A third-party dependency, `go.sum`, or extra tool is added.
- Out-of-phase behavior, placeholder packages, or unplanned files are present.
- The stub's output, stream, or exit status differs from the specified placeholder behavior.
- A convention document is missing, contradicts another source of truth, or claims automation that Phase 0 does not provide.
- A hosted CI configuration is added.

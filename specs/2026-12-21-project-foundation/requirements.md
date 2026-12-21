# Phase 0 — Project Foundation Requirements

## Context

Phase 0 is the first delivery phase in the [Maki roadmap](../roadmap.md). Its goal is to establish a buildable Go project with clear delivery, testing, and specification conventions before implementation of the language begins.

Maki is a small, statically typed scripting language for Linux build, system, and automation scripts. V1 is implemented entirely in Go with the standard library, ships as a single `maki` executable, and runs an in-process frontend and tree-walk interpreter. The CLI owns invocation, streams, and process exit status, while language and system facilities stay behind explicit boundaries ([mission.md](../mission.md), [tech-stack.md](../tech-stack.md)).

This specification bounds only Phase 0. Later phases add the tokenizer, parser, static analysis, execution, system operations, practical validation, and release work. Phase 0 must avoid pre-empting those phases while making their conventions and build pipeline explicit.

## Scope

### 1. Go module and pinned toolchain

- Create a root `go.mod` with module path `maki` and `go 1.27`.
- Development and validation use a Go 1.27.x toolchain. The pinned language/toolchain requirement is Go 1.27; patch releases within 1.27 are acceptable.
- Use only the Go standard library. The module has no `require` entries, third-party modules, generated-code dependencies, or vendored packages.
- Use only tools shipped with the Go distribution (`gofmt`, `go vet`, `go test`, and `go build`) plus the local shell gate described below.

### 2. Repository layout and placeholder CLI

- Place the executable entry point and its smoke test in `cmd/maki/`.
- Place the local quality gate in `scripts/check.sh`.
- Place permanent conventions directly under `specs/` as listed in item 4.
- Do not create empty directories reserved for later phases.
- `cmd/maki` must build into the `maki` executable and contain only the Phase 0 stub and its smoke test.
- Structure the entry point so process-independent behavior can be tested without spawning a process: a function accepts CLI arguments and stdout/stderr writers and returns an exit status; `main` supplies `os.Args`, the standard streams, and `os.Exit`.
- For every invocation, the stub ignores its arguments and environment, writes exactly `maki: not implemented` followed by a newline to stderr, writes nothing to stdout, and returns exit status 1. It does not parse options, print help, or access files.
- This stub is a clearly non-functional placeholder, not the CLI contract. Later phases replace it.
- Add one smoke test, `TestStubReportsNotImplemented`, covering both a no-argument invocation and an invocation with arguments. It must assert exit status 1, empty stdout, and the exact stderr line.

### 3. Local Linux quality gate

- Provide `scripts/check.sh` as an executable, POSIX-compatible shell script. Do not add a hosted CI workflow or another hosted pipeline.
- The script resolves the repository root from its own location, so it behaves the same from any working directory, and uses fail-fast error handling.
- The gate performs, in order:
  1. A formatting check over the module that fails and lists files when `gofmt` reports unformatted Go source.
  2. `go vet ./...`.
  3. `go test ./...`.
  4. A build of `./cmd/maki` into a temporary directory outside the repository.
- The script exits 0 only when all four checks pass. It removes the temporary build directory on success and failure and leaves no binary or other build artifact in the repository.

### 4. Permanent convention documents under `specs/`

- Permanent conventions live under `specs/`; do not create `docs/` or `CONTRIBUTING.md`, and do not modify `README.md`. The README remains the working language definition.
- `specs/cli-contract.md` defines the planned V1 CLI contract and states that it is documentation only in Phase 0, with the stub as an explicit exception. It must cover:
  - help via `maki -h` or `maki --help`, recognized before the script path; when present it prints usage to stdout, exits 0, and runs no script;
  - normal invocation as `maki [--] <script> [script-args...]`, where `--` ends CLI option processing so a script path may begin with `-`;
  - all tokens after the script path passed to the script verbatim, including option-like tokens and `--`;
  - no script path, an unknown option before the script path, or a missing or unreadable script path producing a diagnostic on stderr and exit status 2;
  - inherited stdin, stdout, stderr, and environment, with help on stdout and CLI diagnostics on stderr;
  - exit status 0 for normal script completion or help, 1 for a script runtime failure with a diagnostic on stderr, 2 for CLI usage or script-path errors, and a valid explicit script exit status in the range 0–255 used directly.
- `specs/diagnostics.md` defines the diagnostic quality bar:
  - source diagnostics identify the script path and 1-based line and column;
  - runtime failures identify the failed operation and script location where available;
  - every diagnostic states the cause clearly, preserves useful system or tool detail, avoids raw Go panics and stack traces, and offers an actionable correction where practical;
  - CLI errors name the offending input and show usage;
  - diagnostics go to stderr, wording is deterministic and covered by tests, and wording changes are deliberate.
- `specs/testing.md` defines the testing layers and conventions:
  - unit tests use the standard `testing` package, live beside the code they test, and isolate individual packages;
  - fixture-based tests cover accepted and rejected source programs, expected execution outcomes, and expected diagnostics;
  - integration tests use isolated temporary directories, controlled environments, and explicit cleanup to exercise the CLI, processes, and filesystem without depending on host state;
  - changes cover relevant diagnostics and failure paths, not only successful behavior;
  - Phase 0 adds only the smoke test; fixture, integration, and helper infrastructure are deferred until a real need exists.
- `specs/spec-workflow.md` defines the specification-change workflow:
  - the README and `specs/` documents are the sources of truth; a behavior change updates the relevant documentation before or alongside implementation and tests rather than diverging silently;
  - contradictions are resolved by an explicit document update, never by assuming one document overrides another;
  - changes outside V1 are parked as post-V1 rather than inserted into a phase;
  - dated feature specifications use `specs/YYYY-MM-DD-<feature-name>/` with requirements, plan, and validation documents;
  - the workflow is documented only in Phase 0, with no CI or automation enforcing it.

## Explicit non-goals

- **Language implementation.** No lexer, parser, AST, semantic analysis, type system, runtime values, interpreter, `Vec` or `String` behavior, or system built-ins. Those belong to Phases 1–5.
- **CLI implementation.** No argument parser, help rendering, script-path validation, script execution, exit-status translation, or `--version` handling. Phase 0 only documents the planned contract and ships the fixed placeholder stub.
- **Test infrastructure.** No fixture directories, integration-test harness, helper packages, or placeholder packages. Only the single stub smoke test is added.
- **Hosted CI and extra tooling.** No GitHub Actions or other hosted workflow, no third-party modules or tools, and no additional build system beyond `scripts/check.sh`.
- **Documentation relocation.** No `docs/` directory, `CONTRIBUTING.md`, README edits, PR templates, or automated specification checks.
- **Release work.** No built binary checked into the tree, no versioned release artifact, and no packaging.
- **Security or orchestration features.** No sandboxing, permissions, rollback, package management, language server, formatter, debugger, or REPL.

## Key decisions

1. **Module identity and Go pinning.** The module is `maki` with `go 1.27`, validated on any Go 1.27.x toolchain. This keeps local import paths simple and avoids tying the not-yet-published repository to a hosting path. Standard-library-only code is a V1 constraint, not a future aspiration.
2. **A placeholder executable, not a partial CLI.** A buildable `cmd/maki` proves the module and build checks work. Keeping it deliberately non-functional prevents Phase 0 from implementing Phase 5 behavior or creating a second, conflicting CLI contract.
3. **CLI contract documented now, implemented later.** The planned contract fixes invocation, help precedence, `--` handling, verbatim script arguments, stream and environment inheritance, and the 0/1/2 exit-status split, including direct mapping of explicit script exits in 0–255. This gives later phases a stable target without writing parser code now.
4. **Permanent conventions under `specs/`.** The README remains the language definition. The four convention documents sit beside the roadmap and technical constraints instead of introducing a separate `docs/` hierarchy or contributor file.
5. **Local gate only.** `scripts/check.sh` is the single definition of the required Linux checks. No hosted CI is configured, and local output plus review is the validation evidence.
6. **Minimal testing now.** The smoke test proves the test pipeline, while the testing conventions describe when fixture and integration infrastructure should be added. This avoids building unused harness code before the language exists.
7. **Documentation-only specification workflow.** The workflow is binding through review, not automation. The Phase 0 validation checklist is the only traceability gate; no CI enforcement or PR template is added.
8. **Stub behavior is intentionally explicit and tested.** Fixing the stub's exact stderr line and exit status makes its temporary nature testable and prevents accidental drift into an unofficial contract.

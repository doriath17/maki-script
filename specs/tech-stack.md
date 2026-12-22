# Maki V1 Tech Stack

## Summary

| Area | V1 choice |
| --- | --- |
| Implementation language | Go |
| Dependencies | Go standard library only |
| Product surface | Standalone `maki` command-line executable |
| Host platform | Linux only |
| Runtime model | In-process frontend and tree-walk interpreter; external commands run as child processes |
| Delivery | One versioned Linux binary |
| Verification | Go formatting, vetting, tests, and build checks on Linux |

## Product surface and platform

- V1 is delivered as a single `maki` CLI executable. It is not a daemon, network service, editor extension, or embeddable library.
- Linux is the only supported host platform. Process execution, environment handling, filesystem behavior, and paths follow Linux semantics. macOS and Windows compatibility are not V1 commitments.
- The binary itself requires only Linux and the resources a script chooses to use. Scripts may call external commands, but those tools are supplied by the user and are not bundled runtime dependencies.
- The CLI owns command-line invocation, script arguments, process output streams, and the process exit status. Compilation and evaluation should be usable behind a thin CLI boundary without having to terminate the process directly; explicit exit requests and final statuses are translated by that boundary.

## Language and dependencies

- Maki is implemented entirely in Go. Once the module is initialized, the required Go toolchain version is pinned in the repository and used consistently for development and release builds.
- The implementation, tests, and build scripts use the Go standard library only. V1 does not adopt third-party Go modules, generated-code dependencies, or a plugin system.
- Formatting, static checks, tests, and builds use the tools shipped with the Go distribution: `gofmt`, `go vet`, `go test`, and `go build`.
- A single Go process hosts compilation and execution. There is no separate compiler executable, virtual machine, or bytecode toolchain.

## Source text and diagnostics

- Source files are UTF-8.
- Unicode is allowed in comments and inside string literals.
- Identifiers and numeric literals are ASCII-only. Keywords, operators, and syntax are also ASCII. A non-ASCII identifier is rejected with a diagnostic at its source location rather than being normalized, transliterated, or silently accepted.
- All frontend stages retain source locations. Syntax errors and semantic errors identify the relevant location and explain the violated rule.
- Runtime failures identify the failed operation and its source location where available. Operational failures are reported as language diagnostics, not as raw Go panics or stack traces. A panic is an implementation defect.
- Diagnostic wording is part of the tested user experience. Tests assert expected diagnostics for invalid programs and failed operations, so message changes are deliberate.

## Architecture

The compilation and execution pipeline is linear and lives in Go:

```text
Source (.maki)
  -> Lexer (tokens, comments, newline handling)
  -> Parser (LL(1) grammar, AST)
  -> Semantic analysis (names, types, symbols)
  -> TypedProgram (typed AST, type registry, symbol table)
  -> Tree-walk interpreter
```

The following constraints preserve the separation shown above:

- **Grammar and parsing.** The parser follows the LL(1) grammar and restrictions in the README. Source diagnostics originate in the frontend and are not deferred to execution.
- **Resolved before execution.** Semantic analysis resolves every name and type once and produces a `TypedProgram`. Nominal type identity, local type inference, explicit annotations, and all other static checks belong to this stage.
- **No analysis in the interpreter.** The tree-walk interpreter consumes a valid typed program. It does not look up names, infer types, or re-check types while executing. V1 does not introduce a bytecode VM, JIT, or separate runtime language layer.
- **Source-aware runtime.** Runtime values and operations retain enough source information to report failing script locations without coupling diagnostics to parser internals.
- **Thin CLI boundary.** Command-line parsing, stream wiring, and final exit status stay outside the language pipeline. Language evaluation produces outcomes and diagnostics that the CLI presents.
- **System boundary.** Commands, environment access, and filesystem operations are accessed through explicitly separated runtime facilities rather than being scattered through parsing, semantic analysis, or unrelated evaluator code. This keeps side effects testable in isolation and makes the Linux-only contract visible.

## Syntax-error recovery and poisoned ASTs

The parser recovers from syntax errors so one malformed expression does not hide unrelated diagnostics or discard the rest of the script. A recovered AST is syntactically invalid and contains `ast.ErrorExpr` poison nodes where syntax failed. Parse functions still identify genuine synchronization boundaries: reaching a delimiter owned by an outer construct transfers recovery responsibility to that construct rather than consuming its delimiter.

Semantic analysis must accept ASTs containing poison nodes. A poisoned expression has an unknown type compatible with every expected type, and checks whose outcome depends only on that missing type are suppressed. A symbol initialized from a poisoned expression remains bound with poisoned type so later uses do not produce cascading "unknown name" or type-mismatch diagnostics. Independent, unpoisoned expressions are still analyzed. Poison suppresses only consequences of an already reported syntax error; it never makes an invalid program executable. No typed program is produced for an AST with parser diagnostics.

The exact parser conventions and poisoning rules are documented in the parser package so the parser and semantic analyzer share one contract.

## Errors and trust model

- System and runtime operations fail fast by default. A failure stops script execution after a clear diagnostic on standard error and results in a non-zero process exit status.
- An explicit language-level fallback is the only way a script suppresses an operation failure and continues with a chosen value. Failures are never ignored implicitly.
- Scripts are trusted local software with the invoking user's authority. V1 provides no sandbox, approval process, privilege mediation, resource limits, or transactional filesystem guarantees. The architecture must not imply otherwise through APIs or messages.

## Verification and quality gates

- Tests use the standard `testing` package and no third-party test framework.
- Unit tests cover individual language components. Fixture-based tests cover accepted and rejected source programs, semantic rules, expected diagnostics, and execution results. Integration tests use isolated temporary directories and controlled environments for filesystem and process behavior.
- A change is not complete until relevant diagnostics and error paths are covered, not only successful execution.
- Required Linux checks are formatting, `go vet`, the full test suite, and building the executable. They run in Linux CI and before a release.
- Performance work focuses on practical script responsiveness: startup, lexing and parsing, and representative build or automation workloads. Correctness, diagnostics, and architectural separation take precedence over speculative optimization.

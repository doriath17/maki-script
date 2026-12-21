# Maki V1 Roadmap

This roadmap orders delivery of Maki V1 as bounded by [mission.md](mission.md), constrained by [tech-stack.md](tech-stack.md), and specified in the [README](../README.md). Phases proceed from top to bottom, and tasks within a phase are ordered. Later work may reveal a need to revisit an earlier phase, but that work is made explicit rather than used to skip unfinished foundations.

Each task includes its tests and any necessary documentation. Behavior changes are recorded in the specification before or alongside implementation. Feature ideas outside V1 are parked rather than inserted into a phase.

## Phase 0 — Project foundation

**Goal:** establish a buildable Go project with clear delivery, testing, and specification conventions.

1. Initialize the Go module, repository layout, and pinned toolchain.
2. Configure Linux checks for formatting, vetting, tests, and builds.
3. Define the CLI contract for invocation, script arguments, output streams, and exit codes.
4. Set the diagnostic quality bar: source location, clear cause, and an actionable correction where practical.
5. Define the testing layers: unit tests, source and diagnostic fixtures, and isolated integration tests.
6. Establish the specification-change workflow linking accepted behavior changes to documentation and tests.

**Done when:** the project builds on Linux, required checks run, and the CLI, testing, and specification conventions are documented.

## Phase 1 — Tokenizer

**Goal:** convert UTF-8 source into source-located tokens and reject invalid lexical input with clear diagnostics.

1. Define UTF-8 input handling and the source-location model used by all diagnostics.
2. Tokenize keywords, operators, punctuation, and ASCII-only identifiers, rejecting non-ASCII identifiers.
3. Tokenize ASCII-only numeric literals and report malformed forms.
4. Tokenize string literals containing Unicode, including escape handling and malformed-literal diagnostics.
5. Tokenize comments containing Unicode and keep them semantically invisible.
6. Implement newline-based statement-termination insertion, including its exceptions.
7. Add valid and invalid tokenizer fixtures, including Unicode lexical cases, malformed literals, and newline-insertion edge cases.

**Done when:** every V1 lexical form produces source-located tokens, invalid lexical input produces tested diagnostics, and the Unicode/ASCII lexical and newline-insertion rules are enforced.

## Phase 2 — Parser

**Goal:** accept the complete V1 source syntax into a source-located AST and reject invalid source with clear diagnostics.

1. Parse struct and function declarations, fields, parameters, and return types.
2. Parse type expressions covering primitives, vectors, and named types.
3. Parse statements covering bindings, returns, conditionals, loops, jumps, assignments, and expression statements.
4. Parse expressions with the specified precedence, calls, indexing, field access, literals, grouping, and fallback forms.
5. Consume tokenizer-inserted statement terminators and enforce the same-line block-opening restriction for `if`, `for`, and `def`.
6. Report invalid or ambiguous constructs with targeted syntax diagnostics.
7. Add valid and invalid parser fixtures, including newline-termination edge cases and block-opening violations.

**Done when:** every V1 syntactic form has source-located AST coverage, invalid forms produce tested diagnostics, and the statement-termination and block-opening restrictions are enforced.

## Phase 3 — Static analysis

**Goal:** resolve every valid program into a typed representation and reject every statically invalid program before execution.

1. Define symbol and nominal-type identity.
2. Resolve top-level declarations and detect duplicate or conflicting names.
3. Resolve local scopes, references, and shadowing rules.
4. Resolve struct fields, initializers, function signatures, and calls.
5. Enforce type rules for primitives, vectors, structs, and reference semantics.
6. Apply local type inference, explicit annotations, and empty-vector annotation requirements.
7. Check expression and control-flow typing, including fallback compatibility and placement of returns and jumps.
8. Produce the fully resolved typed program and semantic diagnostics.
9. Add acceptance and rejection fixtures for every static rule.

**Done when:** valid programs yield a fully resolved typed program, invalid programs fail before execution, and each static rule has positive and negative fixtures.

## Phase 4 — Core execution

**Goal:** execute the language's non-system behavior directly from a resolved typed program.

1. Establish the runtime value model against the resolved typed program.
2. Execute top-level statements in source order.
3. Evaluate literals, variable access, assignment, and operators.
4. Execute conditionals, loops, jumps, and iteration.
5. Execute functions and function returns.
6. Implement structs, field operations, and reference semantics.
7. Implement the V1 `Vec` and `String` behaviors.
8. Enforce fail-fast runtime errors with clear standard-error output and non-zero exit status.
9. Confirm the interpreter performs no type or name resolution during execution.
10. Add execution fixtures for successful and failing programs.

**Done when:** all V1 language constructs outside system operations execute correctly, runtime failures follow the error contract, and no semantic analysis occurs at runtime.

## Phase 5 — System operations

**Goal:** let scripts interact with the Linux environment through the V1 built-ins with defined failure behavior.

1. Formalize fail-fast and explicit `else` fallback behavior before connecting system operations.
2. Implement external command execution and captured output.
3. Implement environment-variable and script-argument operations.
4. Implement explicit process exit.
5. Implement file reading and writing.
6. Implement path existence and glob discovery.
7. Ensure system-operation failures compose correctly with fallback expressions.
8. Document and test Linux-specific behavior for processes, paths, and exit status.
9. Add isolated integration tests covering success, failure, and cleanup.

**Done when:** scripts can use every V1 system operation, failures and fallbacks are tested, and integration tests leave no dependence on the host environment.

## Phase 6 — Practical validation

**Goal:** prove that Maki is useful for its intended scripts and use that experience to refine the working specification.

1. Run the complete README example end to end.
2. Exercise a representative C++ build workflow.
3. Exercise a non-build system automation script.
4. Record specification ambiguities and rough edges found through use.
5. Refine the specification intentionally where implementation exposes gaps.
6. Improve diagnostics based on realistic failures.
7. Add getting-started documentation, a built-in reference, and worked examples.
8. Convert discovered failures into permanent regression fixtures.

**Done when:** the example and representative scripts pass, user documentation covers the V1 surface, and every practical issue found is either resolved, documented as a deliberate decision, or recorded as post-V1.

## Phase 7 — V1 stabilization and release

**Goal:** close V1 against its specification and deliver the supported binary.

1. Audit every documented V1 capability against implementation and tests.
2. Finish or remove partial behavior; explicitly park everything else as post-V1.
3. Run the complete formatting, vetting, unit, fixture, and integration checks on Linux.
4. Smoke-test the release binary in a clean environment.
5. Perform basic performance sanity checks for startup, parsing, and typical scripts.
6. Resolve remaining release-blocking diagnostics and usability issues.
7. Produce the versioned single Linux binary and release notes.

**Done when:** the V1 audit is complete, all required checks and the clean-environment smoke test pass, and the versioned Linux binary and release notes are available.

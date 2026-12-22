## Phase 1 — Semantic analysis

**Goal:** resolve every valid program into a typed representation and reject every statically invalid program before execution.

1. Resolve local scopes, references, and shadowing rules.
2. Resolve struct fields, initializers, function signatures, and calls.
3. Enforce type rules for primitives, vectors, structs, and reference semantics.
4. Apply local type inference, explicit annotations, and empty-vector annotation requirements.
5. Check expression and control-flow typing, including fallback compatibility and placement of returns and jumps.
6. Produce the fully resolved typed program and semantic diagnostics.
7. Add acceptance and rejection fixtures for every static rule.

**Done when:** valid programs yield a fully resolved typed program, invalid programs fail before execution, and each static rule has positive and negative fixtures.

## Phase 2 — Core execution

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

## Phase 3 — System operations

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

## Phase 4 — Practical validation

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

## Phase 5 — V1 stabilization and release

**Goal:** close V1 against its specification and deliver the supported binary.

1. Audit every documented V1 capability against implementation and tests.
2. Finish or remove partial behavior; explicitly park everything else as post-V1.
3. Run the complete formatting, vetting, unit, fixture, and integration checks on Linux.
4. Smoke-test the release binary in a clean environment.
5. Perform basic performance sanity checks for startup, parsing, and typical scripts.
6. Resolve remaining release-blocking diagnostics and usability issues.
7. Produce the versioned single Linux binary and release notes.

**Done when:** the V1 audit is complete, all required checks and the clean-environment smoke test pass, and the versioned Linux binary and release notes are available.

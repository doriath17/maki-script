# Maki Testing Conventions

## Scope and tooling

Maki uses the Go standard library's `testing` package and the tools shipped with the Go distribution. No third-party test framework or helper library is used.

Tests are organized into three layers: unit tests, fixture-based tests, and integration tests. A change covers relevant diagnostics and failure paths, not only successful behavior.

## Unit tests

- Unit tests use only the standard `testing` package.
- They live beside the package under test.
- Each unit test isolates one component.
- Unit tests avoid depending on real processes or host filesystem state.

## Fixture-based tests

Fixture-based tests exercise the language frontend and execution behavior against source programs. They cover:

- accepted source programs;
- rejected source programs;
- expected execution outcomes; and
- expected diagnostics.

Both successful and failing cases are required where a rule has an error path.

## Integration tests

Integration tests exercise the compiled CLI or executable and real system boundaries. They use:

- isolated temporary directories, using `t.TempDir` where tests are written in Go;
- controlled, explicit environments;
- deterministic local commands; and
- explicit cleanup.

Integration tests must not depend on the invoking user's home directory, the ambient environment, or external network access.

## Phase 0 scope

Phase 0 adds only the placeholder CLI smoke test, `TestStubReportsNotImplemented`. Fixture directories, integration test harnesses, and shared test helper packages are deferred until a real test needs them; they are added only when that need exists.
